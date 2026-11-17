package portal

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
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
		http.Error(w, "Bitmon is currently in transit on phone", http.StatusConflict)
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
  .status-bar {
    margin-top: 14px;
    font-size: 0.75rem;
    color: #9ca3af;
    text-align: center;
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
  </div>

  <div id="statusMsg" class="status-bar">Portal Wi-Fi Pronto</div>
</div>

<script>
let currentPet = null;
let isMobileCarrier = !!localStorage.getItem("bitmon_carrier");

async function loadBitmon() {
  try {
    const res = await fetch("/api/bitmon");
    if (!res.ok) throw new Error("Erro ao consultar servidor");
    const data = await res.json();
    currentPet = data;
    updateUI();
  } catch (err) {
    if (isMobileCarrier) {
      updateUI();
      document.getElementById("statusMsg").innerText = "Modo Offline (Habitando Celular)";
    } else {
      document.getElementById("statusMsg").innerText = "Conexão perdida com o PC";
    }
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
  } else {
    badge.innerText = "💻 CONECTADO AO PC";
    badge.style.background = "#142314";
    badge.style.color = "#8ba888";
    tBtn.className = "btn btn-transfer btn-carrier";
    tBtn.innerText = "🚀 Embarcar no Celular";
  }

  if (!currentPet) return;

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
    // Treino offline no celular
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
    localStorage.setItem("bitmon_carrier", JSON.stringify(currentPet));
    updateUI();
    document.getElementById("statusMsg").innerText = "Cuidado registrado no celular!";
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
      alert("Erro ao devolver ao PC: " + err.message);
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
      alert("🚀 Embarque concluído! Seu Bitmon agora está morando neste celular. Você pode fechar o PC ou ir pra rua cuidar dele!");
    } catch (err) {
      alert("Erro ao embarcar: " + err.message);
    }
  }
}

loadBitmon();
</script>
</body>
</html>
`
