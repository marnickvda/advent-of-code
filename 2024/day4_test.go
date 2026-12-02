package aoc2024

import (
	"testing"
)

func TestDayFourPartOne(t *testing.T) {
	data := `MMMSXXMASM
MSAMXMSMSA
AMXSXMAAMM
MSAMASMSMX
XMASAMXAMM
XXAMMXXAMA
SMSMSASXSS
SAXAMASAAA
MAMMMXMMMM
MXMXAXMASX`

	input := data

	ans, err := DayFour{}.SolvePartOne(input)

	if err != nil {
		t.Fatal(err)
	}

	if ans != 18 {
		t.Errorf("Expected 18, got '%d'", ans)
	}
}
