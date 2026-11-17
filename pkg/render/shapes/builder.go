package shapes

import (
	"bitmon/pkg/bitmon"
	"bitmon/pkg/render"
)

// Blueprints dos 14 formatos corporais (16x16)
var blueprints = map[BodyShape][16]string{
	// 1. Apenas Cabeça (Gastly, Koffing) - Esfera flutuante com aura de gás
	ShapeHeadOnly: {
		".....!!!!!!.....",
		"...!!######!!...",
		"..!!#******#!!..",
		".!#*#O#**#O#*#!.",
		".!#*########*#!.",
		".!#*!*!##!*!*#!.",
		"..!!#******#!!..",
		"...!!######!!...",
		".....!!!!!!.....",
		"......!..!......",
		".....!....!.....",
		"......!..!......",
		".......!!.......",
		"................",
		"................",
		"................",
	},

	// 2. Cabeça e Pernas (Oddish, Torchic) - Cabeça fofa com folha/crista e 2 perninhas
	ShapeHeadAndLegs: {
		".......!!.......",
		"......!!!!......",
		".....!!!!!!.....",
		"....########....",
		"...#********#...",
		"..#**O****O**#..",
		"..#**********#..",
		"..#***####***#..",
		"...#********#...",
		"....########....",
		".....#*##*#.....",
		".....#*##*#.....",
		".....#*##*#.....",
		"....##*##*##....",
		"....###..###....",
		"................",
	},

	// 3. Com Barbatanas / Aquático (Magikarp, Goldeen) - Peixe com barbatanas dorsal e caudal
	ShapeWithFins: {
		".......!!.......",
		"......!!!!......",
		".....!!!!!!.....",
		"....########....",
		"...#********#...",
		"..#**O*******#..",
		".!#***##*****#!.",
		"!!#**********#!!",
		"!!#**********#!!",
		".!#***##*****#!.",
		"..#**********#..",
		"...#********#...",
		"....########....",
		".....!!!!!!.....",
		"......!!!!......",
		".......!!.......",
	},

	// 4. Insetoide (Caterpie, Spinarak) - Exoesqueleto segmentado com 6 patas e antenas
	ShapeInsectoid: {
		"....!......!....",
		".....!....!.....",
		"....########....",
		"...#*#O##O#*#...",
		"...#********#...",
		"..#***####***#..",
		".!#**********#!.",
		"!#*#********#*#!",
		"!#*#***##***#*#!",
		".!#**********#!.",
		"..#***####***#..",
		"!#*#********#*#!",
		"!#*#..####..#*#!",
		".!#....##....#!.",
		"................",
		"................",
	},

	// 5. Quadrúpede Clássico (Bulbasaur, Eevee) - Quatro patas, orelhas e cauda
	ShapeQuadruped: {
		".....##..##.....",
		"....#**##**#....",
		"....#******#....",
		"...#**O##O**#...",
		"...#********#...",
		"..############..",
		".#************#.",
		".#***######***#.",
		".#***######***#.",
		".#************#.",
		"..############..",
		"..#*#......#*#..",
		"..#*#......#*#..",
		"..#*#......#*#..",
		".###........###.",
		"................",
	},

	// 6. Múltiplos Pares de Asas (Butterfree, Scyther) - 4 asas abertas
	ShapeMultiWings: {
		".!!!!......!!!!.",
		"!!!!!!....!!!!!!",
		"!!!!!!####!!!!!!",
		".!!!!#*OO*#!!!!.",
		"....#******#....",
		".!!#***##***#!!.",
		"!!!!#******#!!!!",
		"!!!!#******#!!!!",
		".!!#********#!!.",
		"....#******#....",
		".....#****#.....",
		"......#**#......",
		"......#**#......",
		".......##.......",
		"................",
		"................",
	},

	// 7. Múltiplos Corpos / Enxame (Dugtrio, Magneton) - 3 entidades conectadas
	ShapeMultiBodies: {
		".......####.....",
		"......#*OO*#....",
		"......#****#....",
		"..####.####.....",
		".#*OO*#.##......",
		".#****#.....####",
		"..####.....#*OO*",
		"...##......#****",
		"............####",
		"..##############",
		".#**************",
		".#**************",
		"..##############",
		"...############.",
		"....##########..",
		"................",
	},

	// 8. Tentáculos / Polimórfico (Tentacool, Octillery) - Cúpula com tentáculos sinuosos
	ShapeTentacles: {
		"....########....",
		"...#********#...",
		"..#**********#..",
		"..#***#OO#***#..",
		"..#**********#..",
		"...#********#...",
		"....########....",
		".....#*##*#.....",
		"....!*#..!*#....",
		"....!*#..!*#....",
		"...!*#....!*#...",
		"...!*#....!*#...",
		"....!*#..!*#....",
		".....!*#!*#.....",
		"......!!..!!....",
		"................",
	},

	// 9. Cabeça e Base Terrestre (Diglett, Weepinbell) - Emerge do solo
	ShapeHeadAndBase: {
		".....######.....",
		"....#******#....",
		"...#***OO***#...",
		"...#***##***#...",
		"...#********#...",
		"...#********#...",
		"...#********#...",
		"...#********#...",
		"...#********#...",
		"..############..",
		".#*!*!*!*!*!*!#.",
		".#!*!*!*!*!*!*#.",
		"################",
		"##*#*#*#*#*#*#*#",
		"################",
		"................",
	},

	// 10. Bípede com Cauda (Charmander, Lucario) - Postura ereta, braços, pernas e cauda
	ShapeBipedTail: {
		".....######.....",
		"....#*!##!*#....",
		"....#*O##O*#....",
		"....#******#....",
		".....######.....",
		"....#******#....",
		"..##*#****#*##..",
		"..#*#******#*#..",
		"..##*#****#*##..",
		"....#******#....",
		"....#******#..##",
		"....#*####*#.#*#",
		"....#*#..#*#.##.",
		"....#*#..#*#....",
		"...###....###...",
		"................",
	},

	// 11. Bípede sem Cauda (Machop, Gardevoir) - Humanóide compacto sem cauda
	ShapeBipedNoTail: {
		".....######.....",
		"....#*!##!*#....",
		"....#*O##O*#....",
		"....#******#....",
		".....######.....",
		"....#******#....",
		"..##*#****#*##..",
		"..#*#******#*#..",
		"..##*#****#*##..",
		"....#******#....",
		"....#******#....",
		"....#*####*#....",
		"....#*#..#*#....",
		"....#*#..#*#....",
		"...###....###...",
		"................",
	},

	// 12. Alado / Par de Asas (Pidgey, Zubat) - Asas amplas de pássaro/morcego
	ShapeSingleWings: {
		"......####......",
		".....#*OO*#.....",
		"....#******#....",
		"!!!!.######.!!!!",
		"!!!!!#****#!!!!!",
		"!!!!!!#**#!!!!!!",
		".!!!!!#**#!!!!!.",
		"..!!!!#**#!!!!..",
		"...!!!#**#!!!...",
		"....!#****#!....",
		".....#****#.....",
		"......#**#......",
		"......#**#......",
		".....##..##.....",
		".....##..##.....",
		"................",
	},

	// 13. Serpentino (Ekans, Dratini) - Corpo longo em 'S' contínuo
	ShapeSerpentine: {
		"....######......",
		"...#*#OO#*#.....",
		"...#******#.....",
		"....######......",
		"......##*#......",
		".......#*#......",
		".......#*#......",
		"......##*#......",
		"....##*#........",
		"...#*#..........",
		"..#*#...........",
		"..#*##..........",
		"...#*##.........",
		"....##*###......",
		"......####!.....",
		"................",
	},

	// 14. Cabeça e Braços (Geodude, Duskull) - Núcleo flutuante com braços musculosos laterais
	ShapeHeadAndArms: {
		".....######.....",
		"....#******#....",
		"..##*#O##O#*##..",
		".#*#********#*#.",
		".#*#*######*#*#.",
		".#*#********#*#.",
		"..##*#****#*##..",
		"....#******#....",
		".....######.....",
		"......!..!......",
		".....!....!.....",
		"................",
		"................",
		"................",
		"................",
		"................",
	},
}

// GetShapeForSpecies calcula qual dos 14 formatos anatômicos corresponde a uma dada espécie
func GetShapeForSpecies(speciesID bitmon.SpeciesID) BodyShape {
	// Mapeia 1..255 para 1..14
	val := (uint8(speciesID)-1)%14 + 1
	return BodyShape(val)
}

// BuildShapeSprite constrói a matriz 16x16 aplicando a anatomia do Shape, DNA e locomoção
func BuildShapeSprite(speciesID bitmon.SpeciesID, dna [10]byte, health bitmon.HealthStatus, pose render.Pose) *render.PixelGrid {
	shape := GetShapeForSpecies(speciesID)
	template, ok := blueprints[shape]
	if !ok {
		template = blueprints[ShapeBipedTail]
	}

	palette := getPalette(dna)
	grid := render.NewPixelGrid(16, 16)

	for y := 0; y < 16; y++ {
		row := template[y]
		for x := 0; x < 16; x++ {
			char := row[x]

			// Tratamento de olhos
			if char == 'O' {
				if health == bitmon.HealthSleeping || pose == render.PoseSleeping {
					grid.Set(x, y, palette.Detail) // Olho fechado
					continue
				} else if health == bitmon.HealthSick || pose == render.PoseSick {
					grid.Set(x, y, palette.Detail) // Olho tonto
					continue
				}
			}

			switch char {
			case '#':
				grid.Set(x, y, palette.Primary)
			case '*':
				grid.Set(x, y, palette.Secondary)
			case 'O':
				grid.Set(x, y, palette.Eye)
			case '!':
				grid.Set(x, y, palette.Detail)
			}
		}
	}

	// Aplica regras de animação específicas de cada shape (curva senoidal, bater de asas, levitação)
	return ApplyMotionFrame(grid, shape, pose)
}

type Palette struct {
	Primary   render.Color
	Secondary render.Color
	Eye       render.Color
	Detail    render.Color
}

func getPalette(dna [10]byte) Palette {
	variant := dna[0] % 4

	// Variante Dourada/Shiny rara
	if variant == 3 {
		return Palette{
			Primary:   render.Color{R: 245, G: 195, B: 35, A: 255},  // Dourado
			Secondary: render.Color{R: 255, G: 235, B: 140, A: 255}, // Creme
			Eye:       render.Color{R: 255, G: 50, B: 50, A: 255},   // Rubi
			Detail:    render.Color{R: 255, G: 255, B: 255, A: 255}, // Branco radiante
		}
	}

	// Variante Cyber / Neon
	if variant == 2 {
		return Palette{
			Primary:   render.Color{R: 20, G: 220, B: 240, A: 255},  // Ciano
			Secondary: render.Color{R: 255, G: 30, B: 160, A: 255},  // Magenta
			Eye:       render.Color{R: 255, G: 255, B: 255, A: 255}, // Branco
			Detail:    render.Color{R: 240, G: 240, B: 30, A: 255},  // Amarelo Neon
		}
	}

	// Variante Shadow
	if variant == 1 {
		return Palette{
			Primary:   render.Color{R: 45, G: 35, B: 65, A: 255},    // Roxo escuro
			Secondary: render.Color{R: 85, G: 70, B: 120, A: 255},  // Violeta
			Eye:       render.Color{R: 240, G: 40, B: 40, A: 255},   // Carmesim
			Detail:    render.Color{R: 160, G: 40, B: 220, A: 255},  // Púrpura
		}
	}

	// Paleta Padrão da Natureza
	return Palette{
		Primary:   render.Color{R: 40, G: 160, B: 80, A: 255},   // Verde Natural
		Secondary: render.Color{R: 140, G: 220, B: 120, A: 255}, // Verde Claro
		Eye:       render.Color{R: 20, G: 30, B: 40, A: 255},    // Escuro
		Detail:    render.Color{R: 230, G: 80, B: 40, A: 255},   // Laranja
	}
}
