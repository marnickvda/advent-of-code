package aoc2024

import (
	"testing"
)

func TestDaySixPartTwo(t *testing.T) {
	t.Skip()

	input := `....#.....
.........#
..........
..#.......
.......#..
..........
.#..^.....
........#.
#.........
......#...`

	ans, _ := DaySix{}.SolvePartTwo(input)

	if ans != 6 {
		t.Errorf("Expected 6, got %d", ans)
	}
}
