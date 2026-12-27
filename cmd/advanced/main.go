package main

import (
	"flag"
	"fmt"
	"os"

	bit "go-game-of-life/internal/bitwise"
	coo "go-game-of-life/internal/coordinates"
	lin "go-game-of-life/internal/linear"
)

func main() {
	engineType := flag.String(
		"engine", "default", "Engine: default or linear or bitwise")
	flag.Parse()

	switch *engineType {
	case "default":
		coo.Start()
	case "linear":
		lin.Start()
	case "bitwise":
		bit.Start()
	default:
		fmt.Fprintln(os.Stderr, "unknown engine:", *engineType)
		os.Exit(1)
	}
}
