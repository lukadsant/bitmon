package relay

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
	"time"
)

// DefaultTTL é o tempo padrão de expiração de um Bitmon depositado (10 minutos)
const DefaultTTL = 10 * time.Minute

// MaxTTL é o tempo máximo permitido de expiração (1 hora)
const MaxTTL = 60 * time.Minute

// MinTTL é o tempo mínimo permitido de expiração (1 minuto)
const MinTTL = 1 * time.Minute

// TradeDrop representa um Bitmon guardado temporariamente no cofre do Relay
type TradeDrop struct {
	Code      string    `json:"code"`
	CancelKey string    `json:"cancel_key"`
	Payload   [64]byte  `json:"-"`
	PetName   string    `json:"pet_name"`
	SpeciesID uint8     `json:"species_id"`
	Level     uint8     `json:"level"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// DepositRequest é o corpo da requisição para depositar um Bitmon no Relay
type DepositRequest struct {
	B64    string `json:"b64"`
	TTLMin int    `json:"ttl_min,omitempty"`
}

// DepositResponse é retornado ao remetente após o depósito com sucesso
type DepositResponse struct {
	Code         string    `json:"code"`
	CancelKey    string    `json:"cancel_key"`
	ExpiresAt    time.Time `json:"expires_at"`
	ExpiresInSec int       `json:"expires_in_sec"`
	PetName      string    `json:"pet_name"`
	Level        uint8     `json:"level"`
}

// ClaimRequest é enviado pelo destinatário para resgatar o Bitmon usando o código
type ClaimRequest struct {
	Code string `json:"code"`
}

// ClaimResponse entrega o Bitmon e metadados ao destinatário
type ClaimResponse struct {
	B64       string `json:"b64"`
	PetName   string `json:"pet_name"`
	Level     uint8  `json:"level"`
	SpeciesID uint8  `json:"species_id"`
}

// CancelRequest permite ao depositante cancelar o depósito e pegar o pet de volta
type CancelRequest struct {
	Code      string `json:"code"`
	CancelKey string `json:"cancel_key"`
}

// StatusResponse exibe estatísticas gerais do servidor Relay
type StatusResponse struct {
	Status       string `json:"status"`
	ActiveDrops  int    `json:"active_drops"`
	TotalClaimed int64  `json:"total_claimed"`
	UptimeSec    int64  `json:"uptime_sec"`
}

// NormalizeCode remove espaços e hifens do código (ex: "834-291" -> "834291")
func NormalizeCode(code string) string {
	s := strings.TrimSpace(code)
	s = strings.ReplaceAll(s, "-", "")
	s = strings.ReplaceAll(s, " ", "")
	return strings.ToUpper(s)
}

// FormatCode adiciona hífen para facilitar leitura humana (ex: "834291" -> "834-291")
func FormatCode(code string) string {
	norm := NormalizeCode(code)
	if len(norm) == 6 {
		return norm[:3] + "-" + norm[3:]
	}
	return norm
}

// GenerateCode sorteia um código numérico aleatório de 6 dígitos (100000 a 999999)
func GenerateCode() (string, error) {
	// Intervalo de 100000 a 999999 (900000 valores)
	n, err := rand.Int(rand.Reader, big.NewInt(900000))
	if err != nil {
		return "", fmt.Errorf("relay: failed to generate random code: %w", err)
	}
	codeVal := n.Int64() + 100000
	return fmt.Sprintf("%06d", codeVal), nil
}

// GenerateCancelKey gera um token de segurança de 16 bytes em hexadecimal
func GenerateCancelKey() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("relay: failed to generate cancel key: %w", err)
	}
	return hex.EncodeToString(bytes), nil
}
