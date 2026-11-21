package portal

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"time"

	"bitmon/pkg/bitmon"
	"bitmon/pkg/render"
	"bitmon/pkg/render/digimon"
	"bitmon/pkg/render/shapes"
	"bitmon/pkg/transport"
)

// BitmonResponse representa os dados enviados para a interface web / mobile
type BitmonResponse struct {
	Name         string `json:"name"`
	SpeciesID    uint8  `json:"species_id"`
	SpeciesName  string `json:"species_name"`
	ShapeID      uint8  `json:"shape_id"`
	ShapeName    string `json:"shape_name"`
	ElementID    uint8  `json:"element_id"`
	ElementName  string `json:"element_name"`
	Level        uint8  `json:"level"`
	Health       uint8  `json:"health"`
	HealthStatus string `json:"health_status"`
	XP           uint32 `json:"xp"`
	Hunger       uint8  `json:"hunger"`
	Energy       uint8  `json:"energy"`
	Happiness    uint8  `json:"happiness"`
	Generation    uint32 `json:"generation"`
	Base64        string `json:"b64"`
	SpriteDataURI string `json:"sprite_data_uri"`
}

// ActionRequest representa uma ação de cuidado recebida da interface
type ActionRequest struct {
	Action string `json:"action"` // "feed", "play", "sleep"
}

// CheckinRequest representa o envio de volta dos dados atualizados do celular para o PC
type CheckinRequest struct {
	Base64 string `json:"b64"`
}

// Server encapsula o servidor web do portal Bitmon
type Server struct {
	filePath string
	mu       sync.Mutex
	mux      *http.ServeMux
}

// NewServer cria um servidor de portal para o arquivo .bitmon especificado
func NewServer(filePath string) (*Server, error) {
	// Valida se o arquivo pode ser lido
	if _, err := transport.LoadFromFile(filePath); err != nil {
		return nil, fmt.Errorf("portal: unable to load %s: %w", filePath, err)
	}

	s := &Server{
		filePath: filePath,
		mux:      http.NewServeMux(),
	}

	s.routes()
	return s, nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Habilita CORS para permitir testes e conexões locais sem impedimento
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.mux.HandleFunc("/", s.handleRoot)
	s.mux.HandleFunc("/api/bitmon", s.handleBitmon)
	s.mux.HandleFunc("/api/render.png", s.handleRender)
	s.mux.HandleFunc("/api/action", s.handleAction)
	s.mux.HandleFunc("/api/checkout", s.handleCheckout)
	s.mux.HandleFunc("/api/checkin", s.handleCheckin)
	s.mux.HandleFunc("/api/raw", s.handleRaw)
	s.mux.HandleFunc("/download/bitmon.apk", s.handleDownloadAPK)
}

func renderPetGrid(pet *bitmon.Bitmon) *render.PixelGrid {
	stage := digimon.GetEvolutionStage(pet.Level)
	switch stage {
	case digimon.StageBaby:
		return digimon.BuildBabySprite(pet.GenesisDNA, pet.Health, render.PoseIdle1)
	case digimon.StageInTraining:
		return digimon.BuildInTrainingSprite(pet.GenesisDNA, pet.Health, render.PoseIdle1)
	default:
		if pet.SpeciesID <= 5 {
			return render.GenerateSprite(pet, render.PoseIdle1)
		}
		return shapes.BuildShapeSprite(pet.SpeciesID, pet.GenesisDNA, pet.Health, render.PoseIdle1)
	}
}

func (s *Server) buildResponse(pet *bitmon.Bitmon) (*BitmonResponse, error) {
	data, err := pet.Encode()
	if err != nil {
		return nil, err
	}

	statusStr := "Normal"
	switch pet.Health {
	case bitmon.HealthSleeping:
		statusStr = "Dormindo"
	case bitmon.HealthSick:
		statusStr = "Doente"
	case bitmon.HealthInTransit:
		statusStr = "Em Viagem"
	}

	shapeID := pet.GenesisDNA[0] % 14
	shapeName, _ := shapes.BodyShape(shapeID + 1).Info()
	elementID := pet.GenesisDNA[1] % 7
	elementNames := []string{"Fogo", "Água", "Planta", "Elétrico", "Sombra", "Luz", "Gelo"}
	elemName := "Desconhecido"
	if int(elementID) < len(elementNames) {
		elemName = elementNames[elementID]
	}

	grid := renderPetGrid(pet)
	pngBytes, _ := render.ExportPNG(grid, 10)
	var spriteURI string
	if len(pngBytes) > 0 {
		spriteURI = "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes)
	}

	return &BitmonResponse{
		Name:          pet.Name,
		SpeciesID:     uint8(pet.SpeciesID),
		SpeciesName:   pet.SpeciesName(),
		ShapeID:       shapeID,
		ShapeName:     shapeName,
		ElementID:     elementID,
		ElementName:   elemName,
		Level:         pet.Level,
		Health:        uint8(pet.Health),
		HealthStatus:  statusStr,
		XP:            pet.XP,
		Hunger:        pet.Hunger,
		Energy:        pet.Energy,
		Happiness:     pet.Happiness,
		Generation:    pet.Generation,
		Base64:        base64.StdEncoding.EncodeToString(data),
		SpriteDataURI: spriteURI,
	}, nil
}

func (s *Server) handleBitmon(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	pet, err := transport.LoadFromFile(s.filePath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp, err := s.buildResponse(pet)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (s *Server) handleRender(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	pet, err := transport.LoadFromFile(s.filePath)
	s.mu.Unlock()

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	grid := renderPetGrid(pet)
	pngBytes, err := render.ExportPNG(grid, 10) // 16x16 -> 160x160 px
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	_, _ = w.Write(pngBytes)
}

func (s *Server) handleAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ActionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid body", http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	pet, err := transport.LoadFromFile(s.filePath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if pet.Health == bitmon.HealthInTransit {
		http.Error(w, "O Bitmon está ausente em outra sala (Celular). Devolva-o para interagir.", http.StatusConflict)
		return
	}

	now := time.Now().UTC()
	pet.SimulateTimePassage(now)

	switch req.Action {
	case "feed":
		if pet.Hunger >= 20 {
			pet.Hunger -= 20
		} else {
			pet.Hunger = 0
		}
		pet.XP += 25
		pet.Generation++
		pet.LastCareTime = now
	case "play":
		if pet.Happiness <= 85 {
			pet.Happiness += 15
		} else {
			pet.Happiness = 100
		}
		if pet.Energy >= 10 {
			pet.Energy -= 10
		}
		pet.XP += 35
		pet.Generation++
		pet.LastCareTime = now
	case "sleep":
		pet.Energy = 100
		pet.Health = bitmon.HealthNormal
		pet.XP += 10
		pet.Generation++
		pet.LastCareTime = now
	default:
		http.Error(w, "Unknown action", http.StatusBadRequest)
		return
	}

	// Atualiza nível conforme XP
	if pet.XP >= uint32(pet.Level)*100 {
		pet.Level++
	}

	if err := transport.SaveToFile(s.filePath, pet); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp, err := s.buildResponse(pet)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (s *Server) handleCheckout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	pet, err := transport.LoadFromFile(s.filePath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if pet.Health == bitmon.HealthInTransit {
		http.Error(w, "Bitmon already checked out", http.StatusConflict)
		return
	}

	// Cópia para o celular com HealthNormal
	traveler := *pet
	traveler.Health = bitmon.HealthNormal
	traveler.Generation++

	// O arquivo do PC passa para HealthInTransit
	pet.Health = bitmon.HealthInTransit
	pet.Generation++

	if err := transport.SaveToFile(s.filePath, pet); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if r.URL.Query().Get("format") == "raw" || r.Header.Get("Accept") == "application/octet-stream" {
		data, err := traveler.Encode()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
		return
	}

	resp, err := s.buildResponse(&traveler)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (s *Server) handleCheckin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CheckinRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid body", http.StatusBadRequest)
		return
	}

	rawBytes, err := base64.StdEncoding.DecodeString(req.Base64)
	if err != nil {
		http.Error(w, "Invalid base64 payload", http.StatusBadRequest)
		return
	}

	phonePet, err := bitmon.Decode(rawBytes)
	if err != nil {
		http.Error(w, fmt.Sprintf("Corrupt bitmon payload: %v", err), http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Restaura no arquivo do PC como HealthNormal
	phonePet.Health = bitmon.HealthNormal
	phonePet.Generation++

	if err := transport.SaveToFile(s.filePath, phonePet); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp, err := s.buildResponse(phonePet)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (s *Server) handleRaw(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("action") == "checkout" {
		if r.Method != http.MethodGet && r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		s.mu.Lock()
		defer s.mu.Unlock()

		pet, err := transport.LoadFromFile(s.filePath)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if pet.Health == bitmon.HealthInTransit {
			http.Error(w, "Bitmon already checked out", http.StatusConflict)
			return
		}

		traveler := *pet
		traveler.Health = bitmon.HealthNormal
		traveler.Generation++

		pet.Health = bitmon.HealthInTransit
		pet.Generation++

		if err := transport.SaveToFile(s.filePath, pet); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		data, err := traveler.Encode()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
		return
	}

	switch r.Method {
	case http.MethodGet:
		s.mu.Lock()
		defer s.mu.Unlock()

		pet, err := transport.LoadFromFile(s.filePath)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		data, err := pet.Encode()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)

	case http.MethodPost:
		payload, err := io.ReadAll(io.LimitReader(r.Body, 128))
		if err != nil || len(payload) == 0 {
			http.Error(w, "empty or unreadable body", http.StatusBadRequest)
			return
		}

		importedPet, err := bitmon.Decode(payload)
		if err != nil {
			http.Error(w, fmt.Sprintf("invalid bitmon binary: %v", err), http.StatusBadRequest)
			return
		}

		s.mu.Lock()
		defer s.mu.Unlock()

		importedPet.Health = bitmon.HealthNormal
		importedPet.Generation++

		if err := transport.SaveToFile(s.filePath, importedPet); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleDownloadAPK(w http.ResponseWriter, r *http.Request) {
	candidates := []string{
		"clients/android/app/build/outputs/apk/debug/app-debug.apk",
		"bitmon.apk",
		"/mnt/c/Users/lacky/Downloads/bitmon.apk",
	}

	for _, path := range candidates {
		if data, err := os.ReadFile(path); err == nil && len(data) > 0 {
			w.Header().Set("Content-Type", "application/vnd.android.package-archive")
			w.Header().Set("Content-Disposition", `attachment; filename="bitmon.apk"`)
			w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(data)
			return
		}
	}

	http.Error(w, "APK não encontrado. Execute ./gradlew assembleDebug em clients/android/", http.StatusNotFound)
}

func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
	_, _ = w.Write([]byte(portalHTML))
}

const portalHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0, maximum-scale=1.0, user-scalable=no">
<meta name="apple-mobile-web-app-capable" content="yes">
<meta name="apple-mobile-web-app-status-bar-style" content="default">
<meta name="apple-mobile-web-app-title" content="Bitmon">
<meta name="mobile-web-app-capable" content="yes">
<meta name="theme-color" content="#F8F9FE">
<title>Bitmon • Modern Pet Portal 🐾</title>
<style>
  :root {
    --bg-main: #F8F9FE;
    --bg-white: #FFFFFF;
    --text-primary: #1E2022;
    --text-secondary: #72777A;
    --text-dim: #9EA3AE;
    --accent-purple: #7B61FF;
    --accent-purple-light: #EAE6FE;
    
    /* Paleta Pastel mohbiledesign.jpg */
    --hero-bg: #BCE3FD;
    --hero-text: #0C3B5E;
    --hero-sub: #1A5682;
    
    --card-blue: #CBE5FF;
    --card-text-blue: #0E3E6A;
    
    --card-aqua: #C2F0F7;
    --card-text-aqua: #084A54;
    
    --card-mint: #C3F4DE;
    --card-text-mint: #0C4C33;
    
    --card-pink: #FED5E9;
    --card-text-pink: #66133C;
    
    --card-lime: #DAF5BE;
    --card-text-lime: #264C09;
    
    --card-lavender: #E1D7FE;
    --card-text-lavender: #3C227E;
    
    --pill-border: #C5B8FA;
    --nav-bg: #F4F5F8;
    
    /* Liquid Flask Colors */
    --liquid-orange: #FF9F43;
    --liquid-mint: #10AC84;
    --liquid-pink: #FF6B81;
    --liquid-purple: #7B61FF;
    --flask-bg: #F4F6FA;
    --flask-border: #D2D8E4;
  }
  
  * {
    box-sizing: border-box;
    margin: 0;
    padding: 0;
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif;
    -webkit-tap-highlight-color: transparent;
  }
  
  body {
    background-color: var(--bg-main);
    color: var(--text-primary);
    display: flex;
    justify-content: center;
    min-height: 100vh;
    padding: 16px 14px 90px 14px;
  }
  
  .app-container {
    width: 100%;
    max-width: 420px;
    display: flex;
    flex-direction: column;
    position: relative;
  }
  
  /* 1. Header */
  .top-header {
    display: flex;
    align-items: center;
    padding-bottom: 14px;
  }
  .avatar-circle {
    height: 46px;
    width: 46px;
    border-radius: 50%;
    background: var(--card-lavender);
    border: 2px solid var(--pill-border);
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 1.4rem;
    box-shadow: 0 4px 10px rgba(123, 97, 255, 0.15);
  }
  .header-info {
    flex: 1;
    padding-left: 12px;
  }
  .header-title {
    font-size: 1.05rem;
    font-weight: 800;
    color: var(--text-primary);
  }
  .header-sub {
    font-size: 0.78rem;
    color: var(--text-secondary);
  }
  .badge-status {
    background: #EAF9EC;
    color: #1B5E20;
    border: 1px solid #A5D6A7;
    font-size: 0.75rem;
    font-weight: 700;
    padding: 4px 10px;
    border-radius: 20px;
  }

  /* 2. Interactive Liquid Flasks / Vials */
  .flasks-row {
    display: flex;
    justify-content: space-between;
    padding-bottom: 16px;
    gap: 10px;
  }
  .flask-item {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    cursor: pointer;
    transition: transform 0.15s ease;
  }
  .flask-item:active {
    transform: scale(0.94);
  }
  .flask-vial {
    width: 52px;
    height: 70px;
    background: var(--flask-bg);
    border: 1.5px solid var(--flask-border);
    border-radius: 18px;
    position: relative;
    overflow: hidden;
    box-shadow: 0 4px 10px rgba(0,0,0,0.03);
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .flask-liquid {
    position: absolute;
    bottom: 0;
    left: 0;
    right: 0;
    border-radius: 0 0 16px 16px;
    transition: height 0.4s ease, opacity 0.4s ease;
    z-index: 1;
  }
  .liquid-orange {
    background: linear-gradient(180deg, #FFA959 0%, #FF9F43 100%);
    box-shadow: 0 -2px 6px rgba(255, 159, 67, 0.3);
  }
  .liquid-mint {
    background: linear-gradient(180deg, #2ED573 0%, #10AC84 100%);
    box-shadow: 0 -2px 6px rgba(16, 172, 132, 0.3);
  }
  .liquid-pink {
    background: linear-gradient(180deg, #FF8096 0%, #FF6B81 100%);
    box-shadow: 0 -2px 6px rgba(255, 107, 129, 0.3);
  }
  .liquid-purple {
    background: linear-gradient(180deg, #9C88FF 0%, #7B61FF 100%);
    box-shadow: 0 -2px 6px rgba(123, 97, 255, 0.3);
  }
  .flask-icon {
    position: relative;
    z-index: 2;
    font-size: 1.35rem;
    pointer-events: none;
    text-shadow: 0 1px 3px rgba(255,255,255,0.8);
  }
  .flask-label {
    font-size: 0.72rem;
    font-weight: 700;
    color: var(--text-primary);
    margin-top: 5px;
  }

  /* 3. Habitat Header (Above Card) */
  .habitat-header {
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    margin-bottom: 8px;
    padding: 0 2px;
  }
  .habitat-title-wrap {
    display: flex;
    align-items: baseline;
    gap: 4px;
  }
  .habitat-name {
    font-size: 1.25rem;
    font-weight: 900;
    color: var(--text-primary);
  }
  .habitat-meta {
    font-size: 0.85rem;
    font-weight: 700;
    color: var(--text-secondary);
  }
  .habitat-badge {
    background: #EAF9EC;
    color: #1B5E20;
    border: 1px solid #A5D6A7;
    font-size: 0.72rem;
    font-weight: 800;
    padding: 3px 8px;
    border-radius: 12px;
  }

  /* 4. Habitat Playground Card (~230px, Open Canvas, Roaming Animation) */
  .hero-card.habitat-playground {
    background: linear-gradient(180deg, #C9E9FE 0%, #B2DCF9 100%);
    border: 2px solid #99D1FA;
    border-radius: 26px;
    min-height: 230px;
    padding: 16px;
    display: flex;
    align-items: center;
    justify-content: center;
    position: relative;
    overflow: hidden;
    box-shadow: 0 10px 24px rgba(188, 227, 253, 0.5);
    margin-bottom: 6px;
    cursor: pointer;
    transition: transform 0.15s ease, box-shadow 0.15s ease;
  }
  .hero-card.habitat-playground:active {
    transform: scale(0.98);
  }
  .habitat-hint-badge {
    position: absolute;
    top: 10px;
    background: rgba(255, 255, 255, 0.85);
    color: #0C3B5E;
    font-size: 0.68rem;
    font-weight: 800;
    padding: 3px 10px;
    border-radius: 12px;
    z-index: 5;
    box-shadow: 0 2px 6px rgba(0,0,0,0.08);
  }
  .habitat-floor {
    position: absolute;
    bottom: 0;
    left: 0;
    right: 0;
    height: 40px;
    background: rgba(255, 255, 255, 0.2);
    border-top: 1px solid rgba(255, 255, 255, 0.35);
  }
  .wandering-sprite {
    width: 90px;
    height: 90px;
    image-rendering: pixelated;
    filter: drop-shadow(0 8px 14px rgba(12, 59, 94, 0.3));
    z-index: 2;
    animation: roamPlayground 6s ease-in-out infinite alternate;
  }
  @keyframes roamPlayground {
    0% { transform: translate(-65px, 12px) scaleX(1); }
    25% { transform: translate(-20px, -22px) scaleX(1); }
    48% { transform: translate(35px, 6px) scaleX(1); }
    52% { transform: translate(35px, 6px) scaleX(-1); }
    75% { transform: translate(65px, -18px) scaleX(-1); }
    100% { transform: translate(-5px, 15px) scaleX(-1); }
  }

  /* Carousel Dots */
  .carousel-dots {
    display: flex;
    justify-content: center;
    gap: 6px;
    padding: 6px 0 14px 0;
  }
  .dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: #D1D5DB;
  }
  .dot.active {
    background: var(--accent-purple);
    width: 8px;
  }

  /* Section Title */
  .section-title {
    font-size: 1.15rem;
    font-weight: 800;
    color: var(--text-primary);
    margin: 6px 0 10px 0;
    letter-spacing: -0.3px;
  }

  /* 5. Services Grid (3 Columns) */
  .services-grid {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 8px;
    margin-bottom: 16px;
  }
  .service-card {
    border-radius: 18px;
    min-height: 92px;
    padding: 10px 6px;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    text-align: center;
    cursor: pointer;
    transition: transform 0.15s ease, box-shadow 0.15s ease;
    user-select: none;
  }
  .service-card:active {
    transform: scale(0.95);
  }
  .card-icon {
    font-size: 1.45rem;
    margin-bottom: 2px;
  }
  .card-title {
    font-size: 0.8rem;
    font-weight: 800;
    letter-spacing: -0.2px;
  }
  .card-desc {
    font-size: 0.65rem;
    font-weight: 600;
    opacity: 0.85;
    margin-top: 1px;
  }

  /* Card Color Themes */
  .card-blue {
    background: var(--card-blue);
    color: var(--card-text-blue);
    box-shadow: 0 4px 14px rgba(203, 229, 255, 0.4);
  }
  .card-aqua {
    background: var(--card-aqua);
    color: var(--card-text-aqua);
    box-shadow: 0 4px 14px rgba(194, 240, 247, 0.4);
  }
  .card-mint {
    background: var(--card-mint);
    color: var(--card-text-mint);
    box-shadow: 0 4px 14px rgba(195, 244, 222, 0.4);
  }
  .card-pink {
    background: var(--card-pink);
    color: var(--card-text-pink);
    box-shadow: 0 4px 14px rgba(254, 213, 233, 0.4);
  }
  .card-lime {
    background: var(--card-lime);
    color: var(--card-text-lime);
    box-shadow: 0 4px 14px rgba(218, 245, 190, 0.4);
  }
  .card-lavender {
    background: var(--card-lavender);
    color: var(--card-text-lavender);
    box-shadow: 0 4px 14px rgba(225, 215, 254, 0.4);
  }

  /* 6. Console / Operations Box */
  .console-box {
    background: var(--bg-white);
    border: 1px solid #EAEFF5;
    border-radius: 22px;
    padding: 16px;
    box-shadow: 0 4px 16px rgba(0,0,0,0.02);
    margin-bottom: 20px;
  }
  .console-header {
    font-size: 0.95rem;
    font-weight: 800;
    color: var(--text-primary);
    margin-bottom: 10px;
  }
  .status-box {
    background: #F1F3F9;
    color: var(--text-primary);
    padding: 12px;
    border-radius: 14px;
    font-size: 0.78rem;
    font-weight: 600;
    line-height: 1.4;
    text-align: center;
    margin-bottom: 12px;
  }
  .btn-apk {
    display: block;
    width: 100%;
    padding: 12px;
    background: var(--accent-purple);
    color: #FFFFFF;
    text-decoration: none;
    font-weight: 800;
    font-size: 0.85rem;
    border-radius: 14px;
    text-align: center;
    box-shadow: 0 6px 16px rgba(123, 97, 255, 0.25);
    transition: transform 0.15s ease;
  }
  .btn-apk:active {
    transform: scale(0.98);
  }

  /* 7. Bottom Floating Pill Nav (Directly from mohbiledesign.jpg) */
  .bottom-nav-pill {
    position: fixed;
    bottom: 18px;
    left: 50%;
    transform: translateX(-50%);
    width: 220px;
    height: 56px;
    background: var(--nav-bg);
    border-radius: 30px;
    display: flex;
    align-items: center;
    justify-content: center;
    box-shadow: 0 10px 30px rgba(0,0,0,0.09);
    z-index: 50;
    border: 1px solid rgba(255,255,255,0.7);
    backdrop-filter: blur(10px);
  }
  .nav-item {
    width: 44px;
    height: 44px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 1.25rem;
    cursor: pointer;
    margin: 0 6px;
    border-radius: 50%;
    transition: all 0.2s;
  }
  .nav-item.active {
    background: var(--accent-purple);
    color: #FFFFFF;
    box-shadow: 0 4px 12px rgba(123, 97, 255, 0.35);
  }

  /* Modals */
  .modal-overlay {
    display: none;
    position: fixed;
    top: 0; left: 0; right: 0; bottom: 0;
    background: rgba(20, 24, 30, 0.6);
    backdrop-filter: blur(6px);
    z-index: 100;
    justify-content: center;
    align-items: center;
    padding: 16px;
  }
  .modal-box {
    background: var(--bg-white);
    border-radius: 24px;
    padding: 22px;
    max-width: 340px;
    width: 100%;
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
    gap: 12px;
    box-shadow: 0 20px 40px rgba(0,0,0,0.15);
  }
  .modal-box h3 {
    font-size: 1.15rem;
    font-weight: 800;
    color: var(--text-primary);
  }
  .modal-box p {
    font-size: 0.78rem;
    color: var(--text-secondary);
  }
  .modal-box textarea, .modal-box input {
    width: 100%;
    background: #F1F3F9;
    color: var(--text-primary);
    border: 1px solid #E2E8F0;
    border-radius: 12px;
    padding: 10px;
    font-size: 0.8rem;
    box-sizing: border-box;
  }
  .btn-modal {
    width: 100%;
    padding: 12px;
    border: none;
    border-radius: 14px;
    font-weight: 800;
    font-size: 0.85rem;
    cursor: pointer;
  }
  .btn-modal-primary {
    background: var(--accent-purple);
    color: #FFFFFF;
  }
  .btn-modal-cancel {
    background: #F1F3F9;
    color: var(--text-secondary);
  }

  /* 7. IMMERSIVE FARM NATURE VIEW (mobiledeisignfarm.jpg) */
  #farmView {
    display: none;
    position: fixed;
    top: 0; left: 0; right: 0; bottom: 0;
    z-index: 100;
    background: linear-gradient(180deg, #7BD776 0%, #42B355 100%);
    background-image: 
      radial-gradient(#56C26A 16%, transparent 17%),
      linear-gradient(180deg, #7BD776 0%, #42B355 100%);
    background-size: 28px 28px, 100% 100%;
    border: 10px solid #257A38;
    box-sizing: border-box;
    overflow: hidden;
    flex-direction: column;
    justify-content: space-between;
  }
  .farm-top-bar {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 16px;
    z-index: 10;
  }
  .btn-exit-farm {
    background: rgba(255, 255, 255, 0.95);
    color: #1B4323;
    border: 2px solid #257A38;
    border-radius: 20px;
    font-size: 0.82rem;
    font-weight: 800;
    padding: 8px 16px;
    cursor: pointer;
    box-shadow: 0 4px 10px rgba(0,0,0,0.15);
    transition: transform 0.15s ease;
  }
  .btn-exit-farm:active {
    transform: scale(0.95);
  }
  .farm-title-badge {
    background: #1B4323;
    color: #FFFFFF;
    font-size: 0.8rem;
    font-weight: 800;
    padding: 6px 14px;
    border-radius: 20px;
    box-shadow: 0 4px 10px rgba(0,0,0,0.2);
  }
  .farm-pasture {
    flex: 1;
    position: relative;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .nature-prop {
    position: absolute;
    user-select: none;
    pointer-events: none;
    filter: drop-shadow(0 2px 4px rgba(0,0,0,0.15));
  }
  .prop-tl { top: 30px; left: 30px; font-size: 1.8rem; }
  .prop-tr { top: 50px; right: 35px; font-size: 1.8rem; }
  .prop-log { top: 90px; font-size: 3.2rem; }
  .prop-bl { bottom: 40px; left: 45px; font-size: 1.6rem; }
  .prop-br { bottom: 50px; right: 40px; font-size: 1.6rem; }

  .farm-sprite {
    width: 110px;
    height: 110px;
    image-rendering: pixelated;
    filter: drop-shadow(0 12px 20px rgba(27, 67, 35, 0.45));
    z-index: 5;
    position: relative;
    animation: farmWanderLarge 7s ease-in-out infinite alternate;
  }
  @keyframes farmWanderLarge {
    0% { transform: translate(-100px, 35px) scaleX(1); }
    25% { transform: translate(-30px, -50px) scaleX(1); }
    48% { transform: translate(50px, 20px) scaleX(1); }
    52% { transform: translate(50px, 20px) scaleX(-1); }
    75% { transform: translate(110px, -35px) scaleX(-1); }
    100% { transform: translate(-20px, 45px) scaleX(-1); }
  }

  .farm-reaction {
    position: absolute;
    font-size: 2.4rem;
    z-index: 20;
    opacity: 0;
    pointer-events: none;
    transform: translateY(0);
    transition: transform 1s ease-out, opacity 1s ease-out;
  }

  /* Bottom Card Fan Deck (from mobiledeisignfarm.jpg) */
  .farm-dock {
    background: rgba(27, 67, 35, 0.9);
    backdrop-filter: blur(8px);
    border-top: 2px solid rgba(255, 255, 255, 0.25);
    padding: 12px 10px 24px 10px;
    display: flex;
    justify-content: center;
    gap: 8px;
    z-index: 10;
  }
  .farm-action-card {
    flex: 1;
    max-width: 90px;
    background: #FFFFFF;
    border: 2px solid #E2E8F0;
    border-radius: 16px;
    padding: 8px 4px;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    box-shadow: 0 6px 14px rgba(0,0,0,0.18);
    transition: transform 0.15s ease;
    user-select: none;
  }
  .farm-action-card:active {
    transform: scale(0.92) translateY(-4px);
  }
  .farm-card-icon {
    font-size: 1.5rem;
    margin-bottom: 2px;
  }
  .farm-card-title {
    font-size: 0.75rem;
    font-weight: 800;
    color: #1E2022;
  }
  .farm-card-desc {
    font-size: 0.62rem;
    font-weight: 600;
    color: #72777A;
    margin-top: 1px;
  }
</style>
</head>
<body>

<div class="app-container">

  <!-- 1. Header -->
  <div class="top-header">
    <div class="avatar-circle">👾</div>
    <div class="header-info">
      <div class="header-title">Olá, Treinador 👋</div>
      <div class="header-sub">Bitmon Web Portal</div>
    </div>
    <div class="badge-status">🟢 Online</div>
  </div>

  <!-- 2. Interactive Liquid Flasks / Vials (Fome, Energia, Feliz, XP) -->
  <div class="flasks-row">
    <!-- Flask 1: Fome (Saciado) -->
    <div class="flask-item" onclick="sendAction('feed')" title="Alimentar (-20% Fome)">
      <div class="flask-vial">
        <div id="flaskHungerLiquid" class="flask-liquid liquid-orange" style="height: 75%;"></div>
        <div class="flask-icon">🍖</div>
      </div>
      <div class="flask-label">Fome</div>
    </div>

    <!-- Flask 2: Energia -->
    <div class="flask-item" onclick="sendAction('sleep')" title="Descansar (Recarregar 100%)">
      <div class="flask-vial">
        <div id="flaskEnergyLiquid" class="flask-liquid liquid-mint" style="height: 100%;"></div>
        <div class="flask-icon">⚡</div>
      </div>
      <div class="flask-label">Energia</div>
    </div>

    <!-- Flask 3: Felicidade -->
    <div class="flask-item" onclick="sendAction('play')" title="Brincar (+25 XP e Felicidade)">
      <div class="flask-vial">
        <div id="flaskHappyLiquid" class="flask-liquid liquid-pink" style="height: 90%;"></div>
        <div class="flask-icon">💖</div>
      </div>
      <div class="flask-label">Feliz</div>
    </div>

    <!-- Flask 4: XP / Nível -->
    <div class="flask-item" onclick="openLevelInfo()" title="Progresso de Nível">
      <div class="flask-vial">
        <div id="flaskXpLiquid" class="flask-liquid liquid-purple" style="height: 45%;"></div>
        <div class="flask-icon">⭐</div>
      </div>
      <div class="flask-label">XP</div>
    </div>
  </div>

  <!-- 3. Pet Title Header (Above Habitat) -->
  <div class="habitat-header">
    <div class="habitat-title-wrap">
      <span id="petName" class="habitat-name">Carregando...</span>
      <span id="petMeta" class="habitat-meta"> • Nível 1</span>
    </div>
    <div id="carrierBadge" class="habitat-badge">NA SALA PC 💻</div>
  </div>

  <!-- 4. Hero Card: Habitat Playground (~230px, Open Canvas, Roaming Creature) -->
  <div class="hero-card habitat-playground" onclick="openFarmMode()" title="Toque para navegar pela Fazenda de Bitmon!">
    <div class="habitat-hint-badge">🌿 Toque para abrir a Fazenda</div>
    <div class="habitat-floor"></div>
    <img id="petSprite" class="pet-sprite wandering-sprite" src="/api/render.png" alt="Bitmon Sprite">
  </div>

  <!-- Pagination Dots -->
  <div class="carousel-dots">
    <div class="dot active"></div>
    <div class="dot"></div>
    <div class="dot"></div>
  </div>

  <!-- 5. Section Title -->
  <div class="section-title">Serviços &amp; Conexões</div>

  <!-- 6. 6 Pastel Service Cards Grid (3 Columns) -->
  <div class="services-grid">
    <!-- Card 1: Feed (Pastel Blue) -->
    <div class="service-card card-blue" onclick="sendAction('feed')">
      <div class="card-icon">🍖</div>
      <div class="card-title">Alimentar</div>
      <div class="card-desc">-20% Fome</div>
    </div>

    <!-- Card 2: Play (Pastel Aqua) -->
    <div class="service-card card-aqua" onclick="sendAction('play')">
      <div class="card-icon">⚽</div>
      <div class="card-title">Brincar</div>
      <div class="card-desc">+25 XP</div>
    </div>

    <!-- Card 3: Cloud Trade (Pastel Pink) -->
    <div class="service-card card-pink" onclick="openRelayModal()">
      <div class="card-icon">☁️</div>
      <div class="card-title">Troca 4G</div>
      <div class="card-desc">Nuvem</div>
    </div>

    <!-- Card 4: Checkout / Trazer PC (Pastel Mint) -->
    <div id="transferBtn" class="service-card card-mint" onclick="toggleCarrier()">
      <div class="card-icon">🚀</div>
      <div id="transferLabel" class="card-title">Embarcar Celular</div>
      <div class="card-desc">Checkout</div>
    </div>

    <!-- Card 5: Sleep / Descansar (Pastel Lavender) -->
    <div class="service-card card-lavender" onclick="sendAction('sleep')">
      <div class="card-icon">💤</div>
      <div class="card-title">Descansar</div>
      <div class="card-desc">100% Energia</div>
    </div>

    <!-- Card 6: QR Code / Beam (Pastel Lime) -->
    <div class="service-card card-lime" onclick="openExportModal()">
      <div class="card-icon">📷</div>
      <div class="card-title">Código QR</div>
      <div class="card-desc">Transferir</div>
    </div>
  </div>

  <!-- 7. Operations Console Box -->
  <div class="console-box">
    <div class="console-header">⚡ Centro de Operações</div>
    <div id="statusMsg" class="status-box">Portal Pronto</div>
    <a href="/download/bitmon.apk" download="bitmon.apk" class="btn-apk">
      📱 Baixar App Nativo Android (.apk)
    </a>
  </div>

</div>

<!-- 8. Floating Bottom Navigation Bar (Pill) -->
<div class="bottom-nav-pill">
  <div class="nav-item active">🏠</div>
  <div class="nav-item" onclick="openRelayModal()">☁️</div>
  <div class="nav-item" onclick="openScanModal()">📷</div>
</div>

<!-- 9. IMMERSIVE FARM NATURE VIEW (mobiledeisignfarm.jpg) -->
<div id="farmView">
  <!-- Top Bar: Back to Carrier & Title Badge -->
  <div class="farm-top-bar">
    <button class="btn-exit-farm" onclick="closeFarmMode()">🔙 Voltar ao Painel</button>
    <div id="farmTitleBadge" class="farm-title-badge">🐾 Sparky • Fazenda</div>
  </div>

  <!-- Open Top-Down Nature Pasture -->
  <div class="farm-pasture">
    <div class="nature-prop prop-tl">🍀 🌸<br>🌿</div>
    <div class="nature-prop prop-tr">🍄 🍀<br>🌼</div>
    <div class="nature-prop prop-log">🪵</div>
    <div class="nature-prop prop-bl">🌸 🌿</div>
    <div class="nature-prop prop-br">🍀 🍄</div>

    <!-- Floating Reaction Emoji -->
    <div id="farmReaction" class="farm-reaction">💖</div>

    <!-- Roaming Pet Sprite in Field -->
    <img id="farmSprite" class="farm-sprite" src="/api/render.png" alt="Bitmon Sprite">
  </div>

  <!-- Bottom Action Card Deck (from mobiledeisignfarm.jpg) -->
  <div class="farm-dock">
    <!-- Card 1: Feed -->
    <div class="farm-action-card" onclick="farmAction('feed', '🍖😋')">
      <div class="farm-card-icon">🍖</div>
      <div class="farm-card-title">Alimentar</div>
      <div class="farm-card-desc">-20% Fome</div>
    </div>

    <!-- Card 2: Play -->
    <div class="farm-action-card" onclick="farmAction('play', '⚽🎉')">
      <div class="farm-card-icon">⚽</div>
      <div class="farm-card-title">Brincar</div>
      <div class="farm-card-desc">+25 XP</div>
    </div>

    <!-- Card 3: Rest -->
    <div class="farm-action-card" onclick="farmAction('sleep', '💤✨')">
      <div class="farm-card-icon">💤</div>
      <div class="farm-card-title">Descansar</div>
      <div class="farm-card-desc">100% Energia</div>
    </div>

    <!-- Card 4: Pet -->
    <div class="farm-action-card" onclick="farmAction('pet', '💖🥰')">
      <div class="farm-card-icon">💖</div>
      <div class="farm-card-title">Carinho</div>
      <div class="farm-card-desc">+Feliz</div>
    </div>
  </div>
</div>

<!-- Modal Exportar / QR Code -->
<div id="exportModal" class="modal-overlay">
  <div class="modal-box">
    <h3>📡 Código do Bitmon</h3>
    <p>Copie para restaurar no terminal via:<br><code style="color:var(--accent-purple); font-weight:bold;">./bitmon receive draco.bitmon</code></p>
    <textarea id="exportB64" readonly rows="3"></textarea>
    <button class="btn-modal btn-modal-primary" onclick="copyB64()">📋 Copiar Código</button>
    <button class="btn-modal btn-modal-cancel" onclick="closeModal('exportModal')">Fechar</button>
  </div>
</div>

<!-- Modal Importar Câmera / QR Code -->
<div id="scanModal" class="modal-overlay">
  <div class="modal-box">
    <h3>📷 Escanear Bitmon</h3>
    <p>Aponte a câmera para o QR Code na tela:</p>

    <div style="position:relative; width:220px; height:220px; border-radius:18px; overflow:hidden; border:2px solid var(--accent-purple); background:#000;">
      <video id="scannerVideo" playsinline autoplay muted style="width:100%; height:100%; object-fit:cover;"></video>
      <div id="scanStatus" style="position:absolute; bottom:4px; left:0; right:0; font-size:0.7rem; color:#fff; background:rgba(0,0,0,0.6); padding:4px;">Iniciando...</div>
    </div>

    <button class="btn-modal btn-modal-cancel" style="font-size:0.75rem;" onclick="togglePasteSection()">⌨️ Ou colar código</button>
    <div id="pasteSection" style="display:none; width:100%;">
      <textarea id="importB64" placeholder="Cole o código aqui..." rows="2"></textarea>
      <button class="btn-modal btn-modal-primary" style="margin-top:6px;" onclick="importFromText()">📥 Carregar</button>
    </div>
    <button class="btn-modal btn-modal-cancel" onclick="closeModal('scanModal')">Fechar</button>
  </div>
</div>

<!-- Modal Cloud Relay (Troca por Código 4G) -->
<div id="relayModal" class="modal-overlay">
  <div class="modal-box">
    <h3>☁️ Troca por Código 4G</h3>
    <p>Digite o código de 6 dígitos para resgatar:</p>
    <input type="text" id="relayTradeCode" placeholder="Código (ex: 834-291)" maxlength="10">
    <button class="btn-modal btn-modal-primary" onclick="claimFromRelayModal()">📥 Resgatar da Nuvem</button>
    <button class="btn-modal btn-modal-cancel" onclick="closeModal('relayModal')">Fechar</button>
  </div>
</div>

<script>
let currentPet = null;
let isMobileCarrier = !!localStorage.getItem("bitmon_carrier");

function crc32(bytes) {
  let table = new Uint32Array(256);
  for (let i = 0; i < 256; i++) {
    let c = i;
    for (let k = 0; k < 8; k++) {
      c = (c & 1) ? (0xEDB88320 ^ (c >>> 1)) : (c >>> 1);
    }
    table[i] = c;
  }
  let crc = 0 ^ (-1);
  for (let i = 0; i < bytes.length; i++) {
    crc = (crc >>> 8) ^ table[(crc ^ bytes[i]) & 0xFF];
  }
  return (crc ^ (-1)) >>> 0;
}

function syncBinaryPayload(pet) {
  if (!pet || !pet.b64) return;
  try {
    const binStr = atob(pet.b64);
    const buf = new Uint8Array(64);
    for (let i = 0; i < 64; i++) buf[i] = binStr.charCodeAt(i);

    buf[20] = (pet.xp >>> 24) & 0xFF;
    buf[21] = (pet.xp >>> 16) & 0xFF;
    buf[22] = (pet.xp >>> 8) & 0xFF;
    buf[23] = pet.xp & 0xFF;

    buf[24] = pet.level & 0xFF;
    buf[25] = pet.hunger & 0xFF;
    buf[26] = pet.energy & 0xFF;
    buf[27] = pet.happiness & 0xFF;
    buf[28] = 0;

    buf[30] = (pet.generation >>> 24) & 0xFF;
    buf[31] = (pet.generation >>> 16) & 0xFF;
    buf[32] = (pet.generation >>> 8) & 0xFF;
    buf[33] = pet.generation & 0xFF;

    const nowSec = Math.floor(Date.now() / 1000);
    buf[46] = (nowSec >>> 24) & 0xFF;
    buf[47] = (nowSec >>> 16) & 0xFF;
    buf[48] = (nowSec >>> 8) & 0xFF;
    buf[49] = nowSec & 0xFF;

    const sum = crc32(buf.subarray(0, 60));
    buf[60] = (sum >>> 24) & 0xFF;
    buf[61] = (sum >>> 16) & 0xFF;
    buf[62] = (sum >>> 8) & 0xFF;
    buf[63] = sum & 0xFF;

    let res = "";
    for (let i = 0; i < 64; i++) res += String.fromCharCode(buf[i]);
    pet.b64 = btoa(res);
  } catch (e) {
    console.error("Falha ao sincronizar binario:", e);
  }
}

function openLevelInfo() {
  if (!currentPet) return;
  alert("⭐ Status de Progresso:\n• Nível: " + currentPet.level + "\n• XP Acumulado: " + currentPet.xp + "\n• Próximo Nível: " + ((currentPet.level) * 100) + " XP\n• Geração: #" + currentPet.generation);
}

function updateUI() {
  const badge = document.getElementById("carrierBadge");
  const tLabel = document.getElementById("transferLabel");

  if (isMobileCarrier) {
    if (badge) {
      badge.innerText = "SALA CELULAR 📱";
      badge.style.background = "#FEF3C7";
      badge.style.color = "#92400E";
    }
    if (tLabel) tLabel.innerText = "Devolver PC";
  } else {
    if (badge) {
      badge.innerText = "SALA PC 💻";
      badge.style.background = "#E0F2FE";
      badge.style.color = "#0369A1";
    }
    if (tLabel) tLabel.innerText = "Embarcar Celular";
  }

  if (!currentPet) return;

  const pName = document.getElementById("petName");
  const pMeta = document.getElementById("petMeta");
  if (pName) pName.innerText = currentPet.name;
  if (pMeta) pMeta.innerText = " • Nível " + currentPet.level + " (" + (currentPet.species_name || "Bitmon") + ")";

  // Atualiza frascos de líquido (Fome/Saciado, Energia, Felicidade, XP)
  const satiety = Math.max(0, Math.min(100, 100 - (currentPet.hunger || 0)));
  const energy = Math.max(0, Math.min(100, currentPet.energy || 0));
  const happy = Math.max(0, Math.min(100, currentPet.happiness || 0));
  const xpProg = Math.max(10, Math.min(100, (currentPet.xp || 0) % 100));

  const hLiq = document.getElementById("flaskHungerLiquid");
  const eLiq = document.getElementById("flaskEnergyLiquid");
  const pLiq = document.getElementById("flaskHappyLiquid");
  const xLiq = document.getElementById("flaskXpLiquid");

  if (hLiq) {
    hLiq.style.height = satiety + "%";
    hLiq.style.opacity = (0.2 + 0.8 * (satiety / 100)).toFixed(2);
  }
  if (eLiq) {
    eLiq.style.height = energy + "%";
    eLiq.style.opacity = (0.2 + 0.8 * (energy / 100)).toFixed(2);
  }
  if (pLiq) {
    pLiq.style.height = happy + "%";
    pLiq.style.opacity = (0.2 + 0.8 * (happy / 100)).toFixed(2);
  }
  if (xLiq) {
    xLiq.style.height = xpProg + "%";
    xLiq.style.opacity = (0.3 + 0.7 * (xpProg / 100)).toFixed(2);
  }

  if (currentPet.sprite_data_uri) {
    const sImg = document.getElementById("petSprite");
    if (sImg) sImg.src = currentPet.sprite_data_uri;
    const fImg = document.getElementById("farmSprite");
    if (fImg) fImg.src = currentPet.sprite_data_uri;
  }

  const fBadge = document.getElementById("farmTitleBadge");
  if (fBadge) fBadge.innerText = "🐾 " + currentPet.name + " • Fazenda";
}

function openFarmMode() {
  if (!currentPet) {
    alert("Nenhum Bitmon carregado no momento!");
    return;
  }
  const fView = document.getElementById("farmView");
  if (fView) {
    fView.style.display = "flex";
  }
}

function closeFarmMode() {
  const fView = document.getElementById("farmView");
  if (fView) {
    fView.style.display = "none";
  }
}

function showFarmReaction(emoji) {
  const r = document.getElementById("farmReaction");
  if (!r) return;
  r.innerText = emoji;
  r.style.opacity = "1";
  r.style.transform = "translateY(-40px) scale(1.2)";
  setTimeout(() => {
    r.style.opacity = "0";
    r.style.transform = "translateY(-80px) scale(0.8)";
  }, 1000);
}

function farmAction(act, emoji) {
  showFarmReaction(emoji);
  if (act === "pet") {
    if (isMobileCarrier && currentPet) {
      currentPet.happiness = Math.min(100, (currentPet.happiness || 0) + 20);
      currentPet.xp = (currentPet.xp || 0) + 20;
      currentPet.generation = (currentPet.generation || 1) + 1;
      syncBinaryPayload(currentPet);
      localStorage.setItem("bitmon_carrier", JSON.stringify(currentPet));
      updateUI();
    } else {
      sendAction("play");
    }
  } else {
    sendAction(act);
  }
}

window.addEventListener("keydown", (e) => {
  if (e.key === "Escape") {
    closeFarmMode();
  }
});

async function fetchPet() {
  if (isMobileCarrier) {
    const raw = localStorage.getItem("bitmon_carrier");
    if (raw) {
      try {
        currentPet = JSON.parse(raw);
        updateUI();
        document.getElementById("statusMsg").innerText = "Sessão Móvel Carregada (Offline)";
        return;
      } catch (e) {}
    }
  }

  try {
    const res = await fetch("/api/bitmon");
    if (!res.ok) throw new Error("Portal offline");
    currentPet = await res.json();
    updateUI();
    document.getElementById("statusMsg").innerText = "Conectado ao PC • Dados Sincronizados";
  } catch (err) {
    document.getElementById("statusMsg").innerText = "Aguardando conexão com o PC...";
  }
}

async function sendAction(act) {
  if (!currentPet) return;

  if (isMobileCarrier) {
    if (act === "feed") {
      currentPet.hunger = Math.max(0, currentPet.hunger - 20);
      currentPet.xp += 15;
    } else if (act === "play") {
      currentPet.happiness = Math.min(100, currentPet.happiness + 15);
      currentPet.energy = Math.max(0, currentPet.energy - 10);
      currentPet.xp += 35;
    } else if (act === "sleep") {
      currentPet.energy = 100;
      currentPet.xp += 10;
    }
    currentPet.generation++;

    if (currentPet.xp >= currentPet.level * 100) {
      currentPet.level++;
      alert("✨ SUBIU DE NÍVEL! " + currentPet.name + " agora é Nível " + currentPet.level + "! 🎉");
    }

    syncBinaryPayload(currentPet);
    localStorage.setItem("bitmon_carrier", JSON.stringify(currentPet));
    updateUI();
    document.getElementById("statusMsg").innerText = "Ação offline registrada com sucesso!";
    return;
  }

  try {
    const res = await fetch("/api/action", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ action: act })
    });
    if (!res.ok) throw new Error(await res.text());
    currentPet = await res.json();
    updateUI();
    document.getElementById("statusMsg").innerText = "Ação executada com sucesso!";
  } catch (err) {
    alert("Falha: " + err.message);
  }
}

async function toggleCarrier() {
  if (isMobileCarrier) {
    try {
      const res = await fetch("/api/checkin", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ b64: currentPet.b64 })
      });
      if (!res.ok) throw new Error(await res.text());
      localStorage.removeItem("bitmon_carrier");
      isMobileCarrier = false;
      currentPet = await res.json();
      updateUI();
      document.getElementById("statusMsg").innerText = "✨ Devolvido com sucesso ao PC!";
      alert("🎉 Bem-vindo de volta ao PC!");
    } catch (err) {
      alert("Sem conexão com o PC. Use o botão 'Código QR' para transferir via código offline.");
    }
  } else {
    try {
      const res = await fetch("/api/checkout", { method: "POST" });
      if (!res.ok) throw new Error(await res.text());
      const traveler = await res.json();
      localStorage.setItem("bitmon_carrier", JSON.stringify(traveler));
      isMobileCarrier = true;
      currentPet = traveler;
      updateUI();
      document.getElementById("statusMsg").innerText = "🚀 Embarcado no celular com sucesso!";
      alert("🚀 Embarque concluído! Seu Bitmon agora reside no celular.");
    } catch (err) {
      alert("Erro ao embarcar: " + err.message);
    }
  }
}

function openExportModal() {
  if (!currentPet || !currentPet.b64) {
    alert("Nenhum Bitmon carregado.");
    return;
  }
  document.getElementById("exportB64").value = currentPet.b64;
  document.getElementById("exportModal").style.display = "flex";
}

function openRelayModal() {
  document.getElementById("relayModal").style.display = "flex";
}

function copyB64() {
  const txt = document.getElementById("exportB64");
  txt.select();
  navigator.clipboard.writeText(txt.value).then(() => {
    alert("Código copiado com sucesso!");
  });
}

function closeModal(id) {
  if (id === "scanModal") stopCamera();
  document.getElementById(id).style.display = "none";
}

let cameraStream = null;
let cameraTimer = null;

async function openScanModal() {
  document.getElementById("importB64").value = "";
  document.getElementById("pasteSection").style.display = "none";
  document.getElementById("scanModal").style.display = "flex";
  startCamera();
}

async function startCamera() {
  const video = document.getElementById("scannerVideo");
  const status = document.getElementById("scanStatus");
  status.innerText = "Iniciando câmera...";

  try {
    cameraStream = await navigator.mediaDevices.getUserMedia({
      video: { facingMode: "environment" }
    });
    video.srcObject = cameraStream;
    await video.play();

    if ('BarcodeDetector' in window) {
      const detector = new BarcodeDetector({ formats: ['qr_code'] });
      status.innerText = "Aponte para o QR Code!";
      cameraTimer = setInterval(async () => {
        try {
          const codes = await detector.detect(video);
          if (codes && codes.length > 0) {
            const raw = codes[0].rawValue;
            if (raw) {
              closeModal("scanModal");
              processImportPayload(raw);
            }
          }
        } catch (e) {}
      }, 200);
    } else {
      status.innerText = "Câmera ativa (Use 'colar código' se necessário)";
      document.getElementById("pasteSection").style.display = "block";
    }
  } catch (err) {
    status.innerText = "Câmera indisponível: " + err.message;
    document.getElementById("pasteSection").style.display = "block";
  }
}

function stopCamera() {
  if (cameraTimer) { clearInterval(cameraTimer); cameraTimer = null; }
  if (cameraStream) { cameraStream.getTracks().forEach(t => t.stop()); cameraStream = null; }
}

function togglePasteSection() {
  const sec = document.getElementById("pasteSection");
  sec.style.display = (sec.style.display === "none") ? "block" : "none";
}

function importFromText() {
  const val = document.getElementById("importB64").value.trim();
  if (!val) return;
  processImportPayload(val);
}

function processImportPayload(val) {
  let cleaned = val.trim();
  if (cleaned.includes("#b=")) cleaned = cleaned.split("#b=")[1];
  else if (cleaned.includes("?b=")) cleaned = cleaned.split("?b=")[1];
  cleaned = cleaned.replace(/^bitmon:\/\//, "");

  try {
    const raw = atob(cleaned);
    if (raw.length !== 64) {
      alert("Tamanho incorreto: pacote de 64 bytes esperado.");
      return;
    }
    if (raw.charCodeAt(0) !== 0x42 || raw.charCodeAt(1) !== 0x4D) {
      alert("Magic Bytes inválidos.");
      return;
    }

    let name = "";
    for (let i = 4; i < 20; i++) {
      if (raw.charCodeAt(i) === 0) break;
      name += raw.charAt(i);
    }

    const imported = {
      name: name,
      level: raw.charCodeAt(24),
      hunger: raw.charCodeAt(25),
      energy: raw.charCodeAt(26),
      happiness: raw.charCodeAt(27),
      health: raw.charCodeAt(28),
      generation: 1,
      xp: 0,
      b64: cleaned
    };

    localStorage.setItem("bitmon_carrier", JSON.stringify(imported));
    isMobileCarrier = true;
    currentPet = imported;
    updateUI();
    document.getElementById("statusMsg").innerText = "Bitmon " + name + " importado com sucesso!";
    alert("🎉 " + name + " importado com sucesso!");
  } catch (e) {
    alert("Erro ao decodificar: " + e.message);
  }
}

async function claimFromRelayModal() {
  const code = document.getElementById("relayTradeCode").value.trim().replace("-", "");
  if (!code) {
    alert("Digite o código de 6 dígitos.");
    return;
  }

  try {
    const res = await fetch("http://127.0.0.1:8082/api/relay/claim", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ code: code })
    });
    if (!res.ok) throw new Error(await res.text());
    const data = await res.json();
    closeModal("relayModal");
    processImportPayload(data.b64);
  } catch (err) {
    alert("Falha no resgate do Relay: " + err.message);
  }
}

fetchPet();
setInterval(fetchPet, 4000);
</script>
</body>
</html>
`
