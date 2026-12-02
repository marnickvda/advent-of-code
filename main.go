package main

import (
	"flag"
	"log"
	"time"

	aoc2023 "github.com/marnickvda/aoc/2023"
	aoc2024 "github.com/marnickvda/aoc/2024"
	aoc2025 "github.com/marnickvda/aoc/2025"
	aoc2026 "github.com/marnickvda/aoc/2026"
	"github.com/marnickvda/aoc/internal/aoc"
)

var years = map[int]map[int]aoc.Challenge{
	2023: aoc2023.Challenges,
	2024: aoc2024.Challenges,
	2025: aoc2025.Challenges,
	2026: aoc2026.Challenges,
}

func main() {
	year := flag.Int("year", time.Now().Year(), "Challenge year to execute")
	day := flag.Int("day", 0, "Challenge day to execute")
	part := flag.Int("part", 1, "Part of the challenge to execute")
	flag.Parse()

	if *part != 1 && *part != 2 {
		log.Fatalln("-part flag must be 1 or 2")
	}

	c, ok := years[*year][*day]
	if !ok {
		log.Fatalf("No challenge for year %d day %d, did you forget to add it?", *year, *day)
	}

	in, err := aoc.ReadInput(*year, *day)
	if err != nil {
		log.Fatal(err)
	}

	solve := c.SolvePartOne
	if *part == 2 {
		solve = c.SolvePartTwo
	}

	start := time.Now()
	ans, err := solve(in)
	elapsed := time.Since(start)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Solution to %d day %d part %d is '%d' (in %s)", *year, *day, *part, ans, elapsed)
}
