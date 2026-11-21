package relay

import (
	"fmt"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"bitmon/pkg/bitmon"
)

// helperPet cria um Bitmon válido para testes
func helperPet(name string, level uint8) (*bitmon.Bitmon, []byte) {
	pet := bitmon.New(name, bitmon.SpeciesCyberLizard)
	pet.Level = level
	encoded, err := pet.Encode()
	if err != nil {
		panic(err)
	}
	return pet, encoded
}

func TestRelayDepositAndClaim(t *testing.T) {
	server := NewServer()
	defer server.Close()

	ts := httptest.NewServer(server.Handler())
	defer ts.Close()

	client := NewClient(ts.URL)

	// 1. Cria Bitmon
	pet, payload := helperPet("Sparky", 15)

	// 2. Deposita
	depResp, err := client.Deposit(payload, 5)
	if err != nil {
		t.Fatalf("Failed to deposit pet: %v", err)
	}

	if depResp.Code == "" {
		t.Fatalf("Expected non-empty code, got empty")
	}
	if depResp.CancelKey == "" {
		t.Fatalf("Expected non-empty cancel key")
	}
	if depResp.PetName != "Sparky" {
		t.Fatalf("Expected pet name Sparky, got %s", depResp.PetName)
	}
	if depResp.Level != 15 {
		t.Fatalf("Expected level 15, got %d", depResp.Level)
	}

	// 3. Resgata com código formatado ("123-456")
	claimedBytes, claimedPet, err := client.Claim(depResp.Code)
	if err != nil {
		t.Fatalf("Failed to claim pet: %v", err)
	}

	if claimedPet.Name != pet.Name {
		t.Errorf("Expected pet name %s, got %s", pet.Name, claimedPet.Name)
	}
	if claimedPet.Level != pet.Level {
		t.Errorf("Expected level %d, got %d", pet.Level, claimedPet.Level)
	}
	if len(claimedBytes) != 64 {
		t.Errorf("Expected 64 bytes, got %d", len(claimedBytes))
	}

	// 4. Teste de Anti-Clonagem: Segundo resgate com mesmo código DEVE falhar!
	_, _, err = client.Claim(depResp.Code)
	if err == nil {
		t.Fatalf("Expected error on second claim (anti-cloning violation!), got success")
	}
}

func TestRelayCancel(t *testing.T) {
	server := NewServer()
	defer server.Close()

	ts := httptest.NewServer(server.Handler())
	defer ts.Close()

	client := NewClient(ts.URL)
	_, payload := helperPet("Blaze", 20)

	depResp, err := client.Deposit(payload, 10)
	if err != nil {
		t.Fatalf("Deposit failed: %v", err)
	}

	// Tentativa de cancelar com chave errada
	_, _, err = client.Cancel(depResp.Code, "wrong_key_12345")
	if err == nil {
		t.Fatalf("Expected error with wrong cancel key, got success")
	}

	// Cancelar com chave correta
	canceledBytes, canceledPet, err := client.Cancel(depResp.Code, depResp.CancelKey)
	if err != nil {
		t.Fatalf("Cancel failed: %v", err)
	}
	if canceledPet.Name != "Blaze" {
		t.Errorf("Expected Blaze, got %s", canceledPet.Name)
	}
	if len(canceledBytes) != 64 {
		t.Errorf("Expected 64 bytes, got %d", len(canceledBytes))
	}

	// Após cancelar, tentativa de resgate deve falhar
	_, _, err = client.Claim(depResp.Code)
	if err == nil {
		t.Fatalf("Expected error claiming canceled drop, got success")
	}
}

func TestRelayCorruptedPayloadRejected(t *testing.T) {
	server := NewServer()
	defer server.Close()

	ts := httptest.NewServer(server.Handler())
	defer ts.Close()

	client := NewClient(ts.URL)

	// Payload de 64 bytes corrompido (lixo)
	garbage := make([]byte, 64)
	copy(garbage, []byte("INVALID_TRASH_DATA"))

	_, err := client.Deposit(garbage, 5)
	if err == nil {
		t.Fatalf("Expected deposit of corrupted payload to fail, but succeeded")
	}
}

func TestRelayConcurrentMultiplayer(t *testing.T) {
	server := NewServer()
	defer server.Close()

	ts := httptest.NewServer(server.Handler())
	defer ts.Close()

	client := NewClient(ts.URL)

	const numPlayers = 30
	var wg sync.WaitGroup

	type tradeRecord struct {
		name string
		code string
	}

	trades := make(chan tradeRecord, numPlayers)

	// Fase 1: 30 jogadores depositando em paralelo
	for i := 0; i < numPlayers; i++ {
		wg.Add(1)
		go func(playerID int) {
			defer wg.Done()
			petName := fmt.Sprintf("Bitmon-%d", playerID)
			_, payload := helperPet(petName, uint8(playerID+1))

			resp, err := client.Deposit(payload, 5)
			if err != nil {
				t.Errorf("Deposit failed for player %d: %v", playerID, err)
				return
			}
			trades <- tradeRecord{name: petName, code: resp.Code}
		}(i)
	}

	wg.Wait()
	close(trades)

	// Fase 2: 30 amigos resgatando os pets em paralelo
	var claimWg sync.WaitGroup
	claimedCount := int64(0)
	var claimMu sync.Mutex

	for tr := range trades {
		claimWg.Add(1)
		go func(rec tradeRecord) {
			defer claimWg.Done()
			_, pet, err := client.Claim(rec.code)
			if err != nil {
				t.Errorf("Claim failed for code %s (%s): %v", rec.code, rec.name, err)
				return
			}
			if pet.Name != rec.name {
				t.Errorf("Expected %s, got %s", rec.name, pet.Name)
			}
			claimMu.Lock()
			claimedCount++
			claimMu.Unlock()
		}(tr)
	}

	claimWg.Wait()

	if claimedCount != numPlayers {
		t.Fatalf("Expected %d successful claims, got %d", numPlayers, claimedCount)
	}

	// Status final do relay: 0 drops ativos
	st, err := client.Status()
	if err != nil {
		t.Fatalf("Failed to get status: %v", err)
	}
	if st.ActiveDrops != 0 {
		t.Errorf("Expected 0 active drops, got %d", st.ActiveDrops)
	}
	if st.TotalClaimed != numPlayers {
		t.Errorf("Expected %d total claimed, got %d", numPlayers, st.TotalClaimed)
	}
}

func TestRelayTTL(t *testing.T) {
	server := NewServer()
	defer server.Close()

	// Cria drop com TTL de 100 milissegundos diretamente no servidor
	_, payload := helperPet("ShortLived", 1)

	// Usa TTL mínimo na função interna
	now := time.Now()
	code := "999888"
	var arr [64]byte
	copy(arr[:], payload)

	server.mu.Lock()
	server.drops[code] = &TradeDrop{
		Code:      code,
		CancelKey: "key",
		Payload:   arr,
		PetName:   "ShortLived",
		CreatedAt: now,
		ExpiresAt: now.Add(50 * time.Millisecond),
	}
	server.mu.Unlock()

	// Aguarda expirar
	time.Sleep(70 * time.Millisecond)

	// Tentativa de resgate deve falhar
	_, _, err := server.ClaimRaw(code)
	if err == nil {
		t.Fatalf("Expected expired drop to fail claim, but succeeded")
	}
}
