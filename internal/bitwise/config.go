package bitwise

// TODO: load predefined patterns into the engine
import (
	"encoding/json"
	"fmt"
	"io"
	"log"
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

// func (c *config) loadPatterns(width, height int) *bitIndexedPatterns {
// TODO: implement
// }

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
