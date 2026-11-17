package farm_test

import (
	"strings"
	"testing"

	"bitmon/pkg/farm"
)

func TestSeedAndLoadFarm(t *testing.T) {
	tmpDir := t.TempDir()

	created, err := farm.SeedFourteenShapes(tmpDir)
	if err != nil {
		t.Fatalf("failed to seed farm: %v", err)
	}

	if len(created) != 14 {
		t.Fatalf("expected 14 created files, got %d", len(created))
	}

	members, err := farm.LoadFarm(tmpDir)
	if err != nil {
		t.Fatalf("failed to load farm: %v", err)
	}

	if len(members) != 14 {
		t.Fatalf("expected 14 farm members loaded, got %d", len(members))
	}

	// Verifica se a renderização em grid gera conteúdo
	rendered := farm.RenderFarmGrid(tmpDir, members)
	if !strings.Contains(rendered, "BITMON DIGI-FARM") {
		t.Errorf("expected rendered farm grid to contain header")
	}

	// Testa alimentar todos
	err = farm.FeedAll(members, 20)
	if err != nil {
		t.Fatalf("failed to feed all farm members: %v", err)
	}
}
