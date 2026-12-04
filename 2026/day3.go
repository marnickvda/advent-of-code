package aoc2026

import (
	"github.com/marnickvda/aoc/internal/aoc"
)

type DayThree struct{}

type point struct {
	x, y int
}

type squareSolver struct {
	grid         [][]string
	x1Max, y1Max int
	x2Max, y2Max int
}

func newSquareSolver(grid [][]string) *squareSolver {
	return &squareSolver{
		grid:  grid,
		x1Max: len(grid[0]) - 1,
		y1Max: len(grid) - 1,
		x2Max: len(grid[0]),
		y2Max: len(grid),
	}
}

func (g *squareSolver) nextPoint(p *point) *point {
	if p.x+1 < g.x1Max {
		return &point{p.x + 1, p.y}
	} else if p.y+1 < g.y1Max {
		return &point{0, p.y + 1}
	}
	return nil
}

func (g *squareSolver) nextDiagonal(p *point) *point {
	if p.x+1 < g.x2Max && p.y+1 < g.y2Max {
		return &point{p.x + 1, p.y + 1}
	}
	return nil
}

// SolvePartOne takes p1 as starting point and traverses the grid diagonally and find places to draw squares.
// if a tree is found on p1 and diagonal p2, we can draw a square, and check if the other two corners are trees too.
// we do this check for all the bounds of the grid where we could draw full squares.
func (DayThree) SolvePartOne(in string) (int, error) {
	solver := newSquareSolver(aoc.Grid(in))
	grid := solver.grid

	p1 := &point{0, 0}
	count := 0

	for p1 != nil {
		// no tree -> next point.
		if grid[p1.y][p1.x] != "#" {
			p1 = solver.nextPoint(p1)
			continue
		}

		p2 := solver.nextDiagonal(p1)
		for p2 != nil {
			// square!
			if grid[p2.y][p2.x] == "#" && grid[p1.y][p2.x] == "#" && grid[p2.y][p1.x] == "#" {
				count++
			}
			p2 = solver.nextDiagonal(p2)
		}

		// next!
		p1 = solver.nextPoint(p1)
	}

	return count, nil
}

// SolvePartTwo uses the starting point p1, but becomes a walker (something I maybe should have already done in part 1)
func (DayThree) SolvePartTwo(in string) (int, error) {
	solver := newSquareSolver(aoc.Grid(in))
	grid := solver.grid

	p1 := &point{0, 0}
	count := 0

	for p1 != nil {
		// no tree -> next point.
		if grid[p1.y][p1.x] != "#" {
			p1 = solver.nextPoint(p1)
			continue
		}

		for padding := 1; p1.y+padding < solver.y2Max; padding++ {
			// even squares: 2x2, 4x4, etc. can only have straight squares.
			if p1.x+padding < solver.x2Max {
				isStraightSquare := grid[p1.y+padding][p1.x+padding] == "#" && grid[p1.y][p1.x+padding] == "#" && grid[p1.y+padding][p1.x] == "#"
				if isStraightSquare {
					count++
				}
			}

			for offset := 1; offset < padding; offset++ {
				bx, by := p1.x+padding-offset, p1.y+offset
				cx, cy := bx-offset, by+padding-offset
				dx, dy := cx-(padding-offset), cy-offset

				// check the bounds for the two trees that 'wrap around the corner' of the square
				if bx >= solver.x2Max || dx < 0 {
					continue
				}

				if grid[by][bx] == "#" && grid[cy][cx] == "#" && grid[dy][dx] == "#" {
					count++
				}
			}
		}

		// next!
		p1 = solver.nextPoint(p1)
	}

	return count, nil
}
