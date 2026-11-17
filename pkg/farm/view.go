package farm

import (
	"fmt"
	"strings"

	"bitmon/pkg/bitmon"
	"bitmon/pkg/render"
	"bitmon/pkg/render/digimon"
	"bitmon/pkg/render/shapes"
)

func progressBar(val uint8, max uint8, fillChar, emptyChar string) string {
	totalBlocks := 8
	filled := int((float64(val) / float64(max)) * float64(totalBlocks))
	if filled > totalBlocks {
		filled = totalBlocks
	}
	return strings.Repeat(fillChar, filled) + strings.Repeat(emptyChar, totalBlocks-filled)
}

func getPetSpriteGrid(pet *bitmon.Bitmon) *render.PixelGrid {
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

// RenderFarmCard retorna as 8 linhas de texto de um Bitmon (Sprite + Card compacto)
func RenderFarmCard(idx int, m *FarmMember) []string {
	grid := getPetSpriteGrid(m.Pet)
	spriteLines := strings.Split(strings.TrimRight(grid.RenderToTerminal(), "\n"), "\n")

	stage := digimon.GetEvolutionStage(m.Pet.Level)
	stageName, _ := stage.Info()

	shape := shapes.GetShapeForSpecies(m.Pet.SpeciesID)
	shapeName, _ := shape.Info()

	statusStr := "Normal"
	switch m.Pet.Health {
	case bitmon.HealthSleeping:
		statusStr = "Dormindo 💤"
	case bitmon.HealthSick:
		statusStr = "Doente 🤒"
	case bitmon.HealthInTransit:
		statusStr = "Em Viagem 🚀"
	}

	cardLines := []string{
		fmt.Sprintf("\033[1;37m[%2d] %-10s\033[0m \033[1;32m(Nív %d)\033[0m", idx, m.Pet.Name, m.Pet.Level),
		fmt.Sprintf("Estágio: %s", stageName),
		fmt.Sprintf("Shape:   %s", shapeName),
		fmt.Sprintf("Fome:    [%s] %2d%%", progressBar(m.Pet.Hunger, 100, "█", "░"), m.Pet.Hunger),
		fmt.Sprintf("Energia: [%s] %2d%%", progressBar(m.Pet.Energy, 100, "█", "░"), m.Pet.Energy),
		fmt.Sprintf("Felic:   [%s] %2d%%", progressBar(m.Pet.Happiness, 100, "█", "░"), m.Pet.Happiness),
		fmt.Sprintf("Estado:  %s", statusStr),
		fmt.Sprintf("\033[2mArquivo: %s\033[0m", m.FileName),
	}

	result := make([]string, 8)
	for i := 0; i < 8; i++ {
		sLine := ""
		if i < len(spriteLines) {
			sLine = spriteLines[i]
		}
		cLine := ""
		if i < len(cardLines) {
			cLine = cardLines[i]
		}
		result[i] = fmt.Sprintf("%s  %-30s", sLine, cLine)
	}

	return result
}

// RenderFarmGrid gera o painel completo da fazenda com 2 Bitmons por linha
func RenderFarmGrid(dirPath string, members []*FarmMember) string {
	var sb strings.Builder

	sb.WriteString("\n =================================================================================================\n")
	sb.WriteString(fmt.Sprintf("   🏡 \033[1;36mBITMON DIGI-FARM\033[0m (%d Criaturas no Rancho: %s)\n", len(members), dirPath))
	sb.WriteString(" =================================================================================================\n\n")

	if len(members) == 0 {
		sb.WriteString("  (Nenhum Bitmon encontrado neste diretório. Execute 'bitmon seed-farm' para povoar!)\n\n")
		return sb.String()
	}

	// Agrupa em pares de 2 por linha
	for i := 0; i < len(members); i += 2 {
		left := RenderFarmCard(i+1, members[i])

		if i+1 < len(members) {
			right := RenderFarmCard(i+2, members[i+1])
			for row := 0; row < 8; row++ {
				sb.WriteString(fmt.Sprintf(" %s │ %s\n", left[row], right[row]))
			}
		} else {
			// Apenas 1 Bitmon na última linha
			for row := 0; row < 8; row++ {
				sb.WriteString(fmt.Sprintf(" %s\n", left[row]))
			}
		}
		sb.WriteString(" ──────────────────────────────────────────────────┴──────────────────────────────────────────────\n")
	}

	return sb.String()
}
