package bitmon

import (
	"crypto/rand"
	"fmt"
	"strings"
	"time"
)

// Constantes do Protocolo Bitmon
const (
	BinaryPacketSize = 64
	ProtocolVersion  = 1
	MagicByte0       = 'B'
	MagicByte1       = 'M'
	MaxNameLength    = 16
)

// SpeciesID define as espécies de Bitmons disponíveis
type SpeciesID uint8

const (
	SpeciesCyberLizard SpeciesID = 1
	SpeciesSparkPup     SpeciesID = 2
	SpeciesAquaSprout   SpeciesID = 3
	SpeciesGlitchGolem  SpeciesID = 4
	SpeciesSolarBird    SpeciesID = 5
)

// HealthStatus define os estados de saúde e viagem
type HealthStatus uint8

const (
	HealthNormal    HealthStatus = 0
	HealthSleeping  HealthStatus = 1
	HealthSick      HealthStatus = 2
	HealthInTransit HealthStatus = 3
)

// Bitmon representa a entidade viva do monstro em memória
type Bitmon struct {
	SpeciesID    SpeciesID
	Name         string
	XP           uint32
	Level        uint8
	Hunger       uint8        // 0 a 100 (0 = satisfeito, 100 = com muita fome)
	Energy       uint8        // 0 a 100
	Happiness    uint8        // 0 a 100
	Health       HealthStatus
	BranchID     uint8        // ID do ramo de mitose
	Generation   uint32       // Contador de ações / gerações
	BirthTime    time.Time
	LastCareTime time.Time
	GenesisDNA   [10]byte     // DNA imutável da linhagem
}

// New cria um novo Bitmon recém-nascido
func New(name string, species SpeciesID) *Bitmon {
	now := time.Now().UTC()
	var dna [10]byte
	_, _ = rand.Read(dna[:])

	if len(name) > MaxNameLength {
		name = name[:MaxNameLength]
	}

	return &Bitmon{
		SpeciesID:    species,
		Name:         strings.TrimSpace(name),
		XP:           0,
		Level:        1,
		Hunger:       15,
		Energy:       100,
		Happiness:    100,
		Health:       HealthNormal,
		BranchID:     0,
		Generation:   1,
		BirthTime:    now,
		LastCareTime: now,
		GenesisDNA:   dna,
	}
}

// SpeciesName retorna o nome legível da espécie
func (b *Bitmon) SpeciesName() string {
	switch b.SpeciesID {
	case SpeciesCyberLizard:
		return "CyberLizard"
	case SpeciesSparkPup:
		return "SparkPup"
	case SpeciesAquaSprout:
		return "AquaSprout"
	case SpeciesGlitchGolem:
		return "GlitchGolem"
	case SpeciesSolarBird:
		return "SolarBird"
	default:
		return fmt.Sprintf("UnknownSpecies#%d", b.SpeciesID)
	}
}

// Feed alimenta o Bitmon, reduzindo a fome
func (b *Bitmon) Feed(foodValue uint8) {
	if b.Health == HealthInTransit {
		return
	}
	if b.Hunger > foodValue {
		b.Hunger -= foodValue
	} else {
		b.Hunger = 0
	}
	b.LastCareTime = time.Now().UTC()
	b.Generation++
	b.GainXP(10)
}

// Play brinca com o Bitmon, aumentando felicidade e reduzindo energia
func (b *Bitmon) Play() {
	if b.Health == HealthInTransit {
		return
	}
	if b.Energy >= 15 {
		b.Energy -= 15
		if b.Happiness <= 85 {
			b.Happiness += 15
		} else {
			b.Happiness = 100
		}
		b.GainXP(25)
	}
	b.LastCareTime = time.Now().UTC()
	b.Generation++
}

// GainXP adiciona experiência e recalcula o nível
func (b *Bitmon) GainXP(amount uint32) {
	b.XP += amount
	// A cada 100 XP sobe um nível (máximo 100)
	newLevel := uint8(1 + (b.XP / 100))
	if newLevel > 100 {
		newLevel = 100
	}
	b.Level = newLevel
}

// SimulateTimePassage atualiza os status com base no tempo decorrido no mundo real
func (b *Bitmon) SimulateTimePassage(now time.Time) {
	if b.Health == HealthInTransit {
		return // Não degrada enquanto estiver viajando no meio físico
	}

	elapsed := now.Sub(b.LastCareTime)
	hours := int(elapsed.Hours())
	if hours <= 0 {
		return
	}

	// +5 fome por hora
	hungerIncrease := uint8(hours * 5)
	if int(b.Hunger)+int(hungerIncrease) > 100 {
		b.Hunger = 100
	} else {
		b.Hunger += hungerIncrease
	}

	// -3 energia por hora
	energyDecrease := uint8(hours * 3)
	if b.Energy > energyDecrease {
		b.Energy -= energyDecrease
	} else {
		b.Energy = 0
	}

	// Se a fome for extrema (>80), adoece e perde felicidade
	if b.Hunger > 80 {
		b.Health = HealthSick
		if b.Happiness > 10 {
			b.Happiness -= 10
		}
	}

	b.LastCareTime = now
}

// BranchMitosis cria uma ramificação (clone de linhagem) do Bitmon
func (b *Bitmon) BranchMitosis() *Bitmon {
	clone := *b
	clone.BranchID = b.BranchID + 1
	clone.Generation++
	return &clone
}
