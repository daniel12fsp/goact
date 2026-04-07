# Weather Plugin

Example weather plugin for my_bar status bar.

## Features

- Displays current temperature
- Shows humidity percentage
- Weather description
- Updates every 5 minutes
- Uses wttr.in (no API key required)

## Build

```bash
go build -buildmode=plugin -o weather-plugin.so weather.go
```

## Install

```bash
mkdir -p ~/.local/share/my_bar/plugins/
cp weather-plugin.so ~/.local/share/my_bar/plugins/
```

## Configuration

Add to `~/.config/my_bar/config.toml`:

```toml
[modules.weather]
enabled = true
plugin = "weather-plugin.so"
capabilities = ["network"]
update_interval = "5m"

[security]
allow_network = true
```

## Optional: OpenWeatherMap API

For more accurate weather, use OpenWeatherMap:

1. Get API key from https://openweathermap.org/api
2. Configure in module:

```toml
[modules.weather]
enabled = true
plugin = "weather-plugin.so"
capabilities = ["network"]
config = { api_key = "your-api-key", location = "London" }
```

## Development

```bash
# Test build
go build -buildmode=plugin -o weather-plugin.so weather.go

# Check plugin exports
go tool nm weather-plugin.so | grep Module
```