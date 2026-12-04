package aoc2026

import "testing"

type squareCase struct {
	name string
	grid string
	want int
}

func TestDayThreePartOne(t *testing.T) {
	tests := []squareCase{
		{"one square: corners", `#...#
.....
.....
.....
#...#`, 1},
		{"one square: offset", `.#..#
.....
.....
.#..#
.....`, 1},
		{"one square: small", `.....
.....
.##..
.##..
.....`, 1},
		{"one square: noisy", `#.###
.##.#
##.##
.#.#.
.##.#`, 1},
		{"two squares: nested", `#..#
.##.
.##.
#..#`, 2},
		{"two squares: shared corner", `#...#
.....
..#.#
.....
#.#.#`, 2},
		{"two squares: overlapping", `#...#..
.......
..#...#
.......
#...#..
.......
..#...#`, 2},
		{"two squares: separate", `.##..
.##.#
.....
#.##.
..##.`, 2},
		{"five squares", `#.#.#
.....
#.#.#
.....
#.#.#`, 5},
		{"thirty squares", `#####
#####
#####
#####
#####`, 30},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DayThree{}.SolvePartOne(tt.grid)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("SolvePartOne() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestDayThreePartTwo(t *testing.T) {
	tests := []squareCase{
		{"one square: corners", `#...#
.....
.....
.....
#...#`, 1},
		{"one square: tilted", `.#...
....#
.....
#....
...#.`, 1},
		{"one square: diamond", `..#..
.....
#...#
.....
..#..`, 1},
		{"one square: tilted wide", `....#..
.......
#......
.......
......#
.......
..#....`, 1},
		{"six squares: grid", `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`, 6},
		{"six squares: tilted grid", `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`, 6},
		{"five squares", `#.###
.##.#
##.##
.#.#.
.##.#`, 5},
		{"196 squares", `#######
#######
#######
#######
#######
#######
#######`, 196},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DayThree{}.SolvePartTwo(tt.grid)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("SolvePartTwo() = %d, want %d", got, tt.want)
			}
		})
	}
}
