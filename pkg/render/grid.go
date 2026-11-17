package render

import "strings"

// PixelGrid representa uma matriz 2D de pixels coloridos
type PixelGrid struct {
	Width  int
	Height int
	Pixels []Color
}

// NewPixelGrid cria uma nova grade com as dimensões especificadas
func NewPixelGrid(width, height int) *PixelGrid {
	return &PixelGrid{
		Width:  width,
		Height: height,
		Pixels: make([]Color, width*height),
	}
}

// Set define a cor de um pixel nas coordenadas (x, y)
func (g *PixelGrid) Set(x, y int, c Color) {
	if x >= 0 && x < g.Width && y >= 0 && y < g.Height {
		g.Pixels[y*g.Width+x] = c
	}
}

// Get retorna a cor de um pixel nas coordenadas (x, y)
func (g *PixelGrid) Get(x, y int) Color {
	if x >= 0 && x < g.Width && y >= 0 && y < g.Height {
		return g.Pixels[y*g.Width+x]
	}
	return Transparent
}

// RenderToTerminal converte a grade de pixels em string TrueColor para o terminal
// Utiliza caracteres de meio bloco superior '▀' para dobrar a resolução vertical (2 pixels por linha de texto)
func (g *PixelGrid) RenderToTerminal() string {
	var sb strings.Builder

	for y := 0; y < g.Height; y += 2 {
		for x := 0; x < g.Width; x++ {
			top := g.Get(x, y)
			bottom := g.Get(x, y+1)

			topTrans := top.IsTransparent()
			bottomTrans := bottom.IsTransparent()

			if topTrans && bottomTrans {
				sb.WriteString(ANSIReset + " ")
			} else if !topTrans && bottomTrans {
				// Pixel de cima colorido, de baixo transparente: '▀' com FG da cor de cima
				sb.WriteString(ANSIReset + ANSIForeground(top) + "▀")
			} else if topTrans && !bottomTrans {
				// Pixel de cima transparente, de baixo colorido: '▄' com FG da cor de baixo
				sb.WriteString(ANSIReset + ANSIForeground(bottom) + "▄")
			} else {
				// Ambos coloridos: '▀' com FG = cima e BG = baixo
				sb.WriteString(ANSIForeground(top) + ANSIBackground(bottom) + "▀")
			}
		}
		sb.WriteString(ANSIReset + "\n")
	}

	return sb.String()
}
