package aoc2025

import "testing"

func TestDayOnePartTwo(t *testing.T) {
	d := DayOne{c: 50}

	sol, err := d.SolvePartTwo(`L68
L30
R48
L5
R60
L55
L1
L99
R14
L82`)
	if err != nil {
		t.Fatal(err)
	}

	if sol != 6 {
		t.Error("expected 6, got: ", sol)
	}
}

func TestDayOnePartTwoPt2(t *testing.T) {
	d := DayOne{c: 50}

	sol, err := d.SolvePartTwo(`R1000`)
	if err != nil {
		t.Fatal(err)
	}

	if sol != 10 {
		t.Error("expected 10, got: ", sol)
	}
}
