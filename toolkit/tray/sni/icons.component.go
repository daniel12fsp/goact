package sni

import (
	"image"

	"github.com/godbus/dbus/v5"
	"toolkit/tray"
)

type pixmap struct {
	Width  int32
	Height int32
	Data   []byte
}

func propertyString(props map[string]dbus.Variant, key string) string {
	value, ok := props[key].Value().(string)
	if !ok {
		return ""
	}
	return value
}

func (h *Host) makeEntry(service string, path dbus.ObjectPath, owner string, props map[string]dbus.Variant) entry {
	status := propertyString(props, "Status")
	prefix := "Icon"
	if status == "NeedsAttention" {
		prefix = "AttentionIcon"
	}
	img := h.icon(props, prefix)
	if img == nil && prefix != "Icon" {
		img = h.icon(props, "Icon")
	}
	title := propertyString(props, "Title")
	if title == "" {
		title = propertyString(props, "Id")
	}
	menu := props["ItemIsMenu"].Value() == true
	return entry{Item: tray.Item{ID: service + string(path), Title: title, Image: img}, Service: service, Path: path, Owner: owner, Menu: menu, Passive: status == "Passive"}
}

func (h *Host) icon(props map[string]dbus.Variant, prefix string) image.Image {
	var pixmaps []pixmap
	if value, ok := props[prefix+"Pixmap"]; ok {
		if err := dbus.Store([]interface{}{value.Value()}, &pixmaps); err == nil {
			if img := decodePixmap(pixmaps, h.size); img != nil {
				return img
			}
		}
	}
	if h.resolver != nil {
		return h.resolver.Resolve(propertyString(props, prefix+"Name"), propertyString(props, "IconThemePath"), h.size)
	}
	return nil
}

func decodePixmap(pixmaps []pixmap, size int) image.Image {
	var best *pixmap
	for i := range pixmaps {
		p := &pixmaps[i]
		if !validPixmap(*p) {
			continue
		}
		if best == nil || distance(int(p.Width), size) < distance(int(best.Width), size) {
			best = p
		}
	}
	if best == nil {
		return nil
	}
	src := image.NewNRGBA(image.Rect(0, 0, int(best.Width), int(best.Height)))
	// The protocol specifies network-order ARGB32, not native-endian pixels.
	for i := 0; i < len(best.Data); i += 4 {
		src.Pix[i], src.Pix[i+1], src.Pix[i+2], src.Pix[i+3] = best.Data[i+1], best.Data[i+2], best.Data[i+3], best.Data[i]
	}
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dst.SetNRGBA(x, y, src.NRGBAAt(x*src.Bounds().Dx()/size, y*src.Bounds().Dy()/size))
		}
	}
	return dst
}

func validPixmap(p pixmap) bool {
	// Limit dimensions before multiplication or allocation (untrusted bus input).
	return p.Width > 0 && p.Height > 0 && p.Width <= 4096 && p.Height <= 4096 && len(p.Data) == int(p.Width)*int(p.Height)*4
}

func distance(a, b int) int {
	if a < b {
		return b - a
	}
	return a - b
}
