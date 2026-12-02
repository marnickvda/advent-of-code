package aoc2026

import (
	"testing"
)

const dayOneExample = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`

func TestDayOnePartOne(t *testing.T) {
	got, err := DayOne{}.SolvePartOne(dayOneExample)
	if err != nil {
		t.Fatal(err)
	}
	if got != 186276 {
		t.Errorf("SolvePartOne() = %d, want 186276", got)
	}
}

func TestDayOnePartTwo(t *testing.T) {
	got, err := DayOne{}.SolvePartTwo(dayOneExample)
	if err != nil {
		t.Fatal(err)
	}
	if got != 193050 {
		t.Errorf("SolvePartTwo() = %d, want 193050", got)
	}
}
