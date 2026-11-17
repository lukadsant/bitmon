package translator_test

import (
	"strings"
	"testing"

	"bitmon/pkg/bitmon"
	"bitmon/pkg/translator"
)

func TestTranslateProducesRichLoreAndPrompt(t *testing.T) {
	pet := bitmon.New("Naja", bitmon.SpeciesID(13)) // Serpentino
	pet.Level = 40
	pet.Hunger = 10
	pet.Energy = 90
	pet.Happiness = 95

	desc := translator.Translate(pet)

	if desc.Name != "Naja" {
		t.Errorf("expected name Naja, got %s", desc.Name)
	}

	if !strings.Contains(desc.ShapeName, "Serpentino") {
		t.Errorf("expected shape to mention Serpentino, got %s", desc.ShapeName)
	}

	if !strings.Contains(desc.BioLore, "Naja") {
		t.Errorf("expected bio lore to mention creature name")
	}

	if !strings.Contains(desc.AIPrompt, "concept art") {
		t.Errorf("expected AIPrompt to contain concept art tags")
	}

	if desc.Personality == "" {
		t.Errorf("expected non-empty personality traits")
	}
}

func TestTranslateDeterminism(t *testing.T) {
	pet1 := bitmon.New("Same", bitmon.SpeciesID(5))
	pet1.GenesisDNA = [10]byte{3, 3, 3, 3, 3, 3, 3, 3, 3, 3}

	desc1 := translator.Translate(pet1)
	desc2 := translator.Translate(pet1)

	if desc1.BioLore != desc2.BioLore || desc1.AIPrompt != desc2.AIPrompt {
		t.Errorf("translator must be deterministic for identical Bitmon")
	}
}
