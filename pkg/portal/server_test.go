package portal

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bitmon/pkg/bitmon"
	"bitmon/pkg/transport"
)

func createTestBitmon(t *testing.T, dir string) string {
	t.Helper()
	pet := bitmon.New("Draco", bitmon.SpeciesCyberLizard)
	pet.XP = 100
	pet.Level = 5
	path := filepath.Join(dir, "test_draco.bitmon")
	if err := transport.SaveToFile(path, pet); err != nil {
		t.Fatalf("failed to save test bitmon: %v", err)
	}
	return path
}

func TestServerGetBitmon(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := createTestBitmon(t, tmpDir)

	srv, err := NewServer(filePath)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/bitmon", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp BitmonResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal JSON: %v", err)
	}

	if resp.Name != "Draco" {
		t.Errorf("expected name Draco, got %s", resp.Name)
	}
	if resp.Level != 5 {
		t.Errorf("expected level 5, got %d", resp.Level)
	}
	if resp.HealthStatus != "Normal" {
		t.Errorf("expected status Normal, got %s", resp.HealthStatus)
	}
	if len(resp.Base64) == 0 {
		t.Errorf("expected non-empty Base64 payload")
	}
	if !strings.HasPrefix(resp.SpriteDataURI, "data:image/png;base64,") {
		t.Errorf("expected SpriteDataURI with png data, got: %s", resp.SpriteDataURI)
	}
}

func TestServerRenderPNG(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := createTestBitmon(t, tmpDir)

	srv, err := NewServer(filePath)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/render.png", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "image/png" {
		t.Errorf("expected Content-Type image/png, got %s", ct)
	}
	if w.Body.Len() == 0 {
		t.Errorf("expected non-empty PNG body")
	}
}

func TestServerActionFeed(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := createTestBitmon(t, tmpDir)

	srv, err := NewServer(filePath)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}

	actionReq := ActionRequest{Action: "feed"}
	reqBody, _ := json.Marshal(actionReq)
	req := httptest.NewRequest(http.MethodPost, "/api/action", bytes.NewReader(reqBody))
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp BitmonResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if resp.XP <= 100 {
		t.Errorf("expected XP to increase from 100, got %d", resp.XP)
	}
}

func TestServerCheckoutAndCheckin(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := createTestBitmon(t, tmpDir)

	srv, err := NewServer(filePath)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}

	// 1. Checkout (Embarque para o celular)
	reqCheckout := httptest.NewRequest(http.MethodPost, "/api/checkout", nil)
	wCheckout := httptest.NewRecorder()
	srv.ServeHTTP(wCheckout, reqCheckout)

	if wCheckout.Code != http.StatusOK {
		t.Fatalf("checkout failed: %d: %s", wCheckout.Code, wCheckout.Body.String())
	}

	var travelerResp BitmonResponse
	if err := json.Unmarshal(wCheckout.Body.Bytes(), &travelerResp); err != nil {
		t.Fatalf("failed to parse checkout response: %v", err)
	}

	// The file on PC must now be in HealthInTransit
	filePet, err := transport.LoadFromFile(filePath)
	if err != nil {
		t.Fatalf("failed to read file after checkout: %v", err)
	}
	if filePet.Health != bitmon.HealthInTransit {
		t.Errorf("expected PC file to have HealthInTransit, got %d", filePet.Health)
	}

	// 2. Simulate phone training: decode base64, increase XP, encode back
	travelerBytes, err := base64.StdEncoding.DecodeString(travelerResp.Base64)
	if err != nil {
		t.Fatalf("failed to decode traveler base64: %v", err)
	}
	phonePet, err := bitmon.Decode(travelerBytes)
	if err != nil {
		t.Fatalf("failed to decode phone pet: %v", err)
	}

	phonePet.XP += 500
	phonePet.Level = 10
	updatedBytes, err := phonePet.Encode()
	if err != nil {
		t.Fatalf("failed to encode phone pet: %v", err)
	}
	updatedB64 := base64.StdEncoding.EncodeToString(updatedBytes)

	// 3. Checkin (Devolver ao PC)
	checkinReq := CheckinRequest{Base64: updatedB64}
	body, _ := json.Marshal(checkinReq)
	reqCheckin := httptest.NewRequest(http.MethodPost, "/api/checkin", bytes.NewReader(body))
	wCheckin := httptest.NewRecorder()
	srv.ServeHTTP(wCheckin, reqCheckin)

	if wCheckin.Code != http.StatusOK {
		t.Fatalf("checkin failed: %d: %s", wCheckin.Code, wCheckin.Body.String())
	}

	// Verify that PC file is now restored with Normal health and new XP!
	restoredPet, err := transport.LoadFromFile(filePath)
	if err != nil {
		t.Fatalf("failed to load restored file: %v", err)
	}
	if restoredPet.Health != bitmon.HealthNormal {
		t.Errorf("expected HealthNormal, got %d", restoredPet.Health)
	}
	if restoredPet.XP != 600 {
		t.Errorf("expected XP 600, got %d", restoredPet.XP)
	}
	if restoredPet.Level != 10 {
		t.Errorf("expected Level 10, got %d", restoredPet.Level)
	}
}

func TestServerGetHTML(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := createTestBitmon(t, tmpDir)

	srv, err := NewServer(filePath)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Errorf("expected text/html, got %s", ct)
	}
}

func TestServerRawEndpoints(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := createTestBitmon(t, tmpDir)

	srv, err := NewServer(filePath)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}

	// 1. GET /api/raw -> should return 64 bytes
	req := httptest.NewRequest(http.MethodGet, "/api/raw", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("GET /api/raw failed: %d", w.Code)
	}
	if len(w.Body.Bytes()) != 64 {
		t.Fatalf("expected 64 bytes, got %d", len(w.Body.Bytes()))
	}

	// Unpack and verify
	mon, err := bitmon.Decode(w.Body.Bytes())
	if err != nil {
		t.Fatalf("failed to decode raw bytes: %v", err)
	}
	if mon.Name != "Draco" {
		t.Errorf("expected Draco, got %s", mon.Name)
	}

	// 2. POST /api/raw -> modify and send back 64 bytes
	mon.XP = 999
	updatedBytes, err := mon.Encode()
	if err != nil {
		t.Fatalf("failed to encode: %v", err)
	}

	reqPost := httptest.NewRequest(http.MethodPost, "/api/raw", bytes.NewReader(updatedBytes))
	wPost := httptest.NewRecorder()
	srv.ServeHTTP(wPost, reqPost)

	if wPost.Code != http.StatusOK {
		t.Fatalf("POST /api/raw failed: %d", wPost.Code)
	}

	// Verify file was updated
	diskPet, err := transport.LoadFromFile(filePath)
	if err != nil {
		t.Fatalf("failed to load updated file: %v", err)
	}
	if diskPet.XP != 999 {
		t.Errorf("expected XP 999, got %d", diskPet.XP)
	}
}

func TestServerDownloadAPK(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := createTestBitmon(t, tmpDir)
	apkPath := filepath.Join(tmpDir, "bitmon.apk")
	if err := os.WriteFile(apkPath, []byte("PK\x03\x04dummy-apk-payload"), 0644); err != nil {
		t.Fatalf("failed to write dummy apk: %v", err)
	}
	t.Setenv("BITMON_APK_PATH", apkPath)

	srv, err := NewServer(filePath)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/download/bitmon.apk", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/vnd.android.package-archive" {
		t.Errorf("expected application/vnd.android.package-archive, got %s", ct)
	}
	if len(w.Body.Bytes()) == 0 {
		t.Errorf("expected non-empty APK body")
	}
}

func TestActionBlockedWhenInTransit(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := createTestBitmon(t, tmpDir)

	srv, err := NewServer(filePath)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}

	// 1. Checkout (Embarcar / Mover para outra sala)
	reqCheckout := httptest.NewRequest(http.MethodPost, "/api/checkout", nil)
	wCheckout := httptest.NewRecorder()
	srv.ServeHTTP(wCheckout, reqCheckout)

	if wCheckout.Code != http.StatusOK {
		t.Fatalf("checkout failed: %d", wCheckout.Code)
	}

	// 2. Tentar alimentar no PC enquanto está em outra sala
	actionReq := ActionRequest{Action: "feed"}
	body, _ := json.Marshal(actionReq)
	reqAction := httptest.NewRequest(http.MethodPost, "/api/action", bytes.NewReader(body))
	wAction := httptest.NewRecorder()
	srv.ServeHTTP(wAction, reqAction)

	if wAction.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict when in transit, got %d: %s", wAction.Code, wAction.Body.String())
	}
	if !strings.Contains(wAction.Body.String(), "ausente") {
		t.Errorf("expected error message to mention ausente, got: %s", wAction.Body.String())
	}
}

func TestServerRawCheckoutAndCheckin(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := createTestBitmon(t, tmpDir)

	srv, err := NewServer(filePath)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}

	// 1. Checkout via POST /api/raw?action=checkout
	reqCheckout := httptest.NewRequest(http.MethodPost, "/api/raw?action=checkout", nil)
	wCheckout := httptest.NewRecorder()
	srv.ServeHTTP(wCheckout, reqCheckout)

	if wCheckout.Code != http.StatusOK {
		t.Fatalf("raw checkout failed: %d", wCheckout.Code)
	}

	travelerBytes := wCheckout.Body.Bytes()
	if len(travelerBytes) != bitmon.BinaryPacketSize {
		t.Fatalf("expected 64 bytes, got %d", len(travelerBytes))
	}

	traveler, err := bitmon.Decode(travelerBytes)
	if err != nil {
		t.Fatalf("failed to decode traveler: %v", err)
	}
	if traveler.Health != bitmon.HealthNormal {
		t.Errorf("expected traveler HealthNormal, got %d", traveler.Health)
	}

	// Verify PC room is locked in HealthInTransit
	pcPet, err := transport.LoadFromFile(filePath)
	if err != nil {
		t.Fatalf("failed to load PC pet: %v", err)
	}
	if pcPet.Health != bitmon.HealthInTransit {
		t.Errorf("expected PC pet to be in transit, got %d", pcPet.Health)
	}

	// Subsequent checkout should fail with 409 Conflict
	wCheckout2 := httptest.NewRecorder()
	srv.ServeHTTP(wCheckout2, reqCheckout)
	if wCheckout2.Code != http.StatusConflict {
		t.Errorf("expected 409 Conflict on double checkout, got %d", wCheckout2.Code)
	}

	// 2. Return via POST /api/raw
	traveler.XP += 50
	travelerBytesUpdated, _ := traveler.Encode()

	reqCheckin := httptest.NewRequest(http.MethodPost, "/api/raw", bytes.NewReader(travelerBytesUpdated))
	wCheckin := httptest.NewRecorder()
	srv.ServeHTTP(wCheckin, reqCheckin)

	if wCheckin.Code != http.StatusOK {
		t.Fatalf("raw checkin failed: %d", wCheckin.Code)
	}

	// Verify PC room has pet back with HealthNormal and updated XP
	pcPetReturned, err := transport.LoadFromFile(filePath)
	if err != nil {
		t.Fatalf("failed to reload PC pet: %v", err)
	}
	if pcPetReturned.Health != bitmon.HealthNormal {
		t.Errorf("expected PC pet HealthNormal after return, got %d", pcPetReturned.Health)
	}
	if pcPetReturned.XP != traveler.XP {
		t.Errorf("expected PC pet XP %d, got %d", traveler.XP, pcPetReturned.XP)
	}
}

func TestServerGetCheckoutAndRawFormat(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := createTestBitmon(t, tmpDir)

	srv, err := NewServer(filePath)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}

	// 1. Test GET /api/raw?action=checkout
	reqGet := httptest.NewRequest(http.MethodGet, "/api/raw?action=checkout", nil)
	wGet := httptest.NewRecorder()
	srv.ServeHTTP(wGet, reqGet)

	if wGet.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from GET checkout, got %d: %s", wGet.Code, wGet.Body.String())
	}
	if len(wGet.Body.Bytes()) != bitmon.BinaryPacketSize {
		t.Fatalf("expected 64 bytes, got %d", len(wGet.Body.Bytes()))
	}

	// 2. Test Checkin back
	mon, _ := bitmon.Decode(wGet.Body.Bytes())
	mon.Health = bitmon.HealthNormal
	enc, _ := mon.Encode()
	reqIn := httptest.NewRequest(http.MethodPost, "/api/raw", bytes.NewReader(enc))
	wIn := httptest.NewRecorder()
	srv.ServeHTTP(wIn, reqIn)
	if wIn.Code != http.StatusOK {
		t.Fatalf("checkin failed: %d", wIn.Code)
	}

	// 3. Test POST /api/checkout?format=raw
	reqFormat := httptest.NewRequest(http.MethodPost, "/api/checkout?format=raw", nil)
	wFormat := httptest.NewRecorder()
	srv.ServeHTTP(wFormat, reqFormat)

	if wFormat.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from format=raw checkout, got %d: %s", wFormat.Code, wFormat.Body.String())
	}
	if len(wFormat.Body.Bytes()) != bitmon.BinaryPacketSize {
		t.Fatalf("expected 64 bytes, got %d", len(wFormat.Body.Bytes()))
	}
}

func TestServerGetFarm(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := createTestBitmon(t, tmpDir)

	// Create a second pet in same dir
	pet2 := bitmon.New("Faísca", bitmon.SpeciesSparkPup)
	_ = transport.SaveToFile(filepath.Join(tmpDir, "faisca.bitmon"), pet2)

	srv, err := NewServer(filePath)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/farm", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from /api/farm, got %d: %s", w.Code, w.Body.String())
	}

	var list []BitmonResponse
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatalf("failed to decode JSON list: %v", err)
	}

	if len(list) != 2 {
		t.Fatalf("expected 2 pets in farm, got %d", len(list))
	}
}






