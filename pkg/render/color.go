package render

import "fmt"

// Color representa uma cor RGBA de 32 bits
type Color struct {
	R, G, B, A uint8
}

// Cores comuns e transparentes
var (
	Transparent = Color{0, 0, 0, 0}
	Black       = Color{0, 0, 0, 255}
	White       = Color{255, 255, 255, 255}
)

// IsTransparent retorna se a cor é transparente
func (c Color) IsTransparent() bool {
	return c.A == 0
}

// ANSIForeground gera a sequência de escape TrueColor (24-bit) para cor de texto
func ANSIForeground(c Color) string {
	if c.IsTransparent() {
		return ""
	}
	return fmt.Sprintf("\033[38;2;%d;%d;%dm", c.R, c.G, c.B)
}

// ANSIBackground gera a sequência de escape TrueColor (24-bit) para cor de fundo
func ANSIBackground(c Color) string {
	if c.IsTransparent() {
		return ""
	}
	return fmt.Sprintf("\033[48;2;%d;%d;%dm", c.R, c.G, c.B)
}

// ANSIReset reseta as cores do terminal
const ANSIReset = "\033[0m"
