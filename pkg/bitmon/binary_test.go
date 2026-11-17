package bitmon_test

import (
	"bytes"
	"testing"
	"time"

	"bitmon/pkg/bitmon"
)

func TestEncodeDecodeRoundtrip(t *testing.T) {
	birthTime := time.Date(2026, 11, 16, 20, 0, 0, 0, time.UTC)
	lastCare := birthTime.Add(2 * time.Hour)

	original := &bitmon.Bitmon{
		SpeciesID:    bitmon.SpeciesCyberLizard,
		Name:         "DracoByte",
		XP:           1250,
		Level:        5,
		Hunger:       20,
		Energy:       85,
		Happiness:    90,
		Health:       bitmon.HealthNormal,
		BranchID:     0,
		Generation:   1,
		BirthTime:    birthTime,
		LastCareTime: lastCare,
		GenesisDNA:   [10]byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0A},
	}

	encoded, err := original.Encode()
	if err != nil {
		t.Fatalf("failed to encode: %v", err)
	}

	if len(encoded) != bitmon.BinaryPacketSize {
		t.Fatalf("expected exact packet size of %d bytes, got %d", bitmon.BinaryPacketSize, len(encoded))
	}

	// Verify Magic Bytes
	if encoded[0] != bitmon.MagicByte0 || encoded[1] != bitmon.MagicByte1 {
		t.Fatalf("magic bytes mismatch: got %c%c, expected BM", encoded[0], encoded[1])
	}

	// Decode back
	decoded, err := bitmon.Decode(encoded)
	if err != nil {
		t.Fatalf("failed to decode: %v", err)
	}

	if decoded.Name != original.Name {
		t.Errorf("name mismatch: got %s, want %s", decoded.Name, original.Name)
	}
	if decoded.SpeciesID != original.SpeciesID {
		t.Errorf("species mismatch: got %v, want %v", decoded.SpeciesID, original.SpeciesID)
	}
	if decoded.XP != original.XP {
		t.Errorf("XP mismatch: got %d, want %d", decoded.XP, original.XP)
	}
	if decoded.Level != original.Level {
		t.Errorf("Level mismatch: got %d, want %d", decoded.Level, original.Level)
	}
	if decoded.Hunger != original.Hunger {
		t.Errorf("Hunger mismatch: got %d, want %d", decoded.Hunger, original.Hunger)
	}
	if decoded.Energy != original.Energy {
		t.Errorf("Energy mismatch: got %d, want %d", decoded.Energy, original.Energy)
	}
	if decoded.Happiness != original.Happiness {
		t.Errorf("Happiness mismatch: got %d, want %d", decoded.Happiness, original.Happiness)
	}
	if decoded.Health != original.Health {
		t.Errorf("Health mismatch: got %v, want %v", decoded.Health, original.Health)
	}
	if decoded.BirthTime.Unix() != original.BirthTime.Unix() {
		t.Errorf("BirthTime mismatch: got %v, want %v", decoded.BirthTime, original.BirthTime)
	}
	if !bytes.Equal(decoded.GenesisDNA[:], original.GenesisDNA[:]) {
		t.Errorf("GenesisDNA mismatch: got %x, want %x", decoded.GenesisDNA, original.GenesisDNA)
	}
}

func TestCorruptedChecksumRejected(t *testing.T) {
	b := bitmon.New("TestCorrupt", bitmon.SpeciesSparkPup)
	encoded, err := b.Encode()
	if err != nil {
		t.Fatalf("failed to encode: %v", err)
	}

	// Corrupt one data byte in the payload
	encoded[5] ^= 0xFF

	_, err = bitmon.Decode(encoded)
	if err == nil {
		t.Fatalf("expected error when decoding corrupted payload, got nil")
	}
}

func TestInvalidMagicBytesRejected(t *testing.T) {
	b := bitmon.New("TestMagic", bitmon.SpeciesAquaSprout)
	encoded, err := b.Encode()
	if err != nil {
		t.Fatalf("failed to encode: %v", err)
	}

	// Change magic bytes from "BM" to "XX"
	encoded[0] = 'X'
	encoded[1] = 'X'

	_, err = bitmon.Decode(encoded)
	if err == nil {
		t.Fatalf("expected error when decoding invalid magic bytes, got nil")
	}
}

func TestTemporalDegradation(t *testing.T) {
	b := bitmon.New("TimeTraveler", bitmon.SpeciesCyberLizard)
	b.Hunger = 10
	b.Energy = 90
	b.Happiness = 80
	b.LastCareTime = time.Now().Add(-10 * time.Hour) // 10 hours without care

	b.SimulateTimePassage(time.Now())

	// After 10 hours: Hunger should have increased (+50 -> 60)
	if b.Hunger <= 10 {
		t.Errorf("expected hunger to increase after 10 hours, got %d", b.Hunger)
	}
	// Energy should have decreased
	if b.Energy >= 90 {
		t.Errorf("expected energy to decrease after 10 hours, got %d", b.Energy)
	}
}

func TestMitosisBranching(t *testing.T) {
	parent := bitmon.New("Original", bitmon.SpeciesCyberLizard)
	parent.BranchID = 0

	clone := parent.BranchMitosis()

	if clone.BranchID == parent.BranchID {
		t.Errorf("clone should have a different BranchID than parent, got %d and %d", clone.BranchID, parent.BranchID)
	}
	if clone.GenesisDNA != parent.GenesisDNA {
		t.Errorf("clone should preserve the parent's GenesisDNA (shared ancestry)")
	}
	if clone.BirthTime.Unix() != parent.BirthTime.Unix() {
		t.Errorf("clone should preserve the parent's BirthTime (shared origin)")
	}
}
