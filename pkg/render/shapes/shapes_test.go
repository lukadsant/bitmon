package shapes_test

import (
	"testing"

	"bitmon/pkg/bitmon"
	"bitmon/pkg/render"
	"bitmon/pkg/render/shapes"
)

func TestAllFourteenShapesGenerateValidSprites(t *testing.T) {
	dna := [10]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}

	for s := 1; s <= 14; s++ {
		shapeID := shapes.BodyShape(s)
		name, _ := shapeID.Info()

		gridIdle1 := shapes.BuildShapeSprite(bitmon.SpeciesID(s), dna, bitmon.HealthNormal, render.PoseIdle1)
		if gridIdle1 == nil {
			t.Fatalf("Shape %d (%s) returned nil grid on PoseIdle1", s, name)
		}
		if gridIdle1.Width != 16 || gridIdle1.Height != 16 {
			t.Errorf("Shape %d (%s) expected 16x16 grid, got %dx%d", s, name, gridIdle1.Width, gridIdle1.Height)
		}

		// Garante que o grid tem pixels desenhados
		coloredPixels := 0
		for _, p := range gridIdle1.Pixels {
			if !p.IsTransparent() {
				coloredPixels++
			}
		}
		if coloredPixels < 15 {
			t.Errorf("Shape %d (%s) has too few colored pixels (%d)", s, name, coloredPixels)
		}

		// Testa o frame de animação 2 (motion)
		gridIdle2 := shapes.BuildShapeSprite(bitmon.SpeciesID(s), dna, bitmon.HealthNormal, render.PoseIdle2)
		if gridIdle2 == nil {
			t.Fatalf("Shape %d (%s) returned nil grid on PoseIdle2", s, name)
		}
	}
}

func TestShapeMappingCoverage(t *testing.T) {
	// Garante que as 14 primeiras espécies mapeiam para os 14 shapes
	seen := make(map[shapes.BodyShape]bool)
	for i := 1; i <= 14; i++ {
		s := shapes.GetShapeForSpecies(bitmon.SpeciesID(i))
		seen[s] = true
	}

	if len(seen) != 14 {
		t.Errorf("expected 14 unique shapes mapped, got %d", len(seen))
	}
}
