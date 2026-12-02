package aoc2026

import (
	"maps"
	"slices"

	"github.com/marnickvda/aoc/internal/aoc"
)

type DayOne struct{}

type entry struct {
	id    int
	count int
}

func (DayOne) SolvePartOne(in string) (int, error) {
	input, err := aoc.Ints(in)
	if err != nil {
		return 0, err
	}
	sorted := sortByCount(input)

	return sorted[0].id * sorted[1].id * sorted[2].id, nil
}

func (DayOne) SolvePartTwo(in string) (int, error) {
	input, err := aoc.Ints(in)
	if err != nil {
		return 0, err
	}
	sorted := sortByCount(input)

	return sorted[len(sorted)-1].id * sorted[len(sorted)-2].id * sorted[len(sorted)-3].id, nil
}

func sortByCount(input []int) []entry {
	counts := make(map[int]entry)

	for _, n := range input {
		item := counts[n]
		item.id = n
		item.count++
		counts[n] = item
	}

	items := maps.Values(counts)
	return slices.SortedFunc(items, func(a entry, b entry) int {
		if a.count > b.count {
			return -1
		} else if a.count < b.count {
			return 1
		}
		return 0
	})
}
