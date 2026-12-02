package aoc2025

import "testing"

var exampleInput = `..@@.@@@@.
@@@.@.@.@@
@@@@@.@.@@
@.@@@@..@.
@@.@@@@.@@
.@@@@@@@.@
.@.@.@.@@@
@.@@@.@@@@
.@@@@@@@@.
@.@.@@@.@.`

func TestDayFourPartOne(t *testing.T) {
	d := DayFour{}
	sol, err := d.SolvePartOne(exampleInput)
	if err != nil {
		t.Fatal(err)
	}

	if sol != 13 {
		t.Fatalf("SolvePartOne: expected %d, got %d", 13, sol)
	}
}

func TestDayFourPartTwo(t *testing.T) {
	d := DayFour{}
	sol, err := d.SolvePartTwo(exampleInput)
	if err != nil {
		t.Fatal(err)
	}

	if sol != 43 {
		t.Fatalf("SolvePartTwo: expected %d, got %d", 43, sol)
	}
}
