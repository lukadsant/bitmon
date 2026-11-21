package relay

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"bitmon/pkg/bitmon"
)

// DefaultRelayURL é a URL padrão pública de relay do Bitmon (pode ser sobrescrita)
const DefaultRelayURL = "http://127.0.0.1:8082"

// Client fornece uma interface amigável para interagir com servidores Bitmon Relay
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient cria um cliente de relay apontando para o servidor fornecido
func NewClient(baseURL string) *Client {
	url := strings.TrimRight(baseURL, "/")
	if url == "" {
		url = DefaultRelayURL
	}
	return &Client{
		baseURL: url,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Deposit envia os 64 bytes do monstrinho para a nuvem e recebe o código de resgate
func (c *Client) Deposit(payload []byte, ttlMin int) (*DepositResponse, error) {
	if len(payload) != bitmon.BinaryPacketSize {
		return nil, fmt.Errorf("relay client: invalid payload size %d (must be 64)", len(payload))
	}

	reqBody := DepositRequest{
		B64:    base64.StdEncoding.EncodeToString(payload),
		TTLMin: ttlMin,
	}

	jsonBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Post(c.baseURL+"/api/relay/deposit", "application/json", bytes.NewReader(jsonBytes))
	if err != nil {
		return nil, fmt.Errorf("relay client: failed to connect to relay server at %s: %w", c.baseURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		errBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("relay client: deposit failed (status %d): %s", resp.StatusCode, string(errBody))
	}

	var depositResp DepositResponse
	if err := json.NewDecoder(resp.Body).Decode(&depositResp); err != nil {
		return nil, fmt.Errorf("relay client: invalid response from server: %w", err)
	}

	return &depositResp, nil
}

// Claim resgata o Bitmon da nuvem pelo código e o valida localmente
func (c *Client) Claim(code string) ([]byte, *bitmon.Bitmon, error) {
	norm := NormalizeCode(code)
	reqBody := ClaimRequest{Code: norm}

	jsonBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, nil, err
	}

	resp, err := c.httpClient.Post(c.baseURL+"/api/relay/claim", "application/json", bytes.NewReader(jsonBytes))
	if err != nil {
		return nil, nil, fmt.Errorf("relay client: failed to connect to relay at %s: %w", c.baseURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		errBody, _ := io.ReadAll(resp.Body)
		return nil, nil, fmt.Errorf("relay client: claim failed (status %d): %s", resp.StatusCode, string(errBody))
	}

	var claimResp ClaimResponse
	if err := json.NewDecoder(resp.Body).Decode(&claimResp); err != nil {
		return nil, nil, fmt.Errorf("relay client: invalid response: %w", err)
	}

	payload, err := base64.StdEncoding.DecodeString(claimResp.B64)
	if err != nil {
		return nil, nil, fmt.Errorf("relay client: invalid base64 in response: %w", err)
	}

	pet, err := bitmon.Decode(payload)
	if err != nil {
		return nil, nil, fmt.Errorf("relay client: claimed bitmon failed checksum validation: %w", err)
	}

	return payload, pet, nil
}

// Cancel cancela o depósito usando o cancelKey e recupera os 64 bytes originais
func (c *Client) Cancel(code, cancelKey string) ([]byte, *bitmon.Bitmon, error) {
	norm := NormalizeCode(code)
	reqBody := CancelRequest{
		Code:      norm,
		CancelKey: strings.TrimSpace(cancelKey),
	}

	jsonBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, nil, err
	}

	resp, err := c.httpClient.Post(c.baseURL+"/api/relay/cancel", "application/json", bytes.NewReader(jsonBytes))
	if err != nil {
		return nil, nil, fmt.Errorf("relay client: failed to connect to relay: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		errBody, _ := io.ReadAll(resp.Body)
		return nil, nil, fmt.Errorf("relay client: cancel failed (status %d): %s", resp.StatusCode, string(errBody))
	}

	var claimResp ClaimResponse
	if err := json.NewDecoder(resp.Body).Decode(&claimResp); err != nil {
		return nil, nil, fmt.Errorf("relay client: invalid response: %w", err)
	}

	payload, err := base64.StdEncoding.DecodeString(claimResp.B64)
	if err != nil {
		return nil, nil, fmt.Errorf("relay client: invalid base64: %w", err)
	}

	pet, err := bitmon.Decode(payload)
	if err != nil {
		return nil, nil, fmt.Errorf("relay client: canceled bitmon failed validation: %w", err)
	}

	return payload, pet, nil
}

// Health verifica se o servidor relay está respondendo
func (c *Client) Health() error {
	resp, err := c.httpClient.Get(c.baseURL + "/health")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unhealthy relay server (status %d)", resp.StatusCode)
	}
	return nil
}

// Status obtém estatísticas de conexões ativas do relay
func (c *Client) Status() (*StatusResponse, error) {
	resp, err := c.httpClient.Get(c.baseURL + "/api/relay/status")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var st StatusResponse
	if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
		return nil, err
	}
	return &st, nil
}
