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

// GF(256) com polinômio irredutível 0x11D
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
		for j, c := range poly {
			next[j] ^= gfMul(c, gfExp[i])
			next[j+1] ^= c
		}
		poly = next
	}
	return poly
}

func rsComputeRemainder(data []byte, degree int) []byte {
	gen := rsGeneratorPoly(degree)
	rem := make([]byte, degree)
	for _, b := range data {
		factor := b ^ rem[0]
		copy(rem, rem[1:])
		rem[degree-1] = 0
		if factor != 0 {
			for i := 0; i < degree; i++ {
				rem[i] ^= gfMul(gen[len(gen)-1-i], factor)
			}
		}
	}
	return rem
}

// GenerateQR gera a matriz booleana (true = preto/módulo ativo, false = branco)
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
				if r == 0 || r == 6 || c == 0 || c == 6 || (r >= 2 && r <= 4 && c >= 2 && c <= 4) {
					grid[oy+r][ox+c] = true
				} else {
					grid[oy+r][ox+c] = false
				}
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
				if r == -2 || r == 2 || c == -2 || c == 2 || (r == 0 && c == 0) {
					grid[cy+r][cx+c] = true
				} else {
					grid[cy+r][cx+c] = false
				}
			}
		}
	}

	// 4. Módulo escuro (Dark module)
	darkRow, darkCol := 4*vInfo.version+9, 8
	isFunc[darkRow][darkCol] = true
	grid[darkRow][darkCol] = true

	// 5. Reservar áreas de informação de formato
	for i := 0; i < 9; i++ {
		if !isFunc[8][i] {
			isFunc[8][i] = true
		}
		if !isFunc[i][8] {
			isFunc[i][8] = true
		}
	}
	for i := 0; i < 8; i++ {
		if !isFunc[8][size-1-i] {
			isFunc[8][size-1-i] = true
		}
		if !isFunc[size-1-i][8] {
			isFunc[size-1-i][8] = true
		}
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

	// 7. Distribuição dos bits no padrão zigue-zague
	bitIdx := 0
	right := size - 1
	for right > 0 {
		if right == 6 {
			right-- // Pula a coluna vertical de sincronia
		}
		for vert := 0; vert < size; vert++ {
			for j := 0; j < 2; j++ {
				x := right - j
				// Sobe nas colunas pares a partir da direita, desce nas ímpares
				y := size - 1 - vert
				if (right/2)%2 == 0 {
					y = vert
				}

				if !isFunc[y][x] {
					bitVal := false
					if bitIdx < len(allBits) {
						bitVal = allBits[bitIdx]
						bitIdx++
					}
					// Aplica Máscara 0: (y + x) % 2 == 0
					if (y+x)%2 == 0 {
						bitVal = !bitVal
					}
					grid[y][x] = bitVal
				}
			}
		}
		right -= 2
	}

	// 8. Informações de Formato (Nível L = 01, Máscara 0 = 000 -> 01000b)
	// Código BCH(15, 5) para 01000b: formatBits = 0x77c4 (já com XOR mask 0x5412)
	formatBits := 0x77c4
	for i := 0; i < 15; i++ {
		bit := (formatBits>>i)&1 == 1
		if i <= 5 {
			grid[8][i] = bit
		} else if i == 6 {
			grid[8][7] = bit
		} else if i == 7 {
			grid[8][8] = bit
		} else if i == 8 {
			grid[7][8] = bit
		} else {
			grid[14-i][8] = bit
		}

		if i < 8 {
			grid[size-1-i][8] = bit
		} else {
			grid[8][size-15+i] = bit
		}
	}

	return grid, nil
}

// RenderQRToTerminal renderiza a matriz usando caracteres Unicode de meio-bloco (▀, ▄, █, ' ')
// permitindo exibir um QR Code nítido, compacto e 100% legível por câmeras de celular.
func RenderQRToTerminal(text string) (string, error) {
	grid, err := GenerateQR(text)
	if err != nil {
		return "", err
	}

	n := len(grid)
	quiet := 2 // Margem de segurança (quiet zone)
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

	var sb strings.Builder
	// Processa 2 linhas verticais por linha de texto usando meio-bloco
	for r := 0; r < totalSize; r += 2 {
		for c := 0; c < totalSize; c++ {
			top := canvas[r][c]
			bot := false
			if r+1 < totalSize {
				bot = canvas[r+1][c]
			}

			// Invertido para terminal com fundo escuro:
			// No terminal escuro, imprimir caractere acende o pixel (branco).
			// Fundo preto nativo do terminal = preto.
			// Para QR Code: Módulo preto = espaço ' ' (ou inverter).
			// Vamos usar a convenção padrão para terminais escuros (white-on-black):
			// Branco = █ (aceso), Preto = ' ' (apagado).
			// Se ambos forem pretos: ' '
			// Se ambos forem brancos: █
			// Se cima branco e baixo preto: ▀
			// Se cima preto e baixo branco: ▄
			if !top && !bot {
				// Ambos brancos (módulos inativos/fundo) -> aceso
				sb.WriteString("█")
			} else if top && bot {
				// Ambos pretos (módulos do QR) -> apagado
				sb.WriteString(" ")
			} else if !top && bot {
				// Top branco, bot preto
				sb.WriteString("▀")
			} else {
				// Top preto, bot branco
				sb.WriteString("▄")
			}
		}
		sb.WriteString("\n")
	}

	return sb.String(), nil
}
