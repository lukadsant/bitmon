package digimon

// EvolutionStage define os estágios biológicos de vida inspirados nos V-Pets
type EvolutionStage int

const (
	StageBaby        EvolutionStage = 1 // Nível 1..5   (Baby I / Fresh - Esfera pura, olhos gigantes)
	StageInTraining  EvolutionStage = 2 // Nível 6..14  (Baby II - Esfera com dentes, orelhas, chifre)
	StageRookie      EvolutionStage = 3 // Nível 15..29 (Child / Rookie - Proporção Chibi, Shape completo)
	StageChampion    EvolutionStage = 4 // Nível 30..50 (Adult / Champion - Predador maduro, garras, couraça)
	StageMega        EvolutionStage = 5 // Nível 51..100(Mega / Cyber - Máxima complexidade, asas/blindagem)
)

// Info retorna o nome em português e a escala aproximada do estágio
func (s EvolutionStage) Info() (string, string) {
	switch s {
	case StageBaby:
		return "Bebê (Fresh)", "8x8 a 10x10 px (Esfera e Olhos Grandes)"
	case StageInTraining:
		return "Em Treinamento (In-Training)", "12x12 px (Boca Dentada e Apêndices)"
	case StageRookie:
		return "Criança (Rookie)", "14x14 px (Proporção Chibi 1:1)"
	case StageChampion:
		return "Campeão (Champion)", "16x16 px (Predador / Silhueta Plena)"
	case StageMega:
		return "Mega (Hiper-Evoluído)", "16x16 px (Blindagem e Asas Máximas)"
	default:
		return "Desconhecido", "16x16 px"
	}
}

// GetEvolutionStage calcula o estágio com base no nível do Bitmon (1..100)
func GetEvolutionStage(level uint8) EvolutionStage {
	if level <= 5 {
		return StageBaby
	}
	if level <= 14 {
		return StageInTraining
	}
	if level <= 29 {
		return StageRookie
	}
	if level <= 50 {
		return StageChampion
	}
	return StageMega
}
