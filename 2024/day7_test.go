package aoc2024

import (
	"testing"
)

func TestDaySevenPartOne(t *testing.T) {
	input := `190: 10 19
3267: 81 40 27
83: 17 5
156: 15 6
7290: 6 8 6 15
161011: 16 10 13
192: 17 8 14
21037: 9 7 18 13
292: 11 6 16 20`

	ans, _ := DaySeven{}.SolvePartOne(input)

	if ans != 3749 {
		t.Errorf("Expected 3749, got %d", ans)
	}
}

func TestDaySevenPartTwo(t *testing.T) {
	input := `190: 10 19
3267: 81 40 27
83: 17 5
156: 15 6
7290: 6 8 6 15
161011: 16 10 13
192: 17 8 14
21037: 9 7 18 13
292: 11 6 16 20`

	ans, _ := DaySeven{}.SolvePartTwo(input)

	if ans != 11387 {
		t.Errorf("Expected 11387, got %d", ans)
	}

}
