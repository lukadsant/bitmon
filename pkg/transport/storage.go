package transport

import (
	"encoding/base64"
	"fmt"
	"os"
	"strings"

	"bitmon/pkg/bitmon"
)

// SaveToFile grava o Bitmon em um arquivo binário de 64 bytes
func SaveToFile(filePath string, b *bitmon.Bitmon) error {
	data, err := b.Encode()
	if err != nil {
		return fmt.Errorf("transport: failed to encode bitmon: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("transport: failed to write file %s: %w", filePath, err)
	}

	return nil
}

// LoadFromFile lê e valida o Bitmon de um arquivo binário de 64 bytes
func LoadFromFile(filePath string) (*bitmon.Bitmon, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("transport: failed to read file %s: %w", filePath, err)
	}

	b, err := bitmon.Decode(data)
	if err != nil {
		return nil, fmt.Errorf("transport: invalid bitmon in %s: %w", filePath, err)
	}

	return b, nil
}

// ExportToCarrier simula o envio do Bitmon para uma mídia externa (ex: Pendrive, Tag, etc)
// 1. Grava uma cópia ativa no destino.
// 2. Marca a cópia local como HealthInTransit (bloqueado para jogo).
func ExportToCarrier(homeFilePath, carrierFilePath string) error {
	pet, err := LoadFromFile(homeFilePath)
	if err != nil {
		return err
	}

	if pet.Health == bitmon.HealthInTransit {
		return fmt.Errorf("transport: bitmon is already in transit")
	}

	// 1. Grava no destino com status normal
	traveler := *pet
	traveler.Health = bitmon.HealthNormal
	traveler.Generation++
	if err := SaveToFile(carrierFilePath, &traveler); err != nil {
		return fmt.Errorf("transport: failed to write to carrier: %w", err)
	}

	// 2. Coloca o original local como 'Em Viagem'
	pet.Health = bitmon.HealthInTransit
	pet.Generation++
	if err := SaveToFile(homeFilePath, pet); err != nil {
		return fmt.Errorf("transport: failed to update home status: %w", err)
	}

	return nil
}

// ReturnFromCarrier simula o retorno do Bitmon da mídia externa de volta para a máquina local
// 1. Lê o estado atualizado da mídia externa.
// 2. Atualiza a máquina local com os novos dados e restaura status para HealthNormal.
// 3. Remove ou limpa a mídia externa para evitar cópias órfãs.
func ReturnFromCarrier(homeFilePath, carrierFilePath string) error {
	traveler, err := LoadFromFile(carrierFilePath)
	if err != nil {
		return fmt.Errorf("transport: failed to read carrier: %w", err)
	}

	// Restaura status para ativo
	traveler.Health = bitmon.HealthNormal
	traveler.Generation++

	if err := SaveToFile(homeFilePath, traveler); err != nil {
		return fmt.Errorf("transport: failed to update home pet: %w", err)
	}

	// Remove arquivo temporário do transportador
	_ = os.Remove(carrierFilePath)

	return nil
}

// ReceivePayload restaura o Bitmon na máquina local a partir de uma string Base64 ou URI bitmon://
func ReceivePayload(homeFilePath string, rawPayload string) (*bitmon.Bitmon, error) {
	s := strings.TrimSpace(rawPayload)
	s = strings.TrimPrefix(s, "bitmon://")

	data, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("transport: invalid base64 payload: %w", err)
	}

	traveler, err := bitmon.Decode(data)
	if err != nil {
		return nil, fmt.Errorf("transport: invalid bitmon data: %w", err)
	}

	// Restaura status para ativo
	traveler.Health = bitmon.HealthNormal
	traveler.Generation++

	if err := SaveToFile(homeFilePath, traveler); err != nil {
		return nil, fmt.Errorf("transport: failed to save restored bitmon to %s: %w", homeFilePath, err)
	}

	return traveler, nil
}
