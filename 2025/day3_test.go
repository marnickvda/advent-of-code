package aoc2025

import "testing"

var lines = `987654321111111
811111111111119
234234234234278
818181911112111`

func TestDayThreePartOne(t *testing.T) {
	d := DayThree{}
	sol, err := d.SolvePartOne(lines)
	if err != nil {
		t.Fatal(err)
	}

	if sol != 357 {
		t.Fatalf("expected: %s, got: %d", "357", sol)
	}
}

func TestDayThreePartTwo(t *testing.T) {
	d := DayThree{}
	sol, err := d.SolvePartTwo(lines)
	if err != nil {
		t.Fatal(err)
	}

	if sol != 3121910778619 {
		t.Fatalf("expected: %s, got: %d", "3121910778619", sol)
	}
}

func TestDayThreePartTwoPt2(t *testing.T) {
	d := DayThree{}
	sol, err := d.SolvePartTwo(`23934332564372337559263534255825234943`)
	if err != nil {
		t.Fatal(err)
	}
	if sol != 996825234943 {
		t.Fatalf("expected: %s, got: %d", "996825234943", sol)
	}
}
