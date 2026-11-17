package transport_test

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"bitmon/pkg/bitmon"
	"bitmon/pkg/transport"
)

func TestSaveAndLoadFile(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "pet.bitmon")

	pet := bitmon.New("Savey", bitmon.SpeciesSparkPup)
	err := transport.SaveToFile(filePath, pet)
	if err != nil {
		t.Fatalf("failed to save: %v", err)
	}

	// Verify exact file size is 64 bytes
	info, err := os.Stat(filePath)
	if err != nil {
		t.Fatalf("failed to stat file: %v", err)
	}
	if info.Size() != int64(bitmon.BinaryPacketSize) {
		t.Fatalf("expected file size %d bytes, got %d", bitmon.BinaryPacketSize, info.Size())
	}

	loaded, err := transport.LoadFromFile(filePath)
	if err != nil {
		t.Fatalf("failed to load: %v", err)
	}

	if loaded.Name != pet.Name {
		t.Errorf("name mismatch: got %s, want %s", loaded.Name, pet.Name)
	}
}

func TestTravelWorkflow(t *testing.T) {
	tmpDir := t.TempDir()
	homePC := filepath.Join(tmpDir, "home_pc.bitmon")
	usbDrive := filepath.Join(tmpDir, "usb_stick.bitmon")

	pet := bitmon.New("Traveler", bitmon.SpeciesAquaSprout)
	if err := transport.SaveToFile(homePC, pet); err != nil {
		t.Fatalf("failed to save home pet: %v", err)
	}

	// Step 1: Export to USB / Travel
	if err := transport.ExportToCarrier(homePC, usbDrive); err != nil {
		t.Fatalf("failed to export to carrier: %v", err)
	}

	// Home pet must now be marked as IN_TRANSIT
	homeLoaded, err := transport.LoadFromFile(homePC)
	if err != nil {
		t.Fatalf("failed to load home pet: %v", err)
	}
	if homeLoaded.Health != bitmon.HealthInTransit {
		t.Fatalf("expected home pet to be HealthInTransit, got %v", homeLoaded.Health)
	}

	// USB pet must be active (HealthNormal)
	usbLoaded, err := transport.LoadFromFile(usbDrive)
	if err != nil {
		t.Fatalf("failed to load usb pet: %v", err)
	}
	if usbLoaded.Health != bitmon.HealthNormal {
		t.Fatalf("expected usb pet to be HealthNormal, got %v", usbLoaded.Health)
	}

	// Pet gains XP while traveling in the USB
	usbLoaded.Feed(10)
	if err := transport.SaveToFile(usbDrive, usbLoaded); err != nil {
		t.Fatalf("failed to save updated usb pet: %v", err)
	}

	// Step 2: Return from Travel
	if err := transport.ReturnFromCarrier(homePC, usbDrive); err != nil {
		t.Fatalf("failed to return from carrier: %v", err)
	}

	// Home pet is now active again and has the updated XP and status!
	homeFinal, err := transport.LoadFromFile(homePC)
	if err != nil {
		t.Fatalf("failed to load final home pet: %v", err)
	}
	if homeFinal.Health != bitmon.HealthNormal {
		t.Errorf("expected home pet to be back to HealthNormal, got %v", homeFinal.Health)
	}
	if homeFinal.XP <= pet.XP {
		t.Errorf("expected home pet to retain gained XP from trip, got %d", homeFinal.XP)
	}
}

func TestReceivePayload(t *testing.T) {
	tmpDir := t.TempDir()
	homePC := filepath.Join(tmpDir, "home_draco.bitmon")

	pet := bitmon.New("Draco", bitmon.SpeciesCyberLizard)
	pet.XP = 50
	if err := transport.SaveToFile(homePC, pet); err != nil {
		t.Fatalf("failed to save: %v", err)
	}

	// Put in transit
	pet.Health = bitmon.HealthInTransit
	_ = transport.SaveToFile(homePC, pet)

	// Simulate updated pet from phone
	phonePet := *pet
	phonePet.Health = bitmon.HealthNormal
	phonePet.XP = 500
	phonePet.Level = 5
	phoneData, err := phonePet.Encode()
	if err != nil {
		t.Fatalf("failed to encode: %v", err)
	}

	// 1. Test base64 string with bitmon:// prefix
	b64Payload := "bitmon://" + base64.StdEncoding.EncodeToString(phoneData)
	restored, err := transport.ReceivePayload(homePC, b64Payload)
	if err != nil {
		t.Fatalf("ReceivePayload failed: %v", err)
	}

	if restored.Health != bitmon.HealthNormal {
		t.Errorf("expected HealthNormal, got %v", restored.Health)
	}
	if restored.XP != 500 {
		t.Errorf("expected XP 500, got %d", restored.XP)
	}

	// Verify file on disk
	diskLoaded, err := transport.LoadFromFile(homePC)
	if err != nil {
		t.Fatalf("failed to load disk file: %v", err)
	}
	if diskLoaded.XP != 500 || diskLoaded.Health != bitmon.HealthNormal {
		t.Errorf("disk file not updated correctly: %+v", diskLoaded)
	}
}
