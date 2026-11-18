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
<meta name="apple-mobile-web-app-status-bar-style" content="black-translucent">
<meta name="apple-mobile-web-app-title" content="Bitmon">
<meta name="mobile-web-app-capable" content="yes">
<meta name="theme-color" content="#1f2937">
<title>Bitmon Portal 🚀</title>
<style>
  :root {
    --bg-color: #0d1117;
    --console-frame: #1f2937;
    --screen-bg: #8ba888;
    --screen-text: #112211;
    --accent: #10b981;
    --accent-gold: #f59e0b;
    --btn-blue: #3b82f6;
    --btn-red: #ef4444;
  }
  * { box-sizing: border-box; margin: 0; padding: 0; font-family: monospace, sans-serif; -webkit-tap-highlight-color: transparent; }
  body {
    background-color: var(--bg-color);
    color: #e5e7eb;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    min-height: 100vh;
    padding: 16px;
  }
  .console {
    background: linear-gradient(145deg, #2b3544, #19202b);
    border: 4px solid #374151;
    border-radius: 28px;
    padding: 24px;
    width: 100%;
    max-width: 380px;
    box-shadow: 0 20px 40px rgba(0,0,0,0.8), inset 0 2px 4px rgba(255,255,255,0.1);
    display: flex;
    flex-direction: column;
    align-items: center;
  }
  .brand {
    font-size: 0.85rem;
    font-weight: bold;
    letter-spacing: 3px;
    color: #9ca3af;
    margin-bottom: 12px;
    text-transform: uppercase;
  }
  .screen {
    background-color: var(--screen-bg);
    color: var(--screen-text);
    border: 4px solid #142314;
    border-radius: 12px;
    width: 100%;
    padding: 16px;
    box-shadow: inset 0 4px 10px rgba(0,0,0,0.4);
    display: flex;
    flex-direction: column;
    align-items: center;
    position: relative;
    overflow: hidden;
  }
  .screen::before {
    content: " ";
    position: absolute;
    top: 0; left: 0; right: 0; bottom: 0;
    background: repeating-linear-gradient(rgba(0,0,0,0.03) 0px, rgba(0,0,0,0.03) 2px, transparent 2px, transparent 4px);
    pointer-events: none;
  }
  .pet-sprite {
    width: 140px;
    height: 140px;
    image-rendering: pixelated;
    margin: 8px 0;
    filter: drop-shadow(0 4px 6px rgba(0,0,0,0.25));
    animation: idleBounce 1.4s ease-in-out infinite alternate;
  }
  @keyframes idleBounce {
    0% { transform: translateY(0); }
    100% { transform: translateY(-8px); }
  }
  .pet-name {
    font-size: 1.4rem;
    font-weight: 900;
    text-transform: uppercase;
    letter-spacing: 1px;
  }
  .pet-meta {
    font-size: 0.85rem;
    font-weight: bold;
    margin-bottom: 6px;
    opacity: 0.9;
  }
  .stat-row {
    width: 100%;
    display: flex;
    justify-content: space-between;
    font-size: 0.8rem;
    font-weight: bold;
    margin-top: 4px;
  }
  .bar-bg {
    width: 100%;
    background: rgba(0,0,0,0.2);
    height: 8px;
    border-radius: 4px;
    overflow: hidden;
    margin-top: 2px;
    margin-bottom: 6px;
  }
  .bar-fill {
    height: 100%;
    background: #112211;
    transition: width 0.3s;
  }
  .badge {
    padding: 4px 8px;
    border-radius: 6px;
    font-size: 0.75rem;
    font-weight: 900;
    background: #142314;
    color: #8ba888;
    margin-top: 6px;
  }
  .controls {
    width: 100%;
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 10px;
    margin-top: 20px;
  }
  .btn {
    background: #374151;
    color: #f3f4f6;
    border: none;
    border-bottom: 4px solid #1f2937;
    border-radius: 12px;
    padding: 12px 6px;
    font-size: 0.85rem;
    font-weight: bold;
    cursor: pointer;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 4px;
    transition: all 0.1s active;
  }
  .btn:active {
    transform: translateY(2px);
    border-bottom-width: 2px;
  }
  .btn-transfer {
    grid-column: span 3;
    padding: 14px;
    font-size: 1rem;
    border-radius: 14px;
  }
  .btn-carrier {
    background: #059669;
    border-color: #047857;
  }
  .btn-return {
    background: #d97706;
    border-color: #b45309;
  }
  .btn-aux {
    background: #4b5563;
    border-color: #374151;
    font-size: 0.75rem;
    padding: 8px 4px;
  }
  .status-bar {
    margin-top: 14px;
    font-size: 0.75rem;
    color: #9ca3af;
    text-align: center;
  }
  .modal-overlay {
    display: none;
    position: fixed;
    top: 0; left: 0; right: 0; bottom: 0;
    background: rgba(0,0,0,0.85);
    z-index: 100;
    justify-content: center;
    align-items: center;
    padding: 16px;
  }
  .modal-box {
    background: #1f2937;
    border: 3px solid #374151;
    border-radius: 20px;
    padding: 20px;
    max-width: 340px;
    width: 100%;
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
    gap: 12px;
  }
  .modal-box textarea {
    width: 100%;
    height: 70px;
    background: #111827;
    color: #10b981;
    border: 1px solid #374151;
    border-radius: 8px;
    padding: 8px;
    font-size: 0.75rem;
    word-break: break-all;
    resize: none;
  }
</style>
</head>
<body>

<div class="console">
  <div class="brand">★ BITMON PROTOCOL PWA ★</div>

  <div class="screen">
    <div id="petName" class="pet-name">Carregando...</div>
    <div id="petMeta" class="pet-meta">---</div>
    <img id="petSprite" class="pet-sprite" src="/api/render.png" alt="Bitmon Sprite">
    
    <div class="stat-row">
      <span>NÍVEL <span id="petLvl">1</span></span>
      <span>XP <span id="petXp">0</span></span>
    </div>
    <div class="bar-bg"><div id="xpBar" class="bar-fill" style="width: 10%;"></div></div>

    <div class="stat-row">
      <span>FOME <span id="petHunger">0%</span></span>
      <span>ENERGIA <span id="petEnergy">100%</span></span>
    </div>
    <div class="stat-row">
      <span>FELICIDADE <span id="petHappy">100%</span></span>
      <span id="petGen">GEN #1</span>
    </div>

    <div id="carrierBadge" class="badge">CONECTADO AO PC 💻</div>
  </div>

  <div class="controls">
    <button class="btn" onclick="sendAction('feed')">🍎<span>Comer</span></button>
    <button class="btn" onclick="sendAction('play')">🎾<span>Brincar</span></button>
    <button class="btn" onclick="sendAction('sleep')">💤<span>Soneca</span></button>

    <button id="transferBtn" class="btn btn-transfer btn-carrier" onclick="toggleCarrier()">
      🚀 Embarcar no Celular
    </button>

    <button class="btn btn-aux" style="grid-column: span 1;" onclick="openScanModal()">📷<span>Importar</span></button>
    <button class="btn btn-aux" style="grid-column: span 2;" onclick="openExportModal()">📡<span>Código Offline</span></button>
  </div>

  <div id="statusMsg" class="status-bar">Portal Wi-Fi Pronto</div>

  <div style="margin-top: 16px; text-align: center;">
    <a href="/download/bitmon.apk" download="bitmon.apk" style="display: inline-block; padding: 10px 18px; background: #00E5FF; color: #12161A; font-weight: bold; border-radius: 8px; text-decoration: none; font-size: 0.85rem; box-shadow: 0 4px 10px rgba(0, 229, 255, 0.3);">
      📱 Baixar App Nativo Android (.apk)
    </a>
  </div>
</div>

<!-- Modal Exportar Código Offline -->
<div id="exportModal" class="modal-overlay">
  <div class="modal-box">
    <h3 style="color:#10b981;">📡 Código do Bitmon</h3>
    <p style="font-size:0.75rem; color:#9ca3af;">Copie para restaurar no PC via:<br><code style="color:#f59e0b;">./bitmon receive draco.bitmon</code></p>
    <textarea id="exportB64" readonly></textarea>
    <button class="btn btn-carrier" style="width:100%;" onclick="copyB64()">📋 Copiar Código</button>
    <button class="btn" style="width:100%;" onclick="closeModal('exportModal')">Fechar</button>
  </div>
</div>

<!-- Modal Importar Código Offline -->
<div id="scanModal" class="modal-overlay">
  <div class="modal-box" style="max-width:320px;">
    <h3 style="color:#3b82f6;">📷 Escanear Bitmon</h3>
    <p style="font-size:0.75rem; color:#9ca3af;">Aponte para o QR Code na tela do computador:</p>

    <div style="position:relative; width:250px; height:250px; border-radius:14px; overflow:hidden; border:2px solid #3b82f6; background:#000; margin:6px 0;">
      <video id="scannerVideo" playsinline autoplay muted style="width:100%; height:100%; object-fit:cover;"></video>
      <div style="position:absolute; top:25px; left:25px; right:25px; bottom:25px; border:2px dashed #10b981; border-radius:10px; pointer-events:none;"></div>
      <div id="scanStatus" style="position:absolute; bottom:6px; left:0; right:0; font-size:0.75rem; color:#10b981; text-align:center; background:rgba(0,0,0,0.7); padding:3px;">Iniciando câmera...</div>
    </div>

    <button id="togglePasteBtn" class="btn" style="font-size:0.75rem; padding:6px; width:100%;" onclick="togglePasteSection()">⌨️ Ou colar código / Base64</button>
    <div id="pasteSection" style="display:none; width:100%; margin-top:6px;">
      <textarea id="importB64" placeholder="Cole aqui o código ou bitmon://..." style="height:60px;"></textarea>
      <button class="btn btn-carrier" style="width:100%; margin-top:4px;" onclick="importFromText()">📥 Carregar</button>
    </div>

    <button class="btn" style="width:100%; margin-top:6px;" onclick="closeModal('scanModal')">Fechar</button>
  </div>
</div>

<script>
let currentPet = null;
let isMobileCarrier = !!localStorage.getItem("bitmon_carrier");

// CRC32 IEEE 802.3 nativo em JS para manipulação 100% autônoma dos 64 bytes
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

// Sincroniza os atributos JS de volta para a estrutura binária de 64 bytes
function syncBinaryPayload(pet) {
  if (!pet || !pet.b64) return;
  try {
    const binStr = atob(pet.b64);
    const buf = new Uint8Array(64);
    for (let i = 0; i < 64; i++) buf[i] = binStr.charCodeAt(i);

    // Bytes 20..23: XP
    buf[20] = (pet.xp >>> 24) & 0xFF;
    buf[21] = (pet.xp >>> 16) & 0xFF;
    buf[22] = (pet.xp >>> 8) & 0xFF;
    buf[23] = pet.xp & 0xFF;

    // Bytes 24..28: Level, Hunger, Energy, Happiness, Health
    buf[24] = pet.level & 0xFF;
    buf[25] = pet.hunger & 0xFF;
    buf[26] = pet.energy & 0xFF;
    buf[27] = pet.happiness & 0xFF;
    buf[28] = 0; // HealthNormal

    // Bytes 30..33: Generation
    buf[30] = (pet.generation >>> 24) & 0xFF;
    buf[31] = (pet.generation >>> 16) & 0xFF;
    buf[32] = (pet.generation >>> 8) & 0xFF;
    buf[33] = pet.generation & 0xFF;

    // Bytes 46..49: LastCareTimestamp
    const nowSec = Math.floor(Date.now() / 1000);
    buf[46] = (nowSec >>> 24) & 0xFF;
    buf[47] = (nowSec >>> 16) & 0xFF;
    buf[48] = (nowSec >>> 8) & 0xFF;
    buf[49] = nowSec & 0xFF;

    // CRC32 sobre os primeiros 60 bytes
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
  const tBtn = document.getElementById("transferBtn");

  if (isMobileCarrier) {
    const saved = JSON.parse(localStorage.getItem("bitmon_carrier") || "{}");
    if (saved.name) currentPet = saved;
    badge.innerText = "📱 HABITANDO O CELULAR (Em Viagem)";
    badge.style.background = "#059669";
    badge.style.color = "#ecfdf5";
    tBtn.className = "btn btn-transfer btn-return";
    tBtn.innerText = "🏠 Devolver ao PC";
  } else if (currentPet && (currentPet.health === 3 || currentPet.health_status === "Em Viagem")) {
    badge.innerText = "📦 AUSENTE EM OUTRA SALA (No Celular)";
    badge.style.background = "#78350f";
    badge.style.color = "#fef3c7";
    tBtn.className = "btn btn-transfer btn-carrier";
    tBtn.innerText = "⚠️ Em Viagem no Celular";
    document.getElementById("statusMsg").innerText = "O monstro está ausente em outra sala. Devolva-o para poder interagir no PC.";
  } else {
    badge.innerText = "💻 CONECTADO AO PC";
    badge.style.background = "#142314";
    badge.style.color = "#8ba888";
    tBtn.className = "btn btn-transfer btn-carrier";
    tBtn.innerText = "🚀 Embarcar no Celular";
  }

  if (!currentPet) return;

  // Garante que o sprite seja exibido offline usando o data URI armazenado
  if (currentPet.sprite_data_uri) {
    document.getElementById("petSprite").src = currentPet.sprite_data_uri;
  }

  document.getElementById("petName").innerText = currentPet.name;
  document.getElementById("petMeta").innerText = (currentPet.shape_name || "Pet") + " • " + (currentPet.element_name || "Neutro");
  document.getElementById("petLvl").innerText = currentPet.level;
  document.getElementById("petXp").innerText = currentPet.xp;
  document.getElementById("petHunger").innerText = currentPet.hunger + "%";
  document.getElementById("petEnergy").innerText = currentPet.energy + "%";
  document.getElementById("petHappy").innerText = currentPet.happiness + "%";
  document.getElementById("petGen").innerText = "GEN #" + currentPet.generation;

  const xpProgress = Math.min(100, Math.floor((currentPet.xp % 100)));
  document.getElementById("xpBar").style.width = xpProgress + "%";
}

async function sendAction(act) {
  if (isMobileCarrier) {
    // Treino e progressão 100% offline no celular!
    if (act === "feed") {
      currentPet.hunger = Math.max(0, currentPet.hunger - 20);
      currentPet.xp += 25;
    } else if (act === "play") {
      currentPet.happiness = Math.min(100, currentPet.happiness + 15);
      currentPet.energy = Math.max(0, currentPet.energy - 10);
      currentPet.xp += 35;
    } else if (act === "sleep") {
      currentPet.energy = 100;
      currentPet.xp += 10;
    }
    currentPet.generation++;

    // Verifica subida de nível
    if (currentPet.xp >= currentPet.level * 100) {
      currentPet.level++;
      alert("✨ SUBIU DE NÍVEL! " + currentPet.name + " agora é Nível " + currentPet.level + "! 🎉");
    }

    // Atualiza bytes binários e recalcula CRC32
    syncBinaryPayload(currentPet);

    localStorage.setItem("bitmon_carrier", JSON.stringify(currentPet));
    updateUI();
    document.getElementById("statusMsg").innerText = "Cuidado registrado offline com sucesso!";
    return;
  }

  try {
    const res = await fetch("/api/action", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ action: act })
    });
    if (!res.ok) {
      const txt = await res.text();
      alert("Aviso: " + txt);
      return;
    }
    currentPet = await res.json();
    updateUI();
    document.getElementById("statusMsg").innerText = "Ação executada com sucesso!";
  } catch (err) {
    alert("Falha de rede: " + err.message);
  }
}

async function toggleCarrier() {
  if (isMobileCarrier) {
    // Retornar ao PC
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
      alert("🎉 Bem-vindo de volta ao PC! O monstro retornou com todo o XP acumulado!");
    } catch (err) {
      alert("Sem conexão direta com o PC. Use o botão '📡 Código Offline' para devolver via terminal: ./bitmon receive!");
    }
  } else {
    // Embarcar no celular
    try {
      const res = await fetch("/api/checkout", { method: "POST" });
      if (!res.ok) throw new Error(await res.text());
      const traveler = await res.json();
      localStorage.setItem("bitmon_carrier", JSON.stringify(traveler));
      isMobileCarrier = true;
      currentPet = traveler;
      updateUI();
      document.getElementById("statusMsg").innerText = "🚀 Embarcado com sucesso no celular!";
      alert("🚀 Embarque concluído! Seu Bitmon agora reside no celular. Você pode fechar o PC e cuidar dele na rua offline!");
    } catch (err) {
      alert("Erro ao embarcar: " + err.message);
    }
  }
}

function openExportModal() {
  if (!currentPet || !currentPet.b64) {
    alert("Nenhum Bitmon carregado no momento.");
    return;
  }
  document.getElementById("exportB64").value = currentPet.b64;
  document.getElementById("exportModal").style.display = "flex";
}

function copyB64() {
  const txt = document.getElementById("exportB64");
  txt.select();
  navigator.clipboard.writeText(txt.value).then(() => {
    alert("Código copiado! No terminal do PC execute: ./bitmon receive draco.bitmon e cole o código.");
  });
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
      status.innerText = "Mira ativa. Aponte para a tela!";
      cameraTimer = setInterval(async () => {
        try {
          const codes = await detector.detect(video);
          if (codes && codes.length > 0) {
            const raw = codes[0].rawValue;
            if (raw) {
              if (navigator.vibrate) navigator.vibrate(100);
              closeModal("scanModal");
              processImportPayload(raw);
            }
          }
        } catch (e) {}
      }, 200);
    } else {
      status.innerText = "Câmera ativa (Use Cole abaixo se não detectar)";
      document.getElementById("pasteSection").style.display = "block";
    }
  } catch (err) {
    status.innerText = "Câmera indisponível: " + err.message;
    document.getElementById("pasteSection").style.display = "block";
  }
}

function stopCamera() {
  if (cameraTimer) {
    clearInterval(cameraTimer);
    cameraTimer = null;
  }
  if (cameraStream) {
    cameraStream.getTracks().forEach(t => t.stop());
    cameraStream = null;
  }
}

function togglePasteSection() {
  const sec = document.getElementById("pasteSection");
  sec.style.display = (sec.style.display === "none") ? "block" : "none";
}

function closeModal(id) {
  if (id === "scanModal") {
    stopCamera();
  }
  document.getElementById(id).style.display = "none";
}

function importFromText() {
  const val = document.getElementById("importB64").value.trim();
  if (!val) return;
  processImportPayload(val);
}

function processImportPayload(val) {
  let cleaned = val.trim();
  // Trata prefixos de URL ou protocolo bitmon://
  if (cleaned.includes("#b=")) {
    cleaned = cleaned.split("#b=")[1];
  } else if (cleaned.includes("?b=")) {
    cleaned = cleaned.split("?b=")[1];
  }
  cleaned = cleaned.replace(/^bitmon:\/\//, "");

  try {
    const raw = atob(cleaned);
    if (raw.length !== 64) {
      alert("Tamanho incorreto: o pacote Bitmon deve ter exatamente 64 bytes (lidos " + raw.length + ").");
      return;
    }
    if (raw.charCodeAt(0) !== 0x42 || raw.charCodeAt(1) !== 0x4D) {
      alert("Magic Bytes inválidos: não é um arquivo Bitmon legítimo.");
      return;
    }

    let name = "";
    for (let i = 4; i < 20; i++) {
      if (raw.charCodeAt(i) === 0) break;
      name += raw.charAt(i);
    }

    const xp = (raw.charCodeAt(20)<<24) | (raw.charCodeAt(21)<<16) | (raw.charCodeAt(22)<<8) | raw.charCodeAt(23);
    const lvl = raw.charCodeAt(24);
    const hunger = raw.charCodeAt(25);
    const energy = raw.charCodeAt(26);
    const happy = raw.charCodeAt(27);
    const gen = (raw.charCodeAt(30)<<24) | (raw.charCodeAt(31)<<16) | (raw.charCodeAt(32)<<8) | raw.charCodeAt(33);

    currentPet = {
      name: name || "Bitmon",
      level: lvl,
      xp: xp >>> 0,
      hunger: hunger,
      energy: energy,
      happiness: happy,
      generation: gen >>> 0,
      b64: cleaned,
      shape_name: "Criatura",
      element_name: "Importado"
    };

    localStorage.setItem("bitmon_carrier", JSON.stringify(currentPet));
    isMobileCarrier = true;
    closeModal("scanModal");
    updateUI();
    alert("🎉 " + currentPet.name + " importado com sucesso via leitura óptica!");
  } catch (err) {
    alert("Falha ao processar código: " + err.message);
  }
}

async function loadBitmon() {
  // Verifica se a URL contém payload anexado (#b= ou ?b=)
  const hash = window.location.hash;
  const search = window.location.search;
  if (hash.includes("b=") || search.includes("b=")) {
    processImportPayload(hash || search);
    return;
  }

  try {
    const res = await fetch("/api/bitmon");
    if (!res.ok) throw new Error("Offline");
    const data = await res.json();
    currentPet = data;
    updateUI();
  } catch (err) {
    if (isMobileCarrier) {
      updateUI();
      document.getElementById("statusMsg").innerText = "Modo Portátil 100% Offline 📱";
    } else {
      document.getElementById("statusMsg").innerText = "Sem conexão com o PC (Use Importar Offline)";
    }
  }
}
</script>
</body>
</html>
`
