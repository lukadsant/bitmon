package render_test

import (
	"bytes"
	"image/png"
	"strings"
	"testing"

	"bitmon/pkg/bitmon"
	"bitmon/pkg/render"
)

func TestTerminalRenderingDimensions(t *testing.T) {
	grid := render.NewPixelGrid(16, 16)
	// Desenha alguns pixels
	grid.Set(0, 0, render.Color{R: 255, G: 0, B: 0, A: 255})
	grid.Set(0, 1, render.Color{R: 0, G: 255, B: 0, A: 255})

	out := grid.RenderToTerminal()
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")

	// Um grid 16x16 renderizado em half-blocks de 2 pixels de altura deve ter exatamente 8 linhas
	if len(lines) != 8 {
		t.Fatalf("expected 8 lines of terminal output for 16x16 grid, got %d", len(lines))
	}
}

func TestPNGExport(t *testing.T) {
	grid := render.NewPixelGrid(16, 16)
	grid.Set(5, 5, render.Color{R: 255, G: 128, B: 0, A: 255})

	scale := 8 // 16x16 * 8 = 128x128
	pngBytes, err := render.ExportPNG(grid, scale)
	if err != nil {
		t.Fatalf("ExportPNG failed: %v", err)
	}

	// Valida cabeçalho PNG
	if len(pngBytes) < 8 || string(pngBytes[1:4]) != "PNG" {
		t.Fatalf("invalid PNG header")
	}

	// Decodifica imagem para validar dimensões
	img, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		t.Fatalf("failed to decode generated PNG: %v", err)
	}

	expectedDim := 16 * scale
	bounds := img.Bounds()
	if bounds.Dx() != expectedDim || bounds.Dy() != expectedDim {
		t.Errorf("expected PNG dimensions %dx%d, got %dx%d", expectedDim, expectedDim, bounds.Dx(), bounds.Dy())
	}
}

func TestSpriteGenerationDeterminism(t *testing.T) {
	pet1 := bitmon.New("TestPet", bitmon.SpeciesCyberLizard)
	// Força o mesmo DNA
	pet1.GenesisDNA = [10]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	grid1 := render.GenerateSprite(pet1, render.PoseIdle1)
	grid2 := render.GenerateSprite(pet1, render.PoseIdle1)

	if len(grid1.Pixels) != len(grid2.Pixels) {
		t.Fatalf("grid pixel length mismatch")
	}

	for i := range grid1.Pixels {
		if grid1.Pixels[i] != grid2.Pixels[i] {
			t.Fatalf("sprite generation is not deterministic at index %d", i)
		}
	}
}
