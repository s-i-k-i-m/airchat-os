package netinfo

import (
	"fmt"
	"strings"
)

// QRMatrix holds a square boolean QR module grid (true = dark module).
type QRMatrix struct {
	Version int
	Size    int
	Modules [][]bool
}

type qrSpec struct {
	version       int
	size          int
	totalCodeword int
	dataCodeword  int
	blocks        int
	ecPerBlock    int
	alignCenter   int // 0 if version 1, else single alignment center (v2..v6)
}

// ISO/IEC 18004 Error Correction Level L specifications for Versions 1..6.
var qrSpecsL = []qrSpec{
	{version: 1, size: 21, totalCodeword: 26, dataCodeword: 19, blocks: 1, ecPerBlock: 7, alignCenter: 0},
	{version: 2, size: 25, totalCodeword: 44, dataCodeword: 34, blocks: 1, ecPerBlock: 10, alignCenter: 18},
	{version: 3, size: 29, totalCodeword: 70, dataCodeword: 55, blocks: 1, ecPerBlock: 15, alignCenter: 22},
	{version: 4, size: 33, totalCodeword: 100, dataCodeword: 80, blocks: 1, ecPerBlock: 20, alignCenter: 26},
	{version: 5, size: 37, totalCodeword: 134, dataCodeword: 108, blocks: 1, ecPerBlock: 26, alignCenter: 30},
	{version: 6, size: 41, totalCodeword: 172, dataCodeword: 136, blocks: 2, ecPerBlock: 18, alignCenter: 34},
}

// EncodeQR encodes arbitrary text (up to 134 bytes) into an ISO/IEC 18004 QR Code (Byte mode, EC Level L).
func EncodeQR(text string) (*QRMatrix, error) {
	raw := []byte(text)
	var chosen *qrSpec
	for i := range qrSpecsL {
		// Byte mode uses 4 bits mode + 8 bits length for versions 1..9.
		// Need at least 12 + len(raw)*8 bits fitting in dataCodeword*8.
		if 12+len(raw)*8 <= qrSpecsL[i].dataCodeword*8 {
			chosen = &qrSpecsL[i]
			break
		}
	}
	if chosen == nil {
		return nil, fmt.Errorf("qr payload too long (%d bytes, max 134)", len(raw))
	}

	bits := make([]bool, 0, chosen.dataCodeword*8)
	appendBits := func(val, count int) {
		for i := count - 1; i >= 0; i-- {
			bits = append(bits, ((val>>i)&1) != 0)
		}
	}

	// Mode indicator: Byte (0100)
	appendBits(0b0100, 4)
	// Character count indicator: 8 bits for V1..V9
	appendBits(len(raw), 8)
	// Data bytes
	for _, b := range raw {
		appendBits(int(b), 8)
	}
	// Terminator (up to 4 zero bits)
	maxBits := chosen.dataCodeword * 8
	for i := 0; i < 4 && len(bits) < maxBits; i++ {
		bits = append(bits, false)
	}
	// Pad to byte boundary
	for len(bits)%8 != 0 {
		bits = append(bits, false)
	}
	// Pad codewords alternating 0xEC, 0x11
	padBytes := []byte{0xEC, 0x11}
	for idx := 0; len(bits) < maxBits; idx++ {
		appendBits(int(padBytes[idx%2]), 8)
	}

	dataCW := make([]byte, chosen.dataCodeword)
	for i := range dataCW {
		var b byte
		for bit := 0; bit < 8; bit++ {
			if bits[i*8+bit] {
				b |= 1 << (7 - bit)
			}
		}
		dataCW[i] = b
	}

	// Split into blocks, compute Reed-Solomon EC codewords, and interleave.
	blockLen := chosen.dataCodeword / chosen.blocks
	dataBlocks := make([][]byte, chosen.blocks)
	ecBlocks := make([][]byte, chosen.blocks)
	for b := 0; b < chosen.blocks; b++ {
		blk := dataCW[b*blockLen : (b+1)*blockLen]
		dataBlocks[b] = blk
		ecBlocks[b] = rsRemainder(blk, chosen.ecPerBlock)
	}

	finalCW := make([]byte, 0, chosen.totalCodeword)
	for i := 0; i < blockLen; i++ {
		for b := 0; b < chosen.blocks; b++ {
			finalCW = append(finalCW, dataBlocks[b][i])
		}
	}
	for i := 0; i < chosen.ecPerBlock; i++ {
		for b := 0; b < chosen.blocks; b++ {
			finalCW = append(finalCW, ecBlocks[b][i])
		}
	}

	// Build base grid and function mask.
	n := chosen.size
	base := makeGrid(n)
	isFunc := makeGrid(n)

	placeFinder(base, isFunc, 0, 0)
	placeFinder(base, isFunc, 0, n-7)
	placeFinder(base, isFunc, n-7, 0)
	placeSeparators(base, isFunc, n)
	if chosen.alignCenter > 0 {
		placeAlignment(base, isFunc, chosen.alignCenter, chosen.alignCenter)
	}
	placeTiming(base, isFunc, n)
	// Dark module at (4*version + 9, 8) -> (n - 8, 8)
	base[n-8][8] = true
	isFunc[n-8][8] = true
	reserveFormatBits(isFunc, n)

	// Place final codewords + remainder bits (7 remainder bits for v2..v6; unused modules stay false).
	dataBits := make([]bool, len(finalCW)*8+7)
	for i, cw := range finalCW {
		for bit := 0; bit < 8; bit++ {
			dataBits[i*8+bit] = ((cw >> (7 - bit)) & 1) != 0
		}
	}
	placeDataBits(base, isFunc, n, dataBits)

	// Try all 8 masks and choose lowest ISO penalty score.
	bestScore := int(^uint(0) >> 1)
	var bestGrid [][]bool
	for mask := 0; mask < 8; mask++ {
		cand := cloneGrid(base)
		applyMask(cand, isFunc, n, mask)
		placeFormatInfo(cand, n, mask) // EC Level L = 01
		score := penaltyScore(cand, n)
		if score < bestScore {
			bestScore = score
			bestGrid = cand
		}
	}

	return &QRMatrix{
		Version: chosen.version,
		Size:    n,
		Modules: bestGrid,
	}, nil
}

// RenderTerminal returns a compact Unicode half-block QR string with quiet zone.
func (q *QRMatrix) RenderTerminal() string {
	const quiet = 2
	total := q.Size + quiet*2
	isDark := func(r, c int) bool {
		rr, cc := r-quiet, c-quiet
		if rr < 0 || cc < 0 || rr >= q.Size || cc >= q.Size {
			return false
		}
		return q.Modules[rr][cc]
	}

	// Note: For dark terminal backgrounds, scanning phones need high contrast
	// (white background with dark modules -> inverted block polarity:
	// dark module = space on white bg, or render explicit ANSI white bg + black fg!).
	var sb strings.Builder
	for r := 0; r < total; r += 2 {
		sb.WriteString("\x1b[47;30m") // Bright white background, black foreground
		for c := 0; c < total; c++ {
			top := isDark(r, c)
			bot := false
			if r+1 < total {
				bot = isDark(r+1, c)
			}
			switch {
			case top && bot:
				sb.WriteRune('█')
			case top && !bot:
				sb.WriteRune('▀')
			case !top && bot:
				sb.WriteRune('▄')
			default:
				sb.WriteRune(' ')
			}
		}
		sb.WriteString("\x1b[0m\n")
	}
	return sb.String()
}

// RenderSVG produces a crisp standalone SVG QR image for the web UI.
func (q *QRMatrix) RenderSVG(scale int) string {
	if scale <= 0 {
		scale = 6
	}
	const quiet = 2
	dim := (q.Size + quiet*2) * scale
	var paths strings.Builder
	for r := 0; r < q.Size; r++ {
		for c := 0; c < q.Size; c++ {
			if q.Modules[r][c] {
				fmt.Fprintf(&paths, "M%d,%dh%dv%dh-%dz", (c+quiet)*scale, (r+quiet)*scale, scale, scale, scale)
			}
		}
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" shape-rendering="crispEdges"><rect width="100%%" height="100%%" fill="#ffffff"/><path d="%s" fill="#0f172a"/></svg>`, dim, dim, paths.String())
}

func makeGrid(n int) [][]bool {
	g := make([][]bool, n)
	for i := range g {
		g[i] = make([]bool, n)
	}
	return g
}

func cloneGrid(src [][]bool) [][]bool {
	dst := make([][]bool, len(src))
	for i := range src {
		dst[i] = append([]bool(nil), src[i]...)
	}
	return dst
}

func placeFinder(g, fn [][]bool, r0, c0 int) {
	for dr := 0; dr < 7; dr++ {
		for dc := 0; dc < 7; dc++ {
			border := dr == 0 || dr == 6 || dc == 0 || dc == 6
			center := dr >= 2 && dr <= 4 && dc >= 2 && dc <= 4
			g[r0+dr][c0+dc] = border || center
			fn[r0+dr][c0+dc] = true
		}
	}
}

func placeSeparators(g, fn [][]bool, n int) {
	for i := 0; i < 8; i++ {
		// Top-left
		setFn(g, fn, 7, i, false)
		setFn(g, fn, i, 7, false)
		// Top-right
		setFn(g, fn, 7, n-1-i, false)
		setFn(g, fn, i, n-8, false)
		// Bottom-left
		setFn(g, fn, n-8, i, false)
		setFn(g, fn, n-1-i, 7, false)
	}
}

func placeAlignment(g, fn [][]bool, cr, cc int) {
	for dr := -2; dr <= 2; dr++ {
		for dc := -2; dc <= 2; dc++ {
			dark := dr == -2 || dr == 2 || dc == -2 || dc == 2 || (dr == 0 && dc == 0)
			setFn(g, fn, cr+dr, cc+dc, dark)
		}
	}
}

func placeTiming(g, fn [][]bool, n int) {
	for i := 8; i < n-8; i++ {
		dark := (i % 2) == 0
		if !fn[6][i] {
			setFn(g, fn, 6, i, dark)
		}
		if !fn[i][6] {
			setFn(g, fn, i, 6, dark)
		}
	}
}

func setFn(g, fn [][]bool, r, c int, dark bool) {
	g[r][c] = dark
	fn[r][c] = true
}

func reserveFormatBits(fn [][]bool, n int) {
	for i := 0; i < 9; i++ {
		if i != 6 {
			fn[8][i] = true
			fn[i][8] = true
		}
	}
	for i := 0; i < 8; i++ {
		fn[8][n-1-i] = true
		if i < 7 {
			fn[n-1-i][8] = true
		}
	}
}

func placeDataBits(g, fn [][]bool, n int, bits []bool) {
	idx := 0
	up := true
	for right := n - 1; right >= 1; right -= 2 {
		if right == 6 {
			right = 5 // Skip vertical timing column
		}
		for step := 0; step < n; step++ {
			r := n - 1 - step
			if !up {
				r = step
			}
			for dx := 0; dx < 2; dx++ {
				c := right - dx
				if !fn[r][c] {
					if idx < len(bits) {
						g[r][c] = bits[idx]
						idx++
					}
				}
			}
		}
		up = !up
	}
}

func applyMask(g, fn [][]bool, n, mask int) {
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if fn[r][c] {
				continue
			}
			var inv bool
			switch mask {
			case 0:
				inv = (r+c)%2 == 0
			case 1:
				inv = r%2 == 0
			case 2:
				inv = c%3 == 0
			case 3:
				inv = (r+c)%3 == 0
			case 4:
				inv = (r/2+c/3)%2 == 0
			case 5:
				inv = (r*c)%2+(r*c)%3 == 0
			case 6:
				inv = ((r*c)%2+(r*c)%3)%2 == 0
			case 7:
				inv = ((r+c)%2+(r*c)%3)%2 == 0
			}
			if inv {
				g[r][c] = !g[r][c]
			}
		}
	}
}

func placeFormatInfo(g [][]bool, n, mask int) {
	// EC Level L = 01 (bits: 01xxx)
	data := (0b01 << 3) | (mask & 0x7)
	rem := data << 10
	const gen = 0b10100110111
	for i := 14; i >= 10; i-- {
		if (rem & (1 << i)) != 0 {
			rem ^= gen << (i - 10)
		}
	}
	fmtBits := ((data << 10) | rem) ^ 0b101010000010010

	bit := func(i int) bool {
		return ((fmtBits >> i) & 1) != 0
	}

	// Around top-left finder: bit 0 (LSB) at (8,0) through bit 7 at (8,8),
	// then bit 8 at (7,8) through bit 14 (MSB) at (0,8).
	tlCols := []int{0, 1, 2, 3, 4, 5, 7, 8}
	for i, c := range tlCols {
		g[8][c] = bit(i)
	}
	tlRows := []int{7, 5, 4, 3, 2, 1, 0}
	for i, r := range tlRows {
		g[r][8] = bit(8 + i)
	}

	// Copy 2: bottom-left gets bit 14 at (n-1,8) down to bit 8 at (n-7,8);
	// top-right gets bit 7 at (8,n-8) across to bit 0 at (8,n-1).
	for i := 0; i < 7; i++ {
		g[n-1-i][8] = bit(14 - i)
	}
	for i := 0; i < 8; i++ {
		g[8][n-8+i] = bit(7 - i)
	}
}

func penaltyScore(g [][]bool, n int) int {
	score := 0
	// Rule 1: 5+ consecutive same-color modules in rows and columns
	for r := 0; r < n; r++ {
		run := 1
		for c := 1; c < n; c++ {
			if g[r][c] == g[r][c-1] {
				run++
				if run == 5 {
					score += 3
				} else if run > 5 {
					score++
				}
			} else {
				run = 1
			}
		}
	}
	for c := 0; c < n; c++ {
		run := 1
		for r := 1; r < n; r++ {
			if g[r][c] == g[r-1][c] {
				run++
				if run == 5 {
					score += 3
				} else if run > 5 {
					score++
				}
			} else {
				run = 1
			}
		}
	}
	// Rule 2: 2x2 blocks
	for r := 0; r < n-1; r++ {
		for c := 0; c < n-1; c++ {
			v := g[r][c]
			if g[r][c+1] == v && g[r+1][c] == v && g[r+1][c+1] == v {
				score += 3
			}
		}
	}
	// Rule 4: dark ratio deviation from 50%
	dark := 0
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if g[r][c] {
				dark++
			}
		}
	}
	pct := (dark * 100) / (n * n)
	diff := pct - 50
	if diff < 0 {
		diff = -diff
	}
	score += (diff / 5) * 10
	return score
}

// GF(256) arithmetic for QR Reed-Solomon (primitive polynomial 0x11D).
var gfExp [512]byte
var gfLog [256]byte

func init() {
	x := 1
	for i := 0; i < 255; i++ {
		gfExp[i] = byte(x)
		gfLog[x] = byte(i)
		x <<= 1
		if x >= 256 {
			x ^= 0x11D
		}
	}
	for i := 255; i < 512; i++ {
		gfExp[i] = gfExp[i-255]
	}
}

func gfMul(a, b byte) byte {
	if a == 0 || b == 0 {
		return 0
	}
	return gfExp[int(gfLog[a])+int(gfLog[b])]
}

func rsGenerator(ecCount int) []byte {
	poly := []byte{1}
	for i := 0; i < ecCount; i++ {
		factor := []byte{1, gfExp[i]}
		next := make([]byte, len(poly)+1)
		for p := range poly {
			for q := range factor {
				next[p+q] ^= gfMul(poly[p], factor[q])
			}
		}
		poly = next
	}
	return poly
}

func rsRemainder(data []byte, ecCount int) []byte {
	gen := rsGenerator(ecCount)
	rem := make([]byte, len(data)+ecCount)
	copy(rem, data)
	for i := 0; i < len(data); i++ {
		coef := rem[i]
		if coef != 0 {
			for j := 0; j < len(gen); j++ {
				rem[i+j] ^= gfMul(gen[j], coef)
			}
		}
	}
	return rem[len(data):]
}
