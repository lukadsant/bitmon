package digimon_test

import (
	"testing"

	"bitmon/pkg/bitmon"
	"bitmon/pkg/render"
	"bitmon/pkg/render/digimon"
)

func TestEvolutionStageThresholds(t *testing.T) {
	testCases := []struct {
		level    uint8
		expected digimon.EvolutionStage
	}{
		{1, digimon.StageBaby},
		{5, digimon.StageBaby},
		{6, digimon.StageInTraining},
		{14, digimon.StageInTraining},
		{15, digimon.StageRookie},
		{29, digimon.StageRookie},
		{30, digimon.StageChampion},
		{50, digimon.StageChampion},
		{51, digimon.StageMega},
		{100, digimon.StageMega},
	}

	for _, tc := range testCases {
		stage := digimon.GetEvolutionStage(tc.level)
		if stage != tc.expected {
			t.Errorf("Level %d: expected stage %v, got %v", tc.level, tc.expected, stage)
		}
	}
}

func TestBabySpriteHasHighlight(t *testing.T) {
	dna := [10]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	grid := digimon.BuildBabySprite(dna, bitmon.HealthNormal, render.PoseIdle1)

	if grid.Width != 16 || grid.Height != 16 {
		t.Fatalf("expected 16x16 grid, got %dx%d", grid.Width, grid.Height)
	}

	// Verifica se há pelo menos um pixel branco (highlight clássico de olho Digimon)
	hasWhiteHighlight := false
	for _, p := range grid.Pixels {
		if p.R == 255 && p.G == 255 && p.B == 255 && p.A == 255 {
			hasWhiteHighlight = true
			break
		}
	}

	if !hasWhiteHighlight {
		t.Errorf("expected baby sprite to have white eye highlight pixels")
	}
}

func TestInTrainingSpriteGeneration(t *testing.T) {
	dna := [10]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	grid := digimon.BuildInTrainingSprite(dna, bitmon.HealthNormal, render.PoseIdle1)

	coloredCount := 0
	for _, p := range grid.Pixels {
		if !p.IsTransparent() {
			coloredCount++
		}
	}

	if coloredCount < 20 {
		t.Errorf("expected in-training sprite to have substantial pixels, got %d", coloredCount)
	}
}
