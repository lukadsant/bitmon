package render

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
)

// ExportPNG converte a grade de pixels em bytes PNG com escala
func ExportPNG(grid *PixelGrid, scale int) ([]byte, error) {
	if scale <= 0 {
		scale = 1
	}

	outW := grid.Width * scale
	outH := grid.Height * scale
	img := image.NewRGBA(image.Rect(0, 0, outW, outH))

	for y := 0; y < grid.Height; y++ {
		for x := 0; x < grid.Width; x++ {
			c := grid.Get(x, y)
			rgbaColor := color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}

			// Preenche o bloco scale x scale
			for sy := 0; sy < scale; sy++ {
				for sx := 0; sx < scale; sx++ {
					img.Set(x*scale+sx, y*scale+sy, rgbaColor)
				}
			}
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("render: failed to encode PNG: %w", err)
	}

	return buf.Bytes(), nil
}

// SavePNG exporta e grava a grade de pixels em um arquivo PNG no disco
func SavePNG(filePath string, grid *PixelGrid, scale int) error {
	data, err := ExportPNG(grid, scale)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("render: failed to write PNG file %s: %w", filePath, err)
	}
	return nil
}
