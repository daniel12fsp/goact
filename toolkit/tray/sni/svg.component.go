package sni

import (
	"image"
	"io"
	"os"
	"path/filepath"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
	"toolkit/log"
)

func readSVG(path string, size int) image.Image {
	if size <= 0 || size > 4096 {
		return nil
	}
	file, err := os.Open(filepath.Clean(path))
	if err != nil {
		return nil
	}
	defer func() {
		if err := file.Close(); err != nil {
			log.Error("sni: close SVG icon", "path", path, "error", err)
		}
	}()
	icon, err := oksvg.ReadIconStream(io.LimitReader(file, 4<<20))
	if err != nil {
		log.Error("sni: decode SVG icon", "path", path, "error", err)
		return nil
	}
	if icon.ViewBox.W <= 0 || icon.ViewBox.H <= 0 {
		return nil
	}
	icon.SetTarget(0, 0, float64(size), float64(size))
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	scanner := rasterx.NewScannerGV(size, size, img, img.Bounds())
	icon.Draw(rasterx.NewDasher(size, size, scanner), 1)
	return img
}
