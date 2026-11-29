package bitwise

type grid struct {
	width int
	grid  []uint64
}

type Engine interface {
	createIndex(x, y int) (int, uint64)
}

func newEngine(w, h int) (Engine, error) {
	size := w * h
	return &grid{
		width: w,
		grid:  make([]uint64, (size+63)/64),
	}, nil
}

func (g *grid) createIndex(x, y int) (int, uint64) {
	index := y*g.width + x

	// word := index / g.width
	word := index / 64
	bit := uint64(index % 64)

	return word, bit
}
