package aoc2025

import "testing"

var sixInput = `123 328  51 64 
 45 64  387 23 
  6 98  215 314
*   +   *   +  `

func TestDaySixPartTwo(t *testing.T) {
	d := DaySix{ValueRows: 3}
	sol, err := d.SolvePartTwo(sixInput)
	if err != nil {
		t.Fatal(err)
	}

	if sol != 3263827 {
		t.Errorf("SolvePartTwo = %d; want 3263827", sol)
	}
}
