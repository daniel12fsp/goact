package monitor

import "context"

// SwayOutput describes an output in Sway's logical coordinate space.
type SwayOutput struct {
	Name   string  `json:"name"`
	Active bool    `json:"active"`
	Scale  float64 `json:"scale"`
	Rect   struct {
		X      int `json:"x"`
		Y      int `json:"y"`
		Width  int `json:"width"`
		Height int `json:"height"`
	} `json:"rect"`
}

// OutputQuery supplies compositor outputs independently of transport.
type OutputQuery interface {
	Outputs(context.Context) ([]SwayOutput, error)
}
