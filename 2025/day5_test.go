package aoc2025

import "testing"

var input = `3-5
10-14
16-20
12-18

1
5
8
11
17
32`

func TestDayFivePartTwo(t *testing.T) {
	d := DayFive{}
	sol, err := d.SolvePartTwo(input)
	if err != nil {
		t.Fatal(err)
	}

	if sol != 14 {
		t.Errorf("SolvePartTwo = %d; want 14", sol)
	}
}
