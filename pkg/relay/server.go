package relay

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"bitmon/pkg/bitmon"
)

var (
	ErrDropNotFound     = errors.New("relay: code not found or expired")
	ErrInvalidCancelKey = errors.New("relay: invalid cancel key")
	ErrCodeCollision    = errors.New("relay: could not allocate unique trade code")
)

// Server implementa o servidor de relay público do Bitmon
type Server struct {
	mu           sync.RWMutex
	drops        map[string]*TradeDrop
	totalClaimed int64
	startTime    time.Time
	stopChan     chan struct{}
	onceStop     sync.Once
}

// NewServer inicializa uma nova instância do servidor Relay
func NewServer() *Server {
	s := &Server{
		drops:     make(map[string]*TradeDrop),
		startTime: time.Now(),
		stopChan:  make(chan struct{}),
	}

	// Inicia rotina de limpeza de drops expirados
	go s.cleanupWorker()

	return s
}

// Handler retorna o roteador HTTP com todas as rotas configuradas
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/relay/deposit", s.handleDeposit)
	mux.HandleFunc("/api/relay/claim", s.handleClaim)
	mux.HandleFunc("/api/relay/cancel", s.handleCancel)
	mux.HandleFunc("/api/relay/status", s.handleStatus)
	mux.HandleFunc("/api/relay/health", s.handleHealth)
	mux.HandleFunc("/health", s.handleHealth)

	// Middleware simples de CORS para permitir acesso por clientes web/mobile
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Accept")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

// Close encerra a rotina de limpeza em segundo plano
func (s *Server) Close() {
	s.onceStop.Do(func() {
		close(s.stopChan)
	})
}

// cleanupWorker varre periodicamente e descarta registros que ultrapassaram o TTL
func (s *Server) cleanupWorker() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopChan:
			return
		case now := <-ticker.C:
			s.mu.Lock()
			for code, drop := range s.drops {
				if now.After(drop.ExpiresAt) {
					delete(s.drops, code)
				}
			}
			s.mu.Unlock()
		}
	}
}

// DepositRaw armazena os 64 bytes de forma atômica no servidor
func (s *Server) DepositRaw(payload []byte, ttl time.Duration) (*DepositResponse, error) {
	if len(payload) != bitmon.BinaryPacketSize {
		return nil, fmt.Errorf("relay: payload must be exactly %d bytes, got %d", bitmon.BinaryPacketSize, len(payload))
	}

	// Valida integridade e decodifica metadados
	pet, err := bitmon.Decode(payload)
	if err != nil {
		return nil, fmt.Errorf("relay: invalid bitmon payload: %w", err)
	}

	if ttl < MinTTL {
		ttl = DefaultTTL
	}
	if ttl > MaxTTL {
		ttl = MaxTTL
	}

	cancelKey, err := GenerateCancelKey()
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Loop para garantir código único
	var code string
	for attempts := 0; attempts < 100; attempts++ {
		candidate, err := GenerateCode()
		if err != nil {
			return nil, err
		}
		if _, exists := s.drops[candidate]; !exists {
			code = candidate
			break
		}
	}

	if code == "" {
		return nil, ErrCodeCollision
	}

	var payloadArray [64]byte
	copy(payloadArray[:], payload)

	now := time.Now()
	drop := &TradeDrop{
		Code:      code,
		CancelKey: cancelKey,
		Payload:   payloadArray,
		PetName:   pet.Name,
		SpeciesID: uint8(pet.SpeciesID),
		Level:     pet.Level,
		CreatedAt: now,
		ExpiresAt: now.Add(ttl),
	}

	s.drops[code] = drop

	return &DepositResponse{
		Code:         FormatCode(code),
		CancelKey:    cancelKey,
		ExpiresAt:    drop.ExpiresAt,
		ExpiresInSec: int(ttl.Seconds()),
		PetName:      pet.Name,
		Level:        pet.Level,
	}, nil
}

// ClaimRaw recupera e remove atomicamente o drop correspondente ao código
func (s *Server) ClaimRaw(code string) ([]byte, *TradeDrop, error) {
	norm := NormalizeCode(code)

	s.mu.Lock()
	defer s.mu.Unlock()

	drop, exists := s.drops[norm]
	if !exists {
		return nil, nil, ErrDropNotFound
	}

	if time.Now().After(drop.ExpiresAt) {
		delete(s.drops, norm)
		return nil, nil, ErrDropNotFound
	}

	// Remoção atômica para evitar duplicações/clones
	delete(s.drops, norm)
	atomic.AddInt64(&s.totalClaimed, 1)

	result := make([]byte, 64)
	copy(result, drop.Payload[:])

	return result, drop, nil
}

// CancelRaw permite cancelar o depósito com a cancelKey e recuperar os 64 bytes
func (s *Server) CancelRaw(code, cancelKey string) ([]byte, *TradeDrop, error) {
	norm := NormalizeCode(code)

	s.mu.Lock()
	defer s.mu.Unlock()

	drop, exists := s.drops[norm]
	if !exists {
		return nil, nil, ErrDropNotFound
	}

	if drop.CancelKey != strings.TrimSpace(cancelKey) {
		return nil, nil, ErrInvalidCancelKey
	}

	delete(s.drops, norm)

	result := make([]byte, 64)
	copy(result, drop.Payload[:])

	return result, drop, nil
}

// handleDeposit trata POST /api/relay/deposit
func (s *Server) handleDeposit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var rawBytes []byte
	var ttl time.Duration = DefaultTTL

	if queryTTL := r.URL.Query().Get("ttl"); queryTTL != "" {
		if v, err := time.ParseDuration(queryTTL + "m"); err == nil && v > 0 {
			ttl = v
		}
	}

	contentType := r.Header.Get("Content-Type")
	if strings.Contains(contentType, "application/octet-stream") {
		// Leitura de bytes brutos
		data, err := io.ReadAll(io.LimitReader(r.Body, 128))
		if err != nil {
			http.Error(w, "Failed to read body", http.StatusBadRequest)
			return
		}
		rawBytes = data
	} else {
		// Leitura de JSON com base64
		var req DepositRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON body: "+err.Error(), http.StatusBadRequest)
			return
		}
		decoded, err := base64.StdEncoding.DecodeString(req.B64)
		if err != nil {
			http.Error(w, "Invalid base64 payload: "+err.Error(), http.StatusBadRequest)
			return
		}
		rawBytes = decoded
		if req.TTLMin > 0 {
			ttl = time.Duration(req.TTLMin) * time.Minute
		}
	}

	resp, err := s.DepositRaw(rawBytes, ttl)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(resp)
}

// handleClaim trata POST /api/relay/claim
func (s *Server) handleClaim(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var code string
	if r.Header.Get("Content-Type") == "application/json" {
		var req ClaimRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
			return
		}
		code = req.Code
	} else {
		code = r.URL.Query().Get("code")
		if code == "" {
			body, _ := io.ReadAll(io.LimitReader(r.Body, 64))
			code = string(body)
		}
	}

	if code == "" {
		http.Error(w, "Missing trade code", http.StatusBadRequest)
		return
	}

	payload, drop, err := s.ClaimRaw(code)
	if err != nil {
		if errors.Is(err, ErrDropNotFound) {
			http.Error(w, "Trade code not found, already claimed, or expired", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Se o cliente pedir binário bruto, retorna application/octet-stream
	if strings.Contains(r.Header.Get("Accept"), "application/octet-stream") || r.URL.Query().Get("format") == "raw" {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.bitmon"`, strings.ToLower(drop.PetName)))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(payload)
		return
	}

	// Resposta JSON padrão com Base64
	resp := ClaimResponse{
		B64:       base64.StdEncoding.EncodeToString(payload),
		PetName:   drop.PetName,
		Level:     drop.Level,
		SpeciesID: drop.SpeciesID,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}

// handleCancel trata POST /api/relay/cancel
func (s *Server) handleCancel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CancelRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	if req.Code == "" || req.CancelKey == "" {
		http.Error(w, "Missing code or cancel_key", http.StatusBadRequest)
		return
	}

	payload, drop, err := s.CancelRaw(req.Code, req.CancelKey)
	if err != nil {
		if errors.Is(err, ErrDropNotFound) {
			http.Error(w, "Trade code not found or already claimed", http.StatusNotFound)
			return
		}
		if errors.Is(err, ErrInvalidCancelKey) {
			http.Error(w, "Unauthorized: invalid cancel key", http.StatusUnauthorized)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	resp := ClaimResponse{
		B64:       base64.StdEncoding.EncodeToString(payload),
		PetName:   drop.PetName,
		Level:     drop.Level,
		SpeciesID: drop.SpeciesID,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}

// handleStatus trata GET /api/relay/status
func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	activeCount := len(s.drops)
	s.mu.RUnlock()

	claimed := atomic.LoadInt64(&s.totalClaimed)
	uptime := int64(time.Since(s.startTime).Seconds())

	resp := StatusResponse{
		Status:       "online",
		ActiveDrops:  activeCount,
		TotalClaimed: claimed,
		UptimeSec:    uptime,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// handleHealth trata GET /health e /api/relay/health
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}
