package bitwise

// TODO: load predefined patterns into the engine
import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"sort"
)

type cell struct {
	PosX int `json:"x"`
	PosY int `json:"y"`
}

type config struct {
	Patterns map[string][]cell `json:"patterns"`
}

type bitIndexedPatterns struct {
	keys []string
	sets map[string][]uint64
}

func (bip *bitIndexedPatterns) Len() int {
	return len(bip.keys)
}

func (bip *bitIndexedPatterns) Get(i int) (string, []uint64) {
	cyclicIdx := i % len(bip.keys)
	patternName := bip.keys[cyclicIdx]
	return patternName, bip.sets[patternName]
}

func (c *config) centerPattern(pattern []cell, x, y, w, h int) []cell {
	if len(pattern) == 0 {
		return pattern
	}

	patternWidth, patternHeight, minX, minY, _, _ :=
		c.calcPatternDimesions(pattern)

	offsetX := x + (w-patternWidth)/2
	offsetY := y + (h-patternHeight)/2

	var centeredPattern []cell

	for _, p := range pattern {
		centeredPattern = append(centeredPattern, cell{
			PosX: offsetX + (p.PosX - minX),
			PosY: offsetY + (p.PosY - minY),
		})
	}

	return centeredPattern
}

func (c *config) calcPatternDimesions(p []cell) (
	int, int, int, int, int, int) {
	minX := math.MaxInt
	minY := math.MaxInt
	maxX := math.MinInt
	maxY := math.MinInt

	for _, cell := range p {
		minX = min(minX, cell.PosX)
		minY = min(minY, cell.PosY)
		maxX = max(maxX, cell.PosX)
		maxY = max(maxY, cell.PosY)
	}

	patternWidth := maxX - minX + 1
	patternHeight := maxY - minY + 1

	return patternWidth, patternHeight, minX, minY, maxX, maxY
}

func (c *config) loadPatterns(width, height int) *bitIndexedPatterns {
	sets := make(map[string][]uint64, len(c.Patterns))
	size := width * height
	for name, cells := range c.Patterns {
		centeredCells := c.centerPattern(cells, 0, 0, width, height)
		set := make([]uint64, (size+63)/64)
		for _, c := range centeredCells {
			index := c.PosY*width + c.PosX
			word := index / 64
			if word >= len(set) { // word out of bound
				continue
			}
			bit := uint64(index % 64)
			mask := uint64(1) << bit // shift left
			set[word] |= mask        //  OR
		}
		sets[name] = set
	}

	keys := make([]string, 0, len(sets))
	for k := range sets {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	return &bitIndexedPatterns{keys: keys, sets: sets}
}

func loadConfig() config {
	file, err := os.Open("./config.json")
	if err != nil {
		log.Fatalf("failed to open file: %v", err)
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	var conf config
	if err := decoder.Decode(&conf); err != nil {
		if err == io.EOF {
			fmt.Println("finished decoding config file")
		} else {
			log.Fatalf("failed to open file: %v", err)
		}
	}
	return conf
}
