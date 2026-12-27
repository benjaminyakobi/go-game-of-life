package bitwise

import "slices"

type grid struct {
	width              int
	height             int
	gen                int
	grid               []uint64
	predefinedPatterns *bitIndexedPatterns
}

type Engine interface {
	createIndex(x, y int) (int, uint64)
	revertIndex(wordIndex int, bit uint64) (int, int)
	setOne(x, y int)
	setZero(x, y int)
	setPredefinedPattern(idx int) (string, []uint64)
	data() []uint64
	nextGen() []uint64
}

func newEngine(cfg config, w, h int) (Engine, error) {
	size := w * h
	return &grid{
		width:              w,
		height:             h,
		gen:                0,
		grid:               make([]uint64, (size+63)/64),
		predefinedPatterns: cfg.loadPatterns(w, h),
	}, nil
}

func (g *grid) createIndex(x, y int) (int, uint64) {
	index := y*g.width + x

	word := index / 64
	bit := uint64(index % 64)

	return word, bit
}

func (g *grid) revertIndex(wordIndex int, bit uint64) (int, int) {
	index := wordIndex*64 + int(bit)

	y := index / g.width
	x := index % g.width

	return x, y
}

func (g *grid) setOne(x, y int) {
	word, bit := g.createIndex(x, y)
	mask := uint64(1) << bit // shift left
	g.grid[word] |= mask     //  OR
}

func (g *grid) setZero(x, y int) {
	word, bit := g.createIndex(x, y)
	mask := uint64(1) << bit // shift left
	g.grid[word] &^= mask    //  AND NOT (bit-clear)
}

func (g *grid) setPredefinedPattern(idx int) (string, []uint64) {
	bip := g.predefinedPatterns
	cyclicIndex := idx % len(bip.keys)
	patternName := bip.keys[cyclicIndex]
	g.grid = slices.Clone(bip.sets[patternName])
	return patternName, g.grid
}

func (g *grid) data() []uint64 {
	return g.grid
}

func (g *grid) newGrid() []uint64 {
	size := g.width * g.height
	return make([]uint64, (size+63)/64)
}

func (g *grid) isAlive(x, y int) bool {
	word, bit := g.createIndex(x, y)
	mask := uint64(1) << bit

	return g.grid[word]&mask != 0
}

func (g *grid) edgeMasks() [3][]uint64 {
	var masks [3][]uint64
	size := g.width * g.height
	for i := range masks {
		masks[i] = make([]uint64, (size+63)/64)
	}

	for i := range size {
		x := i % g.width
		word := i / 64
		bit := uint64(i % 64)
		mask := uint64(1) << bit

		// left column should be 0s to prevent vertical wrapping
		if x != 0 {
			masks[0][word] |= mask
		}

		// dx = 0
		masks[1][word] |= mask

		// right column should be 0s to prevent vertical wrapping
		if x != g.width-1 {
			masks[2][word] |= mask
		}
	}

	return masks
}

func (g *grid) shiftBits(src []uint64, shift int) []uint64 {
	dst := make([]uint64, len(src))

	if shift == 0 {
		copy(src, dst)
		return dst
	}

	// moving to higher index == shifting right
	if shift > 0 {
		wordShift := shift / 64
		bitShift := uint(shift % 64)

		for i, word := range src {
			j := i + wordShift
			if j >= len(dst) {
				break
			}
			dst[j] |= word << bitShift
			// move carry to next word
			if bitShift != 0 && j+1 < len(dst) {
				dst[j+1] |= word >> (64 - bitShift)
			}
		}
	}

	// moving to lower idnex == shifting left
	if shift < 0 {
		shift = -shift
		wordShift := shift / 64
		bitShift := uint(shift % 64)

		for i, word := range src {
			j := i - wordShift
			if j < 0 {
				continue
			}
			dst[j] |= word >> bitShift
			// move carry to previous word
			if bitShift != 0 && j-1 >= 0 {
				dst[j-1] |= word << uint(64-bitShift)
			}
		}
	}

	return dst
}

func (g *grid) addNeighbors(
	ones, twos, fours, eights *uint64,
	value uint64,
) {
	carry1 := *ones & value
	*ones ^= value

	carry2 := *twos & carry1
	*twos ^= carry1

	carry3 := *fours & carry2
	*fours ^= carry2

	*eights ^= carry3
}

func (g *grid) nextGen() []uint64 {
	next := make([]uint64, len(g.grid))

	ones := make([]uint64, len(g.grid))
	twos := make([]uint64, len(g.grid))
	fours := make([]uint64, len(g.grid))
	eights := make([]uint64, len(g.grid))

	edges := g.edgeMasks()

	// calc all eight neighbors
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}

			// align neighbor bits with their target cells
			indexOffset := dy*g.width + dx
			shifted := g.shiftBits(g.grid, indexOffset)

			// edges[0] // left column 0s -> dx=-1
			// edges[1] // vertical -> dx=0
			// edges[2] // right column 0s -> dx=1
			edge := edges[dx+1]

			for i, value := range shifted {
				// prevent horizontal row wrapping
				value &= edge[i]

				g.addNeighbors(
					&ones[i],
					&twos[i],
					&fours[i],
					&eights[i],
					value,
				)
			}
		}
	}

	// applying conway's game of life rules
	for i, alive := range g.grid {
		eq2 := ^ones[i] & twos[i] & ^fours[i] & ^eights[i]
		eq3 := ones[i] & twos[i] & ^fours[i] & ^eights[i]
		next[i] = eq3 | (alive & eq2)
	}

	g.grid = next

	return next
}
