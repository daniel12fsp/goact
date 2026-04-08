//go:build linux

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"my_bar/internal/module"
)

type WeatherData struct {
	Temperature float64 `json:"temp"`
	Humidity    float64 `json:"humidity"`
	Description string  `json:"description"`
}

type WeatherModule struct {
	host       module.ModuleHost
	mu         sync.RWMutex
	data       *WeatherData
	stopChan   chan struct{}
	stopped    bool
	updateChan chan struct{}
	location   string
	apiKey     string
}

var Module module.Module = &WeatherModule{}

func (m *WeatherModule) Name() string {
	return "weather"
}

func (m *WeatherModule) Capabilities() []module.Capability {
	return []module.Capability{module.CapNetwork}
}

func (m *WeatherModule) Output(ctx context.Context) (*module.RenderTree, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.data == nil {
		return &module.RenderTree{
			Root: &module.Node{
				Type: module.NodeContainer,
				Children: []*module.Node{
					{
						Type: module.NodeText,
						Text: "Loading weather...",
						Style: module.Style{
							Color: &module.Color{R: 200, G: 200, B: 200, A: 255},
						},
					},
				},
			},
		}, nil
	}

	temp := fmt.Sprintf("%.1f°C", m.data.Temperature)
	humidity := fmt.Sprintf("%.0f%%", m.data.Humidity)

	return &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeContainer,
			Children: []*module.Node{
				{
					Type: module.NodeText,
					Text: fmt.Sprintf("%s | %s | %s", temp, humidity, m.data.Description),
					Style: module.Style{
						Color: &module.Color{R: 255, G: 255, B: 255, A: 255},
					},
				},
			},
		},
	}, nil
}

func (m *WeatherModule) Start(ctx context.Context, host module.ModuleHost) error {
	m.mu.Lock()
	m.host = host
	m.stopChan = make(chan struct{})
	m.stopped = false
	m.updateChan = make(chan struct{}, 1)
	m.location = "London"
	m.apiKey = ""
	m.mu.Unlock()

	go m.updateLoop(ctx)

	m.updateChan <- struct{}{}

	return nil
}

func (m *WeatherModule) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.stopped {
		return nil
	}

	m.stopped = true
	close(m.stopChan)

	return nil
}

func (m *WeatherModule) updateLoop(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-m.stopChan:
			return
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.fetchWeather()
		case <-m.updateChan:
			m.fetchWeather()
		}
	}
}

func (m *WeatherModule) fetchWeather() {
	m.mu.RLock()
	location := m.location
	apiKey := m.apiKey
	m.mu.RUnlock()

	url := fmt.Sprintf("https://api.openweathermap.org/data/2.5/weather?q=%s&appid=%s&units=metric", location, apiKey)

	if apiKey == "" {
		url = "https://wttr.in/" + location + "?format=j1"
	}

	client := &http.Client{Timeout: 10 * time.Second}

	resp, err := client.Get(url)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}

	var data WeatherData

	if apiKey == "" {
		var wttr struct {
			CurrentCondition []struct {
				TempC       string `json:"temp_C"`
				Humidity    string `json:"humidity"`
				Description string `json:"weatherDesc"`
			} `json:"current_condition"`
		}
		if err := json.Unmarshal(body, &wttr); err != nil {
			return
		}
		if len(wttr.CurrentCondition) > 0 {
			fmt.Sscanf(wttr.CurrentCondition[0].TempC, "%f", &data.Temperature)
			fmt.Sscanf(wttr.CurrentCondition[0].Humidity, "%f", &data.Humidity)
			data.Description = wttr.CurrentCondition[0].Description
		}
	} else {
		var openWeather struct {
			Main struct {
				Temp     float64 `json:"temp"`
				Humidity float64 `json:"humidity"`
			} `json:"main"`
			Weather []struct {
				Description string `json:"description"`
			} `json:"weather"`
		}
		if err := json.Unmarshal(body, &openWeather); err != nil {
			return
		}
		data.Temperature = openWeather.Main.Temp
		data.Humidity = openWeather.Main.Humidity
		if len(openWeather.Weather) > 0 {
			data.Description = openWeather.Weather[0].Description
		}
	}

	m.mu.Lock()
	m.data = &data
	m.mu.Unlock()
}

func (m *WeatherModule) SetLocation(location string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.location = location
}

func (m *WeatherModule) SetAPIKey(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.apiKey = key
}

func (m *WeatherModule) SetPosition(x int) {}
