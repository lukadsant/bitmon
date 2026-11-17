package render

import "bitmon/pkg/bitmon"

// Pose define a postura ou frame de animação
type Pose int

const (
	PoseIdle1 Pose = iota
	PoseIdle2
	PoseSleeping
	PoseEating
	PoseSick
)

// Palette define as cores temáticas do Bitmon
type Palette struct {
	Primary   Color
	Secondary Color
	Eye       Color
	Detail    Color
}

// getPaletteForDNA determina a paleta de cores a partir da espécie e do GenesisDNA
func getPaletteForDNA(species bitmon.SpeciesID, dna [10]byte) Palette {
	paletteVariant := dna[0] % 4

	// Variante Dourada/Shiny rara
	if paletteVariant == 3 {
		return Palette{
			Primary:   Color{245, 195, 35, 255},  // Dourado
			Secondary: Color{255, 235, 140, 255}, // Creme brilhante
			Eye:       Color{255, 50, 50, 255},   // Olho Rubi
			Detail:    Color{255, 255, 255, 255}, // Branco brilhante
		}
	}

	// Variante Cyber / Neon
	if paletteVariant == 2 {
		return Palette{
			Primary:   Color{20, 220, 240, 255},  // Ciano Neon
			Secondary: Color{255, 30, 160, 255}, // Magenta
			Eye:       Color{255, 255, 255, 255}, // Branco
			Detail:    Color{240, 240, 30, 255},  // Amarelo Neon
		}
	}

	// Variante Shadow
	if paletteVariant == 1 {
		return Palette{
			Primary:   Color{45, 35, 65, 255},    // Roxo escuro
			Secondary: Color{85, 70, 120, 255},  // Violeta
			Eye:       Color{240, 40, 40, 255},   // Olhos carmesim
			Detail:    Color{160, 40, 220, 255},  // Púrpura
		}
	}

	// Paleta Padrão da Espécie (paletteVariant == 0)
	switch species {
	case bitmon.SpeciesCyberLizard:
		return Palette{
			Primary:   Color{40, 180, 80, 255},   // Verde Esmeralda
			Secondary: Color{140, 230, 120, 255}, // Verde Claro
			Eye:       Color{255, 215, 0, 255},   // Amarelo
			Detail:    Color{20, 100, 40, 255},   // Verde Escuro
		}
	case bitmon.SpeciesSparkPup:
		return Palette{
			Primary:   Color{240, 190, 20, 255},  // Amarelo Choque
			Secondary: Color{255, 230, 120, 255}, // Creme
			Eye:       Color{40, 30, 20, 255},    // Preto/Castanho
			Detail:    Color{230, 50, 40, 255},   // Bochecha vermelha
		}
	case bitmon.SpeciesAquaSprout:
		return Palette{
			Primary:   Color{40, 150, 230, 255},  // Azul Oceano
			Secondary: Color{140, 210, 255, 255}, // Azul Água
			Eye:       Color{20, 40, 80, 255},    // Azul Profundo
			Detail:    Color{80, 200, 100, 255},  // Broto verde
		}
	case bitmon.SpeciesGlitchGolem:
		return Palette{
			Primary:   Color{120, 130, 140, 255}, // Cinza Rocha
			Secondary: Color{170, 180, 190, 255}, // Cinza Claro
			Eye:       Color{0, 255, 200, 255},   // Sensor Turquesa
			Detail:    Color{70, 75, 80, 255},    // Junções escuras
		}
	case bitmon.SpeciesSolarBird:
		return Palette{
			Primary:   Color{240, 100, 30, 255},  // Laranja Solar
			Secondary: Color{255, 180, 40, 255},  // Amarelo Fogo
			Eye:       Color{40, 20, 10, 255},    // Escuro
			Detail:    Color{220, 40, 20, 255},   // Crista Vermelha
		}
	default:
		return Palette{
			Primary:   Color{160, 160, 160, 255},
			Secondary: Color{210, 210, 210, 255},
			Eye:       Color{0, 0, 0, 255},
			Detail:    Color{80, 80, 80, 255},
		}
	}
}

// Templates 16x16 de sprites para cada espécie
var rawSprites = map[bitmon.SpeciesID][16]string{
	bitmon.SpeciesCyberLizard: {
		"....######......",
		"...#*!##!*#.....",
		"..#*!####!*#....",
		"..#*O#**#O*#....",
		"..#*##**##*#....",
		"...########.....",
		"...#*####*#.....",
		"..#********#....",
		"..#*#****#*#....",
		"..#********#....",
		"..#********#....",
		"...#******#.....",
		"...#*#..#*#..##.",
		"...#.#..#.#.#*#.",
		"..##.##.##.##*#.",
		"..........###...",
	},
	bitmon.SpeciesSparkPup: {
		".##........##...",
		".#*#......#*#...",
		".#*#......#*#...",
		"..#********#....",
		".#**O****O**#...",
		".#*!******!*#...",
		"..#***##***#....",
		"...########.....",
		"..#********#....",
		".#**********#...",
		".#***#**#***#...",
		".#**********#...",
		"..#********#....",
		"...#*#..#*#...#.",
		"...#.#..#.#..#*#",
		"..##.##.##.##.#.",
	},
	bitmon.SpeciesAquaSprout: {
		".......!!.......",
		"......!!!!......",
		".......!!.......",
		"....########....",
		"...#********#...",
		"..#**O****O**#..",
		"..#**********#..",
		"..#***####***#..",
		"...#********#...",
		"....#******#....",
		"...#********#...",
		"..#**********#..",
		"..#***#**#***#..",
		"...#********#...",
		"....#*#..#*#....",
		"...##.##.##.##..",
	},
	bitmon.SpeciesGlitchGolem: {
		"...##########...",
		"..#*!*!*!*!*!#..",
		"..#*########*#..",
		"..#*#O#**#O#*#..",
		"..#*########*#..",
		"..#*!*!*!*!*!#..",
		"...##########...",
		"...#*#....#*#...",
		"..#***####***#..",
		"..#**********#..",
		"..#*!*!**!*!*#..",
		"..#**********#..",
		"...#********#...",
		"...#*#....#*#...",
		"...#*#....#*#...",
		"..###......###..",
	},
	bitmon.SpeciesSolarBird: {
		"......!!!!......",
		".....!!!!!!.....",
		"....########....",
		"...#********#...",
		"..#**O****O**#..",
		"..#****!!****#..",
		"...#********#...",
		"...#********#...",
		".##**********##.",
		"#*#**********#*#",
		"#*#***#**#***#*#",
		".##**********##.",
		"...#********#...",
		"....#******#....",
		"....#!#..#!#....",
		"...##.##.##.##..",
	},
}

// GenerateSprite cria a grade de pixels 16x16 adaptada para o estado e DNA do Bitmon
func GenerateSprite(pet *bitmon.Bitmon, pose Pose) *PixelGrid {
	grid := NewPixelGrid(16, 16)
	palette := getPaletteForDNA(pet.SpeciesID, pet.GenesisDNA)

	template, ok := rawSprites[pet.SpeciesID]
	if !ok {
		template = rawSprites[bitmon.SpeciesCyberLizard]
	}

	// Ajuste do frame de acordo com a pose
	for y := 0; y < 16; y++ {
		row := template[y]
		for x := 0; x < 16; x++ {
			char := row[x]

			// Animação de respiração (Idle2): eleva o corpo em 1 pixel ou expande
			targetY := y
			if pose == PoseIdle2 && y > 3 && y < 13 {
				targetY = y - 1
			}

			// Modificação de Olhos de acordo com a pose
			if char == 'O' {
				if pet.Health == bitmon.HealthSleeping || pose == PoseSleeping {
					// Olho fechado: traço horizontal escuro
					grid.Set(x, targetY, palette.Detail)
					continue
				} else if pet.Health == bitmon.HealthSick || pose == PoseSick {
					// Olho tonto/doente: espiral ou cor de detalhe
					grid.Set(x, targetY, palette.Detail)
					continue
				}
			}

			// Renderiza as cores de acordo com o caractere do template
			switch char {
			case '#':
				grid.Set(x, targetY, palette.Primary)
			case '*':
				grid.Set(x, targetY, palette.Secondary)
			case 'O':
				grid.Set(x, targetY, palette.Eye)
			case '!':
				grid.Set(x, targetY, palette.Detail)
			default:
				// '.' é transparente
			}
		}
	}

	// Adiciona acessório de chifre/antena baseado no DNA (se dna[1] > 180)
	if pet.GenesisDNA[1] > 180 {
		grid.Set(7, 0, palette.Detail)
		grid.Set(8, 0, palette.Detail)
	}

	return grid
}
