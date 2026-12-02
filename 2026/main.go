package main

import (
	"log"

	"github.com/marnickvda/aoc/2026/input"
)

func main() {
	in, err := input.ReadInput(2)
	if err != nil {
		log.Fatal(err)
		return
	}

	// solveDayOne(in)
	solveDayTwo(in[0])
}
