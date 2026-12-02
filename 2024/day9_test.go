package aoc2024

import "testing"

func TestDayNinePartOne(t *testing.T) {
	line := `2333133121414131402`

	ans, _ := DayNine{}.SolvePartOne(line)

	if ans != 1928 {
		t.Errorf("Expected 1928, got %d", ans)
	}
}

func TestDayNinePartTwo(t *testing.T) {
	line := `2333133121414131402`

	ans, _ := DayNine{}.SolvePartTwo(line)

	if ans != 2858 {
		t.Errorf("Expected 2858, got %d", ans)
	}
}
