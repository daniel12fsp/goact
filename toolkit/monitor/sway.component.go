package monitor

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"sort"
	"time"

	display "toolkit/displayer"
	"toolkit/log"
)

const maxOutputReply = 16 << 20

// Detector converts compositor output data into monitor information.
type Detector struct{ query OutputQuery }

// NewDetector injects the output query used by a detector.
func NewDetector(query OutputQuery) *Detector { return &Detector{query: query} }

// GetMonitors returns active outputs, preserving connector names and logical geometry.
func (d *Detector) GetMonitors(ctx context.Context) ([]display.MonitorInfo, error) {
	outputs, err := d.query.Outputs(ctx)
	if err != nil {
		log.Error("monitor: Sway output query failed", "error", err)
		return nil, fmt.Errorf("toolkit/monitor: query Sway outputs: %w", err)
	}
	monitors := make([]display.MonitorInfo, 0, len(outputs))
	for _, output := range outputs {
		if !output.Active {
			continue
		}
		if output.Name == "" || output.Rect.Width <= 0 || output.Rect.Height <= 0 || output.Scale <= 0 {
			err := fmt.Errorf("toolkit/monitor: invalid active output %q", output.Name)
			log.Error("monitor: invalid Sway output", "error", err)
			return nil, err
		}
		monitors = append(monitors, display.MonitorInfo{ID: output.Name, Name: output.Name,
			X: output.Rect.X, Y: output.Rect.Y, Width: output.Rect.Width, Height: output.Rect.Height, Scale: output.Scale})
	}
	// Sway has no primary output; choose deterministically by connector name.
	sort.Slice(monitors, func(i, j int) bool { return monitors[i].ID < monitors[j].ID })
	if len(monitors) > 0 {
		monitors[0].Primary = true
	}
	return monitors, nil
}

// SwayQuery queries an explicitly supplied SWAYSOCK; it never discovers i3 or runs xrandr.
type SwayQuery struct{ socket string }

// NewSwayQuery creates an IPC query for the supplied socket path.
func NewSwayQuery(socket string) *SwayQuery { return &SwayQuery{socket: socket} }

// Outputs issues GET_OUTPUTS using the i3/Sway IPC wire protocol.
func (q *SwayQuery) Outputs(ctx context.Context) ([]SwayOutput, error) {
	if q.socket == "" {
		return nil, fmt.Errorf("toolkit/monitor: SWAYSOCK is not set")
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "unix", q.socket)
	if err != nil {
		return nil, fmt.Errorf("toolkit/monitor: connect Sway: %w", err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			log.Debug("monitor: close Sway socket", "error", err)
		}
	}()
	stop := context.AfterFunc(ctx, func() {
		if err := conn.Close(); err != nil {
			log.Debug("monitor: close canceled Sway socket", "error", err)
		}
	})
	defer stop()
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return nil, fmt.Errorf("toolkit/monitor: IPC deadline: %w", err)
	}
	header := make([]byte, 14)
	copy(header, "i3-ipc")
	binary.LittleEndian.PutUint32(header[10:], 3)
	if _, err := conn.Write(header); err != nil {
		return nil, fmt.Errorf("toolkit/monitor: send GET_OUTPUTS: %w", err)
	}
	return readOutputReply(conn)
}

func readOutputReply(reader io.Reader) ([]SwayOutput, error) {
	header := make([]byte, 14)
	if _, err := io.ReadFull(reader, header); err != nil {
		return nil, fmt.Errorf("toolkit/monitor: read GET_OUTPUTS header: %w", err)
	}
	size := binary.LittleEndian.Uint32(header[6:10])
	if string(header[:6]) != "i3-ipc" || binary.LittleEndian.Uint32(header[10:]) != 3 || size > maxOutputReply {
		return nil, fmt.Errorf("toolkit/monitor: invalid GET_OUTPUTS reply header")
	}
	payload := make([]byte, size)
	if _, err := io.ReadFull(reader, payload); err != nil {
		return nil, fmt.Errorf("toolkit/monitor: read GET_OUTPUTS payload: %w", err)
	}
	var outputs []SwayOutput
	if err := json.Unmarshal(payload, &outputs); err != nil {
		return nil, fmt.Errorf("toolkit/monitor: decode GET_OUTPUTS: %w", err)
	}
	if outputs == nil {
		return nil, fmt.Errorf("toolkit/monitor: GET_OUTPUTS reply is not an array")
	}
	return outputs, nil
}
