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

  /* 2. Horizontal Category Pills */
  .category-row {
    display: flex;
    justify-content: space-between;
    padding-bottom: 16px;
    gap: 8px;
  }
  .cat-pill {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    cursor: pointer;
    transition: transform 0.15s ease;
  }
  .cat-pill:active {
    transform: scale(0.95);
  }
  .cat-box {
    width: 52px;
    height: 52px;
    background: var(--bg-white);
    border: 1.5px solid var(--pill-border);
    border-radius: 18px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 1.35rem;
    box-shadow: 0 4px 8px rgba(0,0,0,0.02);
  }
  .cat-label {
    font-size: 0.72rem;
    font-weight: 600;
    color: var(--text-primary);
    margin-top: 5px;
  }

  /* 3. Section Titles */
  .section-title {
    font-size: 1.15rem;
    font-weight: 800;
    color: var(--text-primary);
    margin: 6px 0 10px 0;
    letter-spacing: -0.3px;
  }

  /* 4. Hero Card (Special Offer style from design) */
  .hero-card {
    background: var(--hero-bg);
    border-radius: 26px;
    padding: 22px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    box-shadow: 0 12px 28px rgba(188, 227, 253, 0.45);
    position: relative;
    overflow: hidden;
  }
  .hero-left {
    flex: 1;
    z-index: 2;
  }
  .hero-name {
    font-size: 1.45rem;
    font-weight: 900;
    color: var(--hero-text);
    text-transform: capitalize;
  }
  .hero-meta {
    font-size: 0.82rem;
    font-weight: 700;
    color: var(--hero-sub);
    margin-top: 2px;
  }
  .hero-badge {
    display: inline-block;
    background: rgba(255,255,255,0.7);
    color: var(--hero-text);
    font-size: 0.7rem;
    font-weight: 800;
    padding: 4px 10px;
    border-radius: 14px;
    margin-top: 8px;
    backdrop-filter: blur(4px);
  }
  .hero-right {
    position: relative;
    z-index: 2;
  }
  .pet-sprite {
    width: 100px;
    height: 100px;
    image-rendering: pixelated;
    filter: drop-shadow(0 6px 12px rgba(12, 59, 94, 0.25));
    animation: floatAnimation 2.2s ease-in-out infinite alternate;
  }
  @keyframes floatAnimation {
    0% { transform: translateY(0px) rotate(0deg); }
    100% { transform: translateY(-7px) rotate(1deg); }
  }

  /* Stat Bars inside Hero */
  .stat-bars {
    margin-top: 8px;
    display: flex;
    flex-direction: column;
    gap: 3px;
  }
  .stat-item {
    font-size: 0.72rem;
    font-weight: 700;
    color: var(--hero-sub);
    display: flex;
    justify-content: space-between;
    width: 140px;
  }
  .bar-container {
    width: 140px;
    height: 6px;
    background: rgba(255,255,255,0.5);
    border-radius: 6px;
    overflow: hidden;
  }
  .bar-fill {
    height: 100%;
    background: var(--hero-text);
    border-radius: 6px;
    transition: width 0.3s ease;
  }

  /* Carousel Dots */
  .carousel-dots {
    display: flex;
    justify-content: center;
    gap: 6px;
    padding: 8px 0 16px 0;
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

  /* 5. Services Grid (6 Pastel Cards) */
  .services-grid {
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    gap: 12px;
    margin-bottom: 16px;
  }
  .service-card {
    border-radius: 22px;
    height: 105px;
    padding: 14px;
    display: flex;
    flex-direction: column;
    justify-content: center;
    cursor: pointer;
    transition: transform 0.15s ease, box-shadow 0.15s ease;
    user-select: none;
  }
  .service-card:active {
    transform: scale(0.97);
  }
  .card-icon {
    font-size: 1.6rem;
    margin-bottom: 4px;
  }
  .card-title {
    font-size: 0.95rem;
    font-weight: 800;
    letter-spacing: -0.2px;
  }
  .card-desc {
    font-size: 0.72rem;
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

  <!-- 2. Category Badges (Pills) -->
  <div class="category-row">
    <div class="cat-pill" onclick="sendAction('feed')">
      <div class="cat-box">🍖</div>
      <div class="cat-label">Comer</div>
    </div>
    <div class="cat-pill" onclick="sendAction('play')">
      <div class="cat-box">⚽</div>
      <div class="cat-label">Brincar</div>
    </div>
    <div class="cat-pill" onclick="openRelayModal()">
      <div class="cat-box">☁️</div>
      <div class="cat-label">Nuvem</div>
    </div>
    <div class="cat-pill" onclick="toggleCarrier()">
      <div class="cat-box">🚪</div>
      <div class="cat-label">Sala PC</div>
    </div>
    <div class="cat-pill" onclick="openExportModal()">
      <div class="cat-box">✨</div>
      <div class="cat-label">QR Code</div>
    </div>
  </div>

  <!-- 3. Section Title -->
  <div class="section-title">Meu Companheiro</div>

  <!-- 4. Hero Card (Pastel Sky Blue) -->
  <div class="hero-card">
    <div class="hero-left">
      <div id="petName" class="hero-name">Carregando...</div>
      <div id="petMeta" class="hero-meta">Nível 1 • CyberLizard</div>
      
      <div class="stat-bars">
        <div class="stat-item">
          <span>FOME</span>
          <span id="petHunger">0%</span>
        </div>
        <div class="bar-container"><div id="hungerBar" class="bar-fill" style="width: 20%;"></div></div>

        <div class="stat-item">
          <span>ENERGIA</span>
          <span id="petEnergy">100%</span>
        </div>
        <div class="bar-container"><div id="energyBar" class="bar-fill" style="width: 80%;"></div></div>

        <div class="stat-item">
          <span>FELIZ</span>
          <span id="petHappy">100%</span>
        </div>
        <div class="bar-container"><div id="happyBar" class="bar-fill" style="width: 100%;"></div></div>
      </div>

      <div id="carrierBadge" class="hero-badge">CONECTADO AO PC 💻</div>
    </div>

    <div class="hero-right">
      <img id="petSprite" class="pet-sprite" src="/api/render.png" alt="Bitmon Sprite">
    </div>
  </div>

  <!-- Pagination Dots -->
  <div class="carousel-dots">
    <div class="dot active"></div>
    <div class="dot"></div>
    <div class="dot"></div>
  </div>

  <!-- 5. Section Title -->
  <div class="section-title">Serviços &amp; Conexões</div>

  <!-- 6. 6 Pastel Service Cards Grid -->
  <div class="services-grid">
    <!-- Card 1: Feed (Pastel Blue) -->
    <div class="service-card card-blue" onclick="sendAction('feed')">
      <div class="card-icon">🍖</div>
      <div class="card-title">Alimentar</div>
      <div class="card-desc">-20% Fome e +XP</div>
    </div>

    <!-- Card 2: Play (Pastel Aqua) -->
    <div class="service-card card-aqua" onclick="sendAction('play')">
      <div class="card-icon">⚽</div>
      <div class="card-title">Brincar</div>
      <div class="card-desc">+25 XP e Felicidade</div>
    </div>

    <!-- Card 3: Sleep (Pastel Mint) -->
    <div class="service-card card-mint" onclick="sendAction('sleep')">
      <div class="card-icon">💤</div>
      <div class="card-title">Descansar</div>
      <div class="card-desc">Recarregar 100%</div>
    </div>

    <!-- Card 4: Cloud Trade (Pastel Pink) -->
    <div class="service-card card-pink" onclick="openRelayModal()">
      <div class="card-icon">☁️</div>
      <div class="card-title">Troca Nuvem 4G</div>
      <div class="card-desc">Código de 6 dígitos</div>
    </div>

    <!-- Card 5: Checkout / Relocate (Pastel Lime) -->
    <div id="transferBtn" class="service-card card-lime" onclick="toggleCarrier()">
      <div class="card-icon">🚀</div>
      <div id="transferLabel" class="card-title">Embarcar Celular</div>
      <div class="card-desc">Checkout / Checkin</div>
    </div>

    <!-- Card 6: QR Code / Beam (Pastel Lavender) -->
    <div class="service-card card-lavender" onclick="openExportModal()">
      <div class="card-icon">📷</div>
      <div class="card-title">Código QR</div>
      <div class="card-desc">Transferência Óptica</div>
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

function updateUI() {
  const badge = document.getElementById("carrierBadge");
  const tLabel = document.getElementById("transferLabel");

  if (isMobileCarrier) {
    badge.innerText = "NA SALA CELULAR 📱 (OFFLINE)";
    badge.style.background = "#FEF3C7";
    badge.style.color = "#92400E";
    if (tLabel) tLabel.innerText = "Devolver ao PC";
  } else {
    badge.innerText = "NA SALA PC 💻 (PORTAL ATIVO)";
    badge.style.background = "#E0F2FE";
    badge.style.color = "#0369A1";
    if (tLabel) tLabel.innerText = "Embarcar Celular";
  }

  if (!currentPet) return;

  document.getElementById("petName").innerText = currentPet.name;
  document.getElementById("petMeta").innerText = "Nível " + currentPet.level + " • " + (currentPet.species_name || "Bitmon");
  
  document.getElementById("petHunger").innerText = currentPet.hunger + "%";
  document.getElementById("hungerBar").style.width = Math.min(100, currentPet.hunger) + "%";

  document.getElementById("petEnergy").innerText = currentPet.energy + "%";
  document.getElementById("energyBar").style.width = Math.min(100, currentPet.energy) + "%";

  document.getElementById("petHappy").innerText = currentPet.happiness + "%";
  document.getElementById("happyBar").style.width = Math.min(100, currentPet.happiness) + "%";

  if (currentPet.sprite_data_uri) {
    document.getElementById("petSprite").src = currentPet.sprite_data_uri;
  }
}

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
