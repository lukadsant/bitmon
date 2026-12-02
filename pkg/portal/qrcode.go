package portal

import (
	"fmt"
	"strings"
)

// Versões de QR Code suportadas para o protocolo Bitmon
type qrVersionInfo struct {
	version     int
	size        int
	dataBytes   int
	ecBytes     int
	alignCenter int // 0 se não tiver
}

var supportedVersions = []qrVersionInfo{
	{version: 1, size: 21, dataBytes: 19, ecBytes: 7, alignCenter: 0},
	{version: 2, size: 25, dataBytes: 34, ecBytes: 10, alignCenter: 18},
	{version: 3, size: 29, dataBytes: 55, ecBytes: 15, alignCenter: 22},
	{version: 4, size: 33, dataBytes: 80, ecBytes: 20, alignCenter: 26},
	{version: 5, size: 37, dataBytes: 108, ecBytes: 26, alignCenter: 30},
}

// GF(256) com polinômio irredutível 0x11D (285)
var (
	gfExp [512]byte
	gfLog [256]byte
)

func init() {
	val := 1
	for i := 0; i < 255; i++ {
		gfExp[i] = byte(val)
		gfExp[i+255] = byte(val)
		gfLog[val] = byte(i)
		val <<= 1
		if val&0x100 != 0 {
			val ^= 0x11d
		}
	}
}

func gfMul(x, y byte) byte {
	if x == 0 || y == 0 {
		return 0
	}
	return gfExp[int(gfLog[x])+int(gfLog[y])]
}

func rsGeneratorPoly(degree int) []byte {
	poly := []byte{1}
	for i := 0; i < degree; i++ {
		next := make([]byte, len(poly)+1)
		factor := gfExp[i]
		for j, c := range poly {
			next[j] ^= c
			next[j+1] ^= gfMul(c, factor)
		}
		poly = next
	}
	return poly
}

func rsComputeRemainder(data []byte, degree int) []byte {
	gen := rsGeneratorPoly(degree)
	result := make([]byte, len(data)+degree)
	copy(result, data)

	for i := 0; i < len(data); i++ {
		factor := result[i]
		if factor != 0 {
			for j, c := range gen {
				result[i+j] ^= gfMul(c, factor)
			}
		}
	}
	return result[len(data):]
}

// GenerateQR gera a matriz booleana (true = preto/módulo ativo, false = branco)
// estritamente em conformidade com o padrão ISO/IEC 18004
func GenerateQR(text string) ([][]bool, error) {
	textBytes := []byte(text)

	// Seleciona a menor versão que comporta os dados (Modo Byte: 4 bits modo + 8 bits tamanho + bytes)
	var vInfo *qrVersionInfo
	for i := range supportedVersions {
		// Capacidade máxima em bytes: dataBytes - 2 (4 bits modo + 8 bits count + 4 bits terminator)
		maxTextLen := supportedVersions[i].dataBytes - 2
		if len(textBytes) <= maxTextLen {
			vInfo = &supportedVersions[i]
			break
		}
	}

	if vInfo == nil {
		return nil, fmt.Errorf("text too long for portable QR: %d bytes", len(textBytes))
	}

	size := vInfo.size
	grid := make([][]bool, size)
	isFunc := make([][]bool, size)
	for i := range grid {
		grid[i] = make([]bool, size)
		isFunc[i] = make([]bool, size)
	}

	// 1. Padrões de Busca (Finder patterns 7x7) nos cantos superior-esquerdo, superior-direito e inferior-esquerdo
	setFinder := func(ox, oy int) {
		for r := 0; r < 7; r++ {
			for c := 0; c < 7; c++ {
				isFunc[oy+r][ox+c] = true
				grid[oy+r][ox+c] = (r == 0 || r == 6 || c == 0 || c == 6 || (r >= 2 && r <= 4 && c >= 2 && c <= 4))
			}
		}
		// Separadores em branco
		for r := -1; r <= 7; r++ {
			for c := -1; c <= 7; c++ {
				y, x := oy+r, ox+c
				if y >= 0 && y < size && x >= 0 && x < size {
					isFunc[y][x] = true
					if !(r >= 0 && r < 7 && c >= 0 && c < 7) {
						grid[y][x] = false
					}
				}
			}
		}
	}

	setFinder(0, 0)
	setFinder(size-7, 0)
	setFinder(0, size-7)

	// 2. Linhas de sincronia (Timing patterns)
	for i := 8; i < size-8; i++ {
		isFunc[6][i] = true
		grid[6][i] = (i % 2 == 0)
		isFunc[i][6] = true
		grid[i][6] = (i % 2 == 0)
	}

	// 3. Padrão de alinhamento (Alignment pattern 5x5) para versão >= 2
	if vInfo.alignCenter > 0 {
		cx, cy := vInfo.alignCenter, vInfo.alignCenter
		for r := -2; r <= 2; r++ {
			for c := -2; c <= 2; c++ {
				isFunc[cy+r][cx+c] = true
				grid[cy+r][cx+c] = (r == -2 || r == 2 || c == -2 || c == 2 || (r == 0 && c == 0))
			}
		}
	}

	// 4. Módulo escuro (Dark module) no canto inferior esquerdo do alinhamento vertical
	isFunc[size-8][8] = true
	grid[size-8][8] = true

	// 5. Reservar áreas de informação de formato
	for i := 0; i < 9; i++ {
		isFunc[8][i] = true
		isFunc[i][8] = true
	}
	for i := 0; i < 8; i++ {
		isFunc[8][size-1-i] = true
		isFunc[size-1-i][8] = true
	}

	// 6. Montagem dos dados (Codewords)
	var bitBuffer []bool
	appendBits := func(val int, count int) {
		for i := count - 1; i >= 0; i-- {
			bitBuffer = append(bitBuffer, (val>>i)&1 == 1)
		}
	}

	// Modo Byte (0100)
	appendBits(4, 4)
	// Contagem de caracteres (8 bits para V1-V9)
	appendBits(len(textBytes), 8)
	// Dados
	for _, b := range textBytes {
		appendBits(int(b), 8)
	}
	// Terminador (até 4 zeros)
	totalDataBits := vInfo.dataBytes * 8
	remBits := totalDataBits - len(bitBuffer)
	if remBits > 4 {
		remBits = 4
	}
	appendBits(0, remBits)

	// Preencher até múltiplo de 8
	for len(bitBuffer)%8 != 0 {
		bitBuffer = append(bitBuffer, false)
	}

	// Codewords de dados
	dataCodewords := make([]byte, 0, vInfo.dataBytes)
	for i := 0; i < len(bitBuffer); i += 8 {
		var b byte
		for bit := 0; bit < 8; bit++ {
			if bitBuffer[i+bit] {
				b |= (1 << (7 - bit))
			}
		}
		dataCodewords = append(dataCodewords, b)
	}

	// Preenchimento alternado (Pad bytes 0xEC e 0x11)
	padBytes := []byte{0xEC, 0x11}
	padIdx := 0
	for len(dataCodewords) < vInfo.dataBytes {
		dataCodewords = append(dataCodewords, padBytes[padIdx])
		padIdx ^= 1
	}

	// Código corretor de erro Reed-Solomon
	ecCodewords := rsComputeRemainder(dataCodewords, vInfo.ecBytes)

	// Lista total de codewords
	finalCodewords := append(dataCodewords, ecCodewords...)

	// Converte codewords para fluxo de bits
	var allBits []bool
	for _, b := range finalCodewords {
		for bit := 7; bit >= 0; bit-- {
			allBits = append(allBits, (b>>bit)&1 == 1)
		}
	}

	// 7. Distribuição dos bits no padrão zigue-zague conforme ISO/IEC 18004
	// Começa no canto inferior direito (row: size-1, col: size-1) e sobe (inc = -1)
	bitIdx := 0
	inc := -1
	row := size - 1
	for col := size - 1; col > 0; col -= 2 {
		if col == 6 {
			col-- // Pula a coluna vertical de sincronia
		}
		for {
			for c := 0; c < 2; c++ {
				x := col - c
				y := row
				if !isFunc[y][x] {
					bitVal := false
					if bitIdx < len(allBits) {
						bitVal = allBits[bitIdx]
						bitIdx++
					}
					// Aplica Máscara 0: (row + col) % 2 == 0
					if (y+x)%2 == 0 {
						bitVal = !bitVal
					}
					grid[y][x] = bitVal
				}
			}
			row += inc
			if row < 0 || row >= size {
				row -= inc
				inc = -inc
				break
			}
		}
	}

	// 8. Informações de Formato (Nível L = 01, Máscara 0 = 000 -> 01000b)
	// Código BCH(15, 5) para 01000b: formatBits = 0x77c4 (já com XOR mask 0x5412)
	formatBits := 0x77c4
	for i := 0; i < 15; i++ {
		mod := (formatBits>>i)&1 == 1

		// Vertical
		if i < 6 {
			grid[i][8] = mod
		} else if i < 8 {
			grid[i+1][8] = mod
		} else {
			grid[size-15+i][8] = mod
		}

		// Horizontal
		if i < 8 {
			grid[8][size-i-1] = mod
		} else if i < 9 {
			grid[8][15-i-1+1] = mod
		} else {
			grid[8][15-i-1] = mod
		}
	}

	return grid, nil
}

// RenderQRToTerminal renderiza o QR Code no terminal usando caracteres de meio-bloco (▀, ▄, █, ' ')
// com sequências ANSI 24-bit TrueColor explícitas (Fundo Branco Puro #FFFFFF e Frente Preta #000000)
// e margem de 4 módulos (Quiet Zone ISO), garantindo leitura instantânea por câmeras de celular em qualquer terminal.
func RenderQRToTerminal(text string) (string, error) {
	grid, err := GenerateQR(text)
	if err != nil {
		return "", err
	}

	n := len(grid)
	quiet := 4 // Margem de segurança obrigatória da norma ISO/IEC
	totalSize := n + quiet*2

	// Cria uma matriz expandida com a borda em branco (false = branco)
	canvas := make([][]bool, totalSize)
	for r := 0; r < totalSize; r++ {
		canvas[r] = make([]bool, totalSize)
		for c := 0; c < totalSize; c++ {
			gr := r - quiet
			gc := c - quiet
			if gr >= 0 && gr < n && gc >= 0 && gc < n {
				canvas[r][c] = grid[gr][gc]
			} else {
				canvas[r][c] = false // Borda branca
			}
		}
	}

	// Sequências ANSI TrueColor: Fundo 100% Branco (RGB 255,255,255), Frente 100% Preto (RGB 0,0,0)
	const (
		ansiWhiteBgBlackFg = "\033[48;2;255;255;255m\033[38;2;0;0;0m"
		ansiReset          = "\033[0m"
	)

	var sb strings.Builder
	for r := 0; r < totalSize; r += 2 {
		sb.WriteString("  ") // Margem estética à esquerda
		sb.WriteString(ansiWhiteBgBlackFg)
		for c := 0; c < totalSize; c++ {
			top := canvas[r][c]
			bot := false
			if r+1 < totalSize {
				bot = canvas[r+1][c]
			}

			// Com fundo branco e frente preta:
			// ▀ (meio-bloco superior): topo preto (frente), base branca (fundo)
			// ▄ (meio-bloco inferior): topo branco (fundo), base preta (frente)
			// █ (bloco cheio): ambos pretos (frente)
			// ' ' (espaço): ambos brancos (fundo)
			if top && bot {
				sb.WriteString("█")
			} else if !top && !bot {
				sb.WriteString(" ")
			} else if top && !bot {
				sb.WriteString("▀")
			} else {
				sb.WriteString("▄")
			}
		}
		sb.WriteString(ansiReset)
		sb.WriteString("\n")
	}

	return sb.String(), nil
}

// RenderSVG gera um código SVG vetorial puro representando a matriz do QR Code
func RenderSVG(text string) (string, error) {
	grid, err := GenerateQR(text)
	if err != nil {
		return "", err
	}

	n := len(grid)
	quiet := 4
	total := n + quiet*2

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="240" height="240" shape-rendering="crispEdges">`, total, total))
	sb.WriteString(`<rect width="100%" height="100%" fill="#ffffff"/>`)
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if grid[r][c] {
				sb.WriteString(fmt.Sprintf(`<rect x="%d" y="%d" width="1" height="1" fill="#000000"/>`, c+quiet, r+quiet))
			}
		}
	}
	sb.WriteString(`</svg>`)
	return sb.String(), nil
}

