package aoc

import "errors"

var ErrNotSolved = errors.New("not solved")

type Challenge interface {
	SolvePartOne(in string) (int, error)
	SolvePartTwo(in string) (int, error)
}
