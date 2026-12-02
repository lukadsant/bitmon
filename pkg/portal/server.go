package portal

import (
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"bitmon/pkg/bitmon"
	"bitmon/pkg/farm"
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
	s.mux.HandleFunc("/api/farm", s.handleFarm)
	s.mux.HandleFunc("/api/render.png", s.handleRender)
	s.mux.HandleFunc("/api/action", s.handleAction)
	s.mux.HandleFunc("/api/checkout", s.handleCheckout)
	s.mux.HandleFunc("/api/checkin", s.handleCheckin)
	s.mux.HandleFunc("/api/raw", s.handleRaw)
	s.mux.HandleFunc("/api/qrcode", s.handleQRCode)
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
		payload, err := io.ReadAll(io.LimitReader(r.Body, 1024))
		if err != nil || len(payload) == 0 {
			http.Error(w, "empty or unreadable body", http.StatusBadRequest)
			return
		}

		importedPet, err := bitmon.Decode(payload)
		if err != nil {
			// Tenta decodificar como Base64
			trimmed := strings.TrimSpace(string(payload))
			if dec, decErr := base64.StdEncoding.DecodeString(trimmed); decErr == nil {
				importedPet, err = bitmon.Decode(dec)
			}
		}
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

func (s *Server) handleQRCode(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	filePath := s.filePath
	s.mu.Unlock()

	var b64 string
	if q := r.URL.Query().Get("data"); q != "" {
		b64 = q
	} else {
		pet, err := transport.LoadFromFile(filePath)
		if err == nil {
			data, err := pet.Encode()
			if err == nil {
				b64 = base64.StdEncoding.EncodeToString(data)
			}
		}
	}

	if b64 == "" {
		http.Error(w, "Nenhum dado para gerar QR Code", http.StatusBadRequest)
		return
	}

	svg, err := RenderSVG(b64)
	if err != nil {
		http.Error(w, fmt.Sprintf("Erro ao gerar QR Code: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(svg))
}

func (s *Server) handleDownloadAPK(w http.ResponseWriter, r *http.Request) {
	var candidates []string
	if envPath := os.Getenv("BITMON_APK_PATH"); envPath != "" {
		candidates = append(candidates, envPath)
	}
	candidates = append(candidates,
		"clients/android/app/build/outputs/apk/debug/app-debug.apk",
		"bitmon.apk",
	)
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		candidates = append(candidates, filepath.Join(home, "Downloads", "bitmon.apk"))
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

func (s *Server) handleFarm(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	dir := filepath.Dir(s.filePath)
	members, err := farm.LoadFarm(dir)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var list []BitmonResponse
	for _, m := range members {
		resp, err := s.buildResponse(m.Pet)
		if err == nil {
			list = append(list, *resp)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(list)
}

//go:embed portal.html
var portalHTML string
