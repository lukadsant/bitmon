package shapes

// BodyShape representa uma das 14 categorias anatômicas clássicas
type BodyShape uint8

const (
	ShapeHeadOnly     BodyShape = 1  // 1. Apenas Cabeça (Gastly, Koffing)
	ShapeHeadAndLegs  BodyShape = 2  // 2. Cabeça e Pernas (Oddish, Torchic)
	ShapeWithFins     BodyShape = 3  // 3. Com Barbatanas / Aquático (Magikarp, Goldeen)
	ShapeInsectoid    BodyShape = 4  // 4. Insetoide (Caterpie, Spinarak)
	ShapeQuadruped    BodyShape = 5  // 5. Quadrúpede (Bulbasaur, Eevee)
	ShapeMultiWings   BodyShape = 6  // 6. Múltiplos Pares de Asas (Butterfree, Scyther)
	ShapeMultiBodies  BodyShape = 7  // 7. Múltiplos Corpos (Dugtrio, Magneton)
	ShapeTentacles    BodyShape = 8  // 8. Tentáculos / Multiforme (Tentacool, Octillery)
	ShapeHeadAndBase  BodyShape = 9  // 9. Cabeça e Base Vertical (Diglett, Weepinbell)
	ShapeBipedTail    BodyShape = 10 // 10. Bípede com Cauda (Charmander, Lucario)
	ShapeBipedNoTail  BodyShape = 11 // 11. Bípede sem Cauda (Machop, Gardevoir)
	ShapeSingleWings  BodyShape = 12 // 12. Único Par de Asas (Pidgey, Zubat)
	ShapeSerpentine   BodyShape = 13 // 13. Serpentino (Ekans, Dratini)
	ShapeHeadAndArms  BodyShape = 14 // 14. Cabeça e Braços (Geodude, Duskull)
)

// LocomotionType define o tipo de locomoção e animação característico do formato
type LocomotionType int

const (
	LocomotionHover       LocomotionType = iota // Flutuação / Levitação (Bobbing vertical)
	LocomotionBipedal                           // Passos bípedes
	LocomotionQuadrupedal                       // Quatro apoios no solo
	LocomotionAquaticWave                       // Ondulação fluida aquática
	LocomotionSerpentine                        // Rastejo senoidal lateral
	LocomotionWingFlap                          // Bater de asas
	LocomotionMultiSwarm                        // Enxame / cabeças vibrando
)

// Info retorna o nome descritivo e tipo de locomoção de um shape
func (s BodyShape) Info() (string, LocomotionType) {
	switch s {
	case ShapeHeadOnly:
		return "Apenas Cabeça (Flutuante)", LocomotionHover
	case ShapeHeadAndLegs:
		return "Cabeça e Pernas", LocomotionBipedal
	case ShapeWithFins:
		return "Aquático (Barbatanas)", LocomotionAquaticWave
	case ShapeInsectoid:
		return "Insetoide (Múltiplas Patas)", LocomotionQuadrupedal
	case ShapeQuadruped:
		return "Quadrúpede Clássico", LocomotionQuadrupedal
	case ShapeMultiWings:
		return "Múltiplos Pares de Asas", LocomotionWingFlap
	case ShapeMultiBodies:
		return "Múltiplos Corpos / Enxame", LocomotionMultiSwarm
	case ShapeTentacles:
		return "Tentáculos / Polimórfico", LocomotionAquaticWave
	case ShapeHeadAndBase:
		return "Cabeça e Base Terrestre", LocomotionHover
	case ShapeBipedTail:
		return "Bípede com Cauda", LocomotionBipedal
	case ShapeBipedNoTail:
		return "Bípede sem Cauda", LocomotionBipedal
	case ShapeSingleWings:
		return "Alado (Par de Asas)", LocomotionWingFlap
	case ShapeSerpentine:
		return "Serpentino (Sinuoso)", LocomotionSerpentine
	case ShapeHeadAndArms:
		return "Cabeça e Braços (Flutuante)", LocomotionHover
	default:
		return "Desconhecido", LocomotionHover
	}
}
