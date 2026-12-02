package aoc2026

import "testing"

func TestDayTwoPartOne(t *testing.T) {
	tests := map[string]int{
		"obbvb":  16,
		"roygbv": 11,
		"vbgyor": 30,
		"vvvvvv": 35,
	}

	for program, want := range tests {
		t.Run(program, func(t *testing.T) {
			got, err := DayTwo{}.SolvePartOne(program)
			if err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Errorf("SolvePartOne(%q) = %d, want %d", program, got, want)
			}
		})
	}
}

func TestDayTwoPartTwo(t *testing.T) {
	tests := map[string]int{
		"rybryb":             32,
		"vrvbvg":             33,
		"groovyyoyo":         55,
		"roygbvroygbvroygbv": 103,
	}

	for program, want := range tests {
		t.Run(program, func(t *testing.T) {
			got, err := DayTwo{}.SolvePartTwo(program)
			if err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Errorf("SolvePartTwo(%q) = %d, want %d", program, got, want)
			}
		})
	}
}
