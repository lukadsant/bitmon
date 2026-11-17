package digimon

import (
	"bitmon/pkg/bitmon"
	"bitmon/pkg/render"
)

// Templates de 16x16 para os estágios iniciais clássicos de Digimon
// '.' = Transparente
// '#' = Cor Primária
// '*' = Cor Secundária / Ventre
// 'O' = Olho (com Highlight)
// '!' = Detalhes (Chifres, Orelhas, Brotos)

var babyITemplates = [4][16]string{
	// 0: Estilo Botamon / Gatinho de Gelatina (Esfera 8x8 com orelhinhas)
	{
		"................",
		"................",
		"................",
		"................",
		"....!......!....",
		"...#*######*#...",
		"..#*!*####*!*#..",
		"..#*#OO##OO#*#..",
		"..#*#OO##OO#*#..",
		"..#*########*#..",
		"...#*######*#...",
		"....########....",
		"................",
		"................",
		"................",
		"................",
	},
	// 1: Estilo Yuramon / Broto Flutuante (Esfera com folhinha no topo)
	{
		".......!!.......",
		"......!!!!......",
		".......!!.......",
		"................",
		".....######.....",
		"...##******##...",
		"..#**######**#..",
		"..#*#OO##OO#*#..",
		"..#*#OO##OO#*#..",
		"..#**********#..",
		"...##******##...",
		".....######.....",
		"................",
		"................",
		"................",
		"................",
	},
	// 2: Estilo Chifrezinho / Gota (Tsunomon Baby)
	{
		".......!!.......",
		".......!!.......",
		"......!!!!......",
		".....######.....",
		"...##******##...",
		"..#**######**#..",
		"..#*#OO##OO#*#..",
		"..#*#OO##OO#*#..",
		"..#**********#..",
		"...##******##...",
		".....######.....",
		"................",
		"................",
		"................",
		"................",
		"................",
	},
	// 3: Estilo Poyomon / Fantasminha Translúcido (Curvatura em sino)
	{
		"................",
		"................",
		"................",
		".....######.....",
		"...##******##...",
		"..#**######**#..",
		"..#*#OO##OO#*#..",
		"..#*#OO##OO#*#..",
		"..#**********#..",
		"..#**********#..",
		"...#*#*##*#*#...",
		"....#..##..#....",
		"................",
		"................",
		"................",
		"................",
	},
}

var babyIITemplates = [4][16]string{
	// 0: Estilo Koromon (Orelhas de abano compridas e boquinha dentada)
	{
		"..!!........!!..",
		".!!!!......!!!!.",
		".!!!!......!!!!.",
		"..!!########!!..",
		"...#********#...",
		"..#**OO##OO**#..",
		"..#**OO##OO**#..",
		"..#**********#..",
		"..#*!*!##!*!*#..",
		"...#*######*#...",
		"....########....",
		".....#*##*#.....",
		"....##*##*##....",
		"....###..###....",
		"................",
		"................",
	},
	// 1: Estilo Tokomon (Corpo fofo que abre bocarra com dentes afiados)
	{
		"................",
		"....########....",
		"...#********#...",
		"..#**OO##OO**#..",
		"..#**OO##OO**#..",
		"..#*########*#..",
		"..#*!*!*!*!*!#..",
		"..#*########*#..",
		"...#********#...",
		"....########....",
		".....#*##*#.....",
		".....#*##*#.....",
		"....##*##*##....",
		"....###..###....",
		"................",
		"................",
	},
	// 2: Estilo Tsunomon (Chifre metálico proeminente e pelagem lateral)
	{
		".......!!.......",
		"......!!!!......",
		"......!!!!......",
		".....######.....",
		"..!!#******#!!..",
		".!#**OO##OO**#!.",
		".!#**OO##OO**#!.",
		"..#**********#..",
		"...#*######*#...",
		"....########....",
		".....#*##*#.....",
		"....##*##*##....",
		"....###..###....",
		"................",
		"................",
		"................",
	},
	// 3: Estilo Tanemon (Broto com folhas abertas e raiz/patinhas)
	{
		"....!!....!!....",
		".....!!..!!.....",
		"......!!!!......",
		".....######.....",
		"...##******##...",
		"..#**OO##OO**#..",
		"..#**OO##OO**#..",
		"..#**********#..",
		"...##******##...",
		".....######.....",
		".....#*##*#.....",
		"....##*##*##....",
		"....###..###....",
		"................",
		"................",
		"................",
	},
}

// BuildBabySprite renderiza o estágio Baby I (Fresh) inspirado nos V-Pets
func BuildBabySprite(dna [10]byte, health bitmon.HealthStatus, pose render.Pose) *render.PixelGrid {
	variant := dna[1] % 4
	template := babyITemplates[variant]
	palette := getBabyPalette(dna)

	grid := render.NewPixelGrid(16, 16)

	for y := 0; y < 16; y++ {
		row := template[y]
		for x := 0; x < 16; x++ {
			char := row[x]

			// Animação de respiração / bobbing suave
			targetY := y
			if pose == render.PoseIdle2 && y > 3 && y < 12 {
				targetY = y - 1
			}

			// Olhos de Digimon com Highlight brilhante
			if char == 'O' {
				if health == bitmon.HealthSleeping || pose == render.PoseSleeping {
					grid.Set(x, targetY, palette.Detail) // Olho fechado
					continue
				} else if health == bitmon.HealthSick || pose == render.PoseSick {
					grid.Set(x, targetY, palette.Detail) // Olho doente
					continue
				}

				// Se for o pixel superior esquerdo do olho de 2x2, coloca brilho branco!
				if (x%4 == 1 || x%4 == 2) && y == 7 {
					grid.Set(x, targetY, render.White) // Brilho/Highlight nos olhos
					continue
				}
				grid.Set(x, targetY, palette.Eye)
				continue
			}

			switch char {
			case '#':
				grid.Set(x, targetY, palette.Primary)
			case '*':
				grid.Set(x, targetY, palette.Secondary)
			case '!':
				grid.Set(x, targetY, palette.Detail)
			}
		}
	}

	return grid
}

// BuildInTrainingSprite renderiza o estágio Baby II (In-Training)
func BuildInTrainingSprite(dna [10]byte, health bitmon.HealthStatus, pose render.Pose) *render.PixelGrid {
	variant := dna[2] % 4
	template := babyIITemplates[variant]
	palette := getBabyPalette(dna)

	grid := render.NewPixelGrid(16, 16)

	for y := 0; y < 16; y++ {
		row := template[y]
		for x := 0; x < 16; x++ {
			char := row[x]

			targetY := y
			if pose == render.PoseIdle2 && y > 2 && y < 11 {
				targetY = y - 1
			}

			if char == 'O' {
				if health == bitmon.HealthSleeping || pose == render.PoseSleeping {
					grid.Set(x, targetY, palette.Detail)
					continue
				} else if health == bitmon.HealthSick || pose == render.PoseSick {
					grid.Set(x, targetY, palette.Detail)
					continue
				}

				// Highlight branco no topo dos olhos
				if y == 5 && (x == 5 || x == 9) {
					grid.Set(x, targetY, render.White)
					continue
				}
				grid.Set(x, targetY, palette.Eye)
				continue
			}

			switch char {
			case '#':
				grid.Set(x, targetY, palette.Primary)
			case '*':
				grid.Set(x, targetY, palette.Secondary)
			case '!':
				grid.Set(x, targetY, palette.Detail)
			}
		}
	}

	return grid
}

type BabyPalette struct {
	Primary   render.Color
	Secondary render.Color
	Eye       render.Color
	Detail    render.Color
}

func getBabyPalette(dna [10]byte) BabyPalette {
	variant := dna[0] % 4

	// Shiny Dourado raro
	if variant == 3 {
		return BabyPalette{
			Primary:   render.Color{R: 250, G: 210, B: 50, A: 255},  // Amarelo Dourado
			Secondary: render.Color{R: 255, G: 245, B: 180, A: 255}, // Creme Claro
			Eye:       render.Color{R: 230, G: 40, B: 40, A: 255},   // Rubi
			Detail:    render.Color{R: 255, G: 255, B: 255, A: 255}, // Branco
		}
	}

	// Cyber / Neon (Pabumon elétrico)
	if variant == 2 {
		return BabyPalette{
			Primary:   render.Color{R: 50, G: 220, B: 240, A: 255},  // Ciano
			Secondary: render.Color{R: 255, G: 120, B: 200, A: 255}, // Rosa Chiclete
			Eye:       render.Color{R: 20, G: 30, B: 60, A: 255},    // Escuro
			Detail:    render.Color{R: 255, G: 230, B: 40, A: 255},  // Amarelo
		}
	}

	// Shadow / Dark (Botamon clássico negro)
	if variant == 1 {
		return BabyPalette{
			Primary:   render.Color{R: 40, G: 40, B: 45, A: 255},    // Preto Fosco
			Secondary: render.Color{R: 80, G: 80, B: 90, A: 255},    // Chumbo
			Eye:       render.Color{R: 255, G: 230, B: 40, A: 255},  // Amarelo Radiante
			Detail:    render.Color{R: 240, G: 60, B: 60, A: 255},   // Carmesim
		}
	}

	// Padrão Rosa / Pêssego (Koromon clássico)
	return BabyPalette{
		Primary:   render.Color{R: 255, G: 140, B: 160, A: 255}, // Rosa Koromon
		Secondary: render.Color{R: 255, G: 200, B: 210, A: 255}, // Pêssego
		Eye:       render.Color{R: 40, G: 20, B: 30, A: 255},    // Escuro
		Detail:    render.Color{R: 255, G: 80, B: 100, A: 255},  // Vermelho
	}
}
