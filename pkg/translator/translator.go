package translator

import (
	"fmt"
	"strings"

	"bitmon/pkg/bitmon"
	"bitmon/pkg/render/digimon"
	"bitmon/pkg/render/shapes"
)

// Description encapsula a interpretação semântica e visual de um Bitmon
type Description struct {
	Name        string
	ShapeName   string
	Locomotion  string
	StageName   string
	Personality string
	ColorTheme  string
	BioLore     string
	AIPrompt    string
}

// Translate traduz os dados brutos de 64 bytes para biologia descritiva e prompt de arte
func Translate(pet *bitmon.Bitmon) *Description {
	shape := shapes.GetShapeForSpecies(pet.SpeciesID)
	shapeName, loco := shape.Info()

	locoDesc := "Flutuante / Levitação"
	switch loco {
	case shapes.LocomotionBipedal:
		locoDesc = "Bípede (Marcha ereta sobre duas patas)"
	case shapes.LocomotionQuadrupedal:
		locoDesc = "Quadrúpede (Locomoção estável em 4 apoios)"
	case shapes.LocomotionAquaticWave:
		locoDesc = "Aquático (Propulsão por ondulação de nadadeiras/tentáculos)"
	case shapes.LocomotionSerpentine:
		locoDesc = "Serpentino (Rastejo lateral em curvas senoidais contínuas)"
	case shapes.LocomotionWingFlap:
		locoDesc = "Alado (Voo por batimento de asas)"
	case shapes.LocomotionMultiSwarm:
		locoDesc = "Enxame (Coordenação síncrona de múltiplos núcleos)"
	}

	stage := digimon.GetEvolutionStage(pet.Level)
	stageName, _ := stage.Info()

	// 1. Determina a Paleta Fenotípica a partir do DNA
	variant := pet.GenesisDNA[0] % 4
	colorTheme := "Verde Natural / Terrestre com destaques claros"
	colorPrompt := "natural emerald green and earthy tones"

	switch variant {
	case 1:
		colorTheme = "Sombrio / Carmesim Noturno com tons púrpuras"
		colorPrompt = "dark shadowy obsidian and crimson glowing accents"
	case 2:
		colorTheme = "Cyberpunk / Neon Ciano e Magenta radiante"
		colorPrompt = "cyberpunk neon cyan and vibrant magenta circuit markings"
	case 3:
		colorTheme = "Dourado Lendário Radiante (Variante Shiny Rara)"
		colorPrompt = "radiant golden scales, shiny rare mythical aura, glowing ruby eyes"
	}

	// 2. Determina a Personalidade e Comportamento pelos Status Vitais
	var traits []string
	if pet.Happiness >= 80 {
		traits = append(traits, "extremamente confiante e alegre")
	} else if pet.Happiness <= 30 {
		traits = append(traits, "desanimado e carente de atenção")
	} else {
		traits = append(traits, "sereno e equilibrado")
	}

	if pet.Hunger >= 70 {
		traits = append(traits, "inquieto por estar com fome")
	} else if pet.Hunger <= 20 {
		traits = append(traits, "saciado e de barriga cheia")
	}

	if pet.Energy <= 25 {
		traits = append(traits, "bocejando com frequência e sonolento")
	} else if pet.Energy >= 80 {
		traits = append(traits, "cheio de vitalidade e pronto para explorar")
	}

	personality := strings.Join(traits, ", ")

	// 3. Monta o Lore Narrativo em Português
	var bio strings.Builder
	bio.WriteString(fmt.Sprintf("%s é uma criatura pertencente ao arquétipo anatômico dos %s. ", pet.Name, shapeName))
	bio.WriteString(fmt.Sprintf("Atualmente no estágio %s (Nível %d com %d XP), possui locomoção do tipo %s. ", stageName, pet.Level, pet.XP, locoDesc))
	bio.WriteString(fmt.Sprintf("Sua pigmentação manifesta um padrão %s. ", colorTheme))
	bio.WriteString(fmt.Sprintf("No momento, apresenta comportamento %s. ", personality))
	bio.WriteString(fmt.Sprintf("Carrega a linhagem genética ancestral #%02x%02x com %d gerações registradas no seu DNA.", pet.GenesisDNA[0], pet.GenesisDNA[1], pet.Generation))

	// 4. Monta o Prompt em Inglês para IA / Artistas
	prompt := fmt.Sprintf(
		"masterpiece, high quality, concept art of a fantasy creature named %s, %s body archetype (%s), life stage: %s, %s, %s demeanor, intricate details, anime creature style, 4k resolution, clean lighting",
		pet.Name, shapeName, locoDesc, stageName, colorPrompt, personality,
	)

	return &Description{
		Name:        pet.Name,
		ShapeName:   shapeName,
		Locomotion:  locoDesc,
		StageName:   stageName,
		Personality: personality,
		ColorTheme:  colorTheme,
		BioLore:     bio.String(),
		AIPrompt:    prompt,
	}
}
