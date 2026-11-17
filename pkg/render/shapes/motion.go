package shapes

import "bitmon/pkg/render"

// ApplyMotionFrame ajusta a grade de pixels de acordo com o tipo de locomoção e a pose atual
func ApplyMotionFrame(grid *render.PixelGrid, shape BodyShape, pose render.Pose) *render.PixelGrid {
	if pose == render.PoseIdle1 {
		return grid // Pose 1 é a neutra de referência
	}

	_, locomotion := shape.Info()
	out := render.NewPixelGrid(grid.Width, grid.Height)

	switch locomotion {
	case LocomotionHover:
		// Levitação: flutua 1 pixel para cima no frame 2
		for y := 0; y < grid.Height; y++ {
			for x := 0; x < grid.Width; x++ {
				c := grid.Get(x, y)
				if !c.IsTransparent() {
					targetY := y - 1
					if targetY >= 0 {
						out.Set(x, targetY, c)
					}
				}
			}
		}

	case LocomotionSerpentine:
		// Sinuoso: ondulação lateral das vértebras (senóide simples)
		for y := 0; y < grid.Height; y++ {
			shiftX := 0
			if y%4 < 2 {
				shiftX = 1
			} else {
				shiftX = -1
			}

			for x := 0; x < grid.Width; x++ {
				c := grid.Get(x, y)
				if !c.IsTransparent() {
					targetX := x + shiftX
					if targetX >= 0 && targetX < grid.Width {
						out.Set(targetX, y, c)
					}
				}
			}
		}

	case LocomotionWingFlap:
		// Bater de asas: comprime ou eleva as asas nas laterais (x < 4 ou x > 11)
		for y := 0; y < grid.Height; y++ {
			for x := 0; x < grid.Width; x++ {
				c := grid.Get(x, y)
				if !c.IsTransparent() {
					targetY := y
					if (x < 4 || x > 11) && y > 2 && y < 10 {
						targetY = y - 1 // Eleva as pontas das asas
					}
					if targetY >= 0 && targetY < grid.Height {
						out.Set(x, targetY, c)
					}
				}
			}
		}

	case LocomotionAquaticWave:
		// Tentáculos / Barbatanas: ondulação na base inferior (y >= 10)
		for y := 0; y < grid.Height; y++ {
			shiftX := 0
			if y >= 10 {
				shiftX = 1
			}
			for x := 0; x < grid.Width; x++ {
				c := grid.Get(x, y)
				if !c.IsTransparent() {
					targetX := x + shiftX
					if targetX >= 0 && targetX < grid.Width {
						out.Set(targetX, y, c)
					}
				}
			}
		}

	default:
		// Bípedes e Quadrúpedes: respiração do tronco (y entre 5 e 11)
		for y := 0; y < grid.Height; y++ {
			for x := 0; x < grid.Width; x++ {
				c := grid.Get(x, y)
				if !c.IsTransparent() {
					targetY := y
					if y > 4 && y < 11 {
						targetY = y - 1
					}
					if targetY >= 0 && targetY < grid.Height {
						out.Set(x, targetY, c)
					}
				}
			}
		}
	}

	return out
}
