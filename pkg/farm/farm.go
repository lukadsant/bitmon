package farm

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"bitmon/pkg/bitmon"
	"bitmon/pkg/transport"
)

// FarmMember representa um Bitmon residente na fazenda
type FarmMember struct {
	FilePath string
	FileName string
	Pet      *bitmon.Bitmon
}

// LoadFarm escaneia o diretório por arquivos *.bitmon e carrega cada criatura
func LoadFarm(dirPath string) ([]*FarmMember, error) {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, fmt.Errorf("farm: failed to read directory %s: %w", dirPath, err)
	}

	var members []*FarmMember
	now := time.Now().UTC()

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".bitmon") {
			continue
		}

		fullPath := filepath.Join(dirPath, entry.Name())
		pet, err := transport.LoadFromFile(fullPath)
		if err != nil {
			// Ignora arquivos corrompidos ou que não sejam Bitmon
			continue
		}

		// Simula passagem do tempo
		pet.SimulateTimePassage(now)

		members = append(members, &FarmMember{
			FilePath: fullPath,
			FileName: entry.Name(),
			Pet:      pet,
		})
	}

	// Ordena por ID da espécie / Shape
	sort.Slice(members, func(i, j int) bool {
		if members[i].Pet.SpeciesID == members[j].Pet.SpeciesID {
			return members[i].Pet.Name < members[j].Pet.Name
		}
		return members[i].Pet.SpeciesID < members[j].Pet.SpeciesID
	})

	return members, nil
}

// FeedAll alimenta todos os Bitmons da fazenda que não estejam em viagem
func FeedAll(members []*FarmMember, foodValue uint8) error {
	for _, m := range members {
		if m.Pet.Health == bitmon.HealthInTransit {
			continue
		}
		m.Pet.Feed(foodValue)
		if err := transport.SaveToFile(m.FilePath, m.Pet); err != nil {
			return fmt.Errorf("farm: failed to save pet %s: %w", m.Pet.Name, err)
		}
	}
	return nil
}

// SeedData define as informações dos 14 Shapes clássicos para povoamento
type SeedData struct {
	Name      string
	SpeciesID uint8
	Level     uint8
	FileName  string
}

// DefaultFourteenSeeds contém os 14 arquétipos representativos
var DefaultFourteenSeeds = []SeedData{
	{Name: "Koffy", SpeciesID: 1, Level: 3, FileName: "koffy.bitmon"},          // Shape 1: HeadOnly (Bebê I)
	{Name: "Pip", SpeciesID: 2, Level: 8, FileName: "pip.bitmon"},              // Shape 2: HeadAndLegs (Bebê II)
	{Name: "Finny", SpeciesID: 3, Level: 16, FileName: "finny.bitmon"},         // Shape 3: WithFins (Rookie)
	{Name: "Buggy", SpeciesID: 4, Level: 22, FileName: "buggy.bitmon"},         // Shape 4: Insectoid (Rookie)
	{Name: "Lupus", SpeciesID: 5, Level: 34, FileName: "lupus.bitmon"},         // Shape 5: Quadruped (Champion)
	{Name: "Flutter", SpeciesID: 6, Level: 20, FileName: "flutter.bitmon"},     // Shape 6: MultiWings (Rookie)
	{Name: "Trio", SpeciesID: 7, Level: 25, FileName: "trio.bitmon"},           // Shape 7: MultiBodies (Rookie)
	{Name: "Octo", SpeciesID: 8, Level: 18, FileName: "octo.bitmon"},           // Shape 8: Tentacles (Rookie)
	{Name: "Sproutlet", SpeciesID: 9, Level: 10, FileName: "sproutlet.bitmon"}, // Shape 9: HeadAndBase (Bebê II)
	{Name: "Draco", SpeciesID: 10, Level: 36, FileName: "draco.bitmon"},        // Shape 10: BipedTail (Champion)
	{Name: "Brawler", SpeciesID: 11, Level: 28, FileName: "brawler.bitmon"},    // Shape 11: BipedNoTail (Rookie)
	{Name: "Avix", SpeciesID: 12, Level: 31, FileName: "avix.bitmon"},          // Shape 12: SingleWings (Champion)
	{Name: "Naja", SpeciesID: 13, Level: 40, FileName: "naja.bitmon"},          // Shape 13: Serpentine (Champion)
	{Name: "Rocky", SpeciesID: 14, Level: 19, FileName: "rocky.bitmon"},        // Shape 14: HeadAndArms (Rookie)
}

// SeedFourteenShapes gera os 14 Bitmons representando os 14 arquétipos anatômicos
func SeedFourteenShapes(dirPath string) ([]string, error) {
	var createdFiles []string

	for _, s := range DefaultFourteenSeeds {
		pet := bitmon.New(s.Name, bitmon.SpeciesID(s.SpeciesID))
		pet.Level = s.Level
		// Calcula XP correspondente ao nível
		pet.XP = uint32(s.Level-1) * 100

		targetPath := filepath.Join(dirPath, s.FileName)
		if err := transport.SaveToFile(targetPath, pet); err != nil {
			return createdFiles, fmt.Errorf("farm: failed to seed %s: %w", s.FileName, err)
		}
		createdFiles = append(createdFiles, s.FileName)
	}

	return createdFiles, nil
}
