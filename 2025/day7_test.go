package aoc2025

import (
	"testing"
)

var tachyon = `.......S.......
...............
.......^.......
...............
......^.^......
...............
.....^.^.^.....
...............
....^.^...^....
...............
...^.^...^.^...
...............
..^...^.....^..
...............
.^.^.^.^.^...^.
...............`

func TestDaySevenPartOne(t *testing.T) {
	d := DaySeven{}
	sol, err := d.SolvePartOne(tachyon)
	if err != nil {
		t.Fatal(err)
	}

	if sol != 21 {
		t.Fatalf("expected 21, got: %d", sol)
	}
}

func TestDaySevenPartTwo(t *testing.T) {
	d := DaySeven{}
	sol, err := d.SolvePartTwo(tachyon)
	if err != nil {
		t.Fatal(err)
	}

	if sol != 40 {
		t.Fatalf("expected 40, got: %d", sol)
	}
}
