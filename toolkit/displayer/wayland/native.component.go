//go:build wayland && !x11 && cgo

package wayland

/*
#cgo pkg-config: wayland-client xkbcommon
#include "bridge.h"
#include <stdlib.h>
*/
import "C"

import (
	"fmt"
	"image"
	"unsafe"
)

type nativeConnection struct{ ptr *C.native_client }
type nativeWindow struct {
	ptr    *C.native_surface
	conn   *nativeConnection
	bottom bool
}

func openConnection() (connection, error) {
	c := &nativeConnection{ptr: C.native_open()}
	c.installLogger()
	if message := C.GoString(C.native_error(c.ptr)); message != "" {
		c.close()
		return nil, fmt.Errorf("toolkit/displayer/wayland: %s", message)
	}
	return c, nil
}
func (c *nativeConnection) ready() bool { return C.native_ready(c.ptr) != 0 }
func (c *nativeConnection) step() error {
	if C.native_step(c.ptr, 10) < 0 {
		return fmt.Errorf("toolkit/displayer/wayland: %s", C.GoString(C.native_error(c.ptr)))
	}
	return nil
}
func (c *nativeConnection) events() []inputEvent {
	var result []inputEvent
	var e C.native_event
	for C.native_event_next(c.ptr, &e) != 0 {
		result = append(result, inputEvent{int(e.kind), int(e.id), int(e.x), int(e.y), int(e.button), uint32(e.key)})
	}
	return result
}
func (c *nativeConnection) create(id, width, height int, bar, bottom bool, monitor string) (nativeSurface, error) {
	name := C.CString(monitor)
	defer C.free(unsafe.Pointer(name))
	output := C.native_find_output(c.ptr, name)
	if monitor != "" && output == nil {
		return nil, fmt.Errorf("toolkit/displayer/wayland: requested output %q unavailable (requires wl_output v4 connector names)", monitor)
	}
	var b, edge C.int
	if bar {
		b = 1
	}
	if bottom {
		edge = 1
	}
	p := C.native_create(c.ptr, C.int(id), C.int(width), C.int(height), b, edge, output)
	if p == nil {
		return nil, fmt.Errorf("toolkit/displayer/wayland: create surface: %s", C.GoString(C.native_error(c.ptr)))
	}
	return &nativeWindow{ptr: p, conn: c, bottom: bottom}, nil
}
func (s *nativeWindow) createTooltip(id, width, height, x int) (nativeSurface, error) {
	p := C.native_tooltip(s.ptr, C.int(id), C.int(width), C.int(height), C.int(x))
	if p == nil {
		return nil, fmt.Errorf("toolkit/displayer/wayland: create tooltip: %s", C.GoString(C.native_error(s.conn.ptr)))
	}
	return &nativeWindow{ptr: p, conn: s.conn}, nil
}
func (s *nativeWindow) createPopup(id int) (nativeSurface, bool, error) {
	p := C.native_popup(s.ptr, C.int(id))
	if p == nil {
		return nil, false, fmt.Errorf("toolkit/displayer/wayland: create popup: %s", C.GoString(C.native_error(s.conn.ptr)))
	}
	return &nativeWindow{ptr: p, conn: s.conn}, s.bottom, nil
}

func (s *nativeWindow) positionTooltip(x int) { C.native_tooltip_position(s.ptr, C.int(x)) }

func (c *nativeConnection) close()       { C.native_close(c.ptr); c.ptr = nil }
func (s *nativeWindow) configured() bool { return C.native_configured(s.ptr) != 0 }
func (s *nativeWindow) closed() bool     { return C.native_closed(s.ptr) != 0 }
func (s *nativeWindow) size() (int, int) {
	return int(C.native_width(s.ptr)), int(C.native_height(s.ptr))
}
func (s *nativeWindow) resize(w, h int) { C.native_size(s.ptr, C.int(w), C.int(h)) }
func (s *nativeWindow) hide()           { C.native_hide(s.ptr) }
func (s *nativeWindow) remap()          { C.native_remap(s.ptr) }
func (s *nativeWindow) destroy()        { C.native_destroy(s.ptr) }
func (s *nativeWindow) inputRegion(regions []image.Rectangle) error {
	values := make([]C.int32_t, 0, len(regions)*4)
	for _, rect := range regions {
		values = append(values, C.int32_t(rect.Min.X), C.int32_t(rect.Min.Y), C.int32_t(rect.Dx()), C.int32_t(rect.Dy()))
	}
	var data *C.int32_t
	if len(values) > 0 {
		data = &values[0]
	}
	if C.native_input_region(s.ptr, data, C.size_t(len(regions))) < 0 {
		return fmt.Errorf("toolkit/displayer/wayland: input region: %s", C.GoString(C.native_error(s.conn.ptr)))
	}
	return nil
}

func (s *nativeWindow) present(pixels []byte, w, h int) (bool, error) {
	n := C.native_present(s.ptr, (*C.uchar)(unsafe.Pointer(&pixels[0])), C.size_t(len(pixels)), C.int(w), C.int(h))
	if n < 0 {
		return false, fmt.Errorf("toolkit/displayer/wayland: %s", C.GoString(C.native_error(s.conn.ptr)))
	}
	return n != 0, nil
}
