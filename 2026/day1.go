package main

import (
	"log"
	"maps"
	"slices"
)

func solveDayOne(input []int) {
	type entry struct {
		id    int
		count int
	}
	counts := make(map[int]entry)

	for _, n := range input {
		item := counts[n]
		item.id = n
		item.count++
		counts[n] = item
	}

	items := maps.Values(counts)
	sorted := slices.SortedFunc(items, func(a entry, b entry) int {
		if a.count > b.count {
			return -1
		} else if a.count < b.count {
			return 1
		}
		return 0
	})

	log.Printf("day one, part one: %d\n", sorted[0].id*sorted[1].id*sorted[2].id)
	log.Printf("day one, part two: %d\n", sorted[len(sorted)-1].id*sorted[len(sorted)-2].id*sorted[len(sorted)-3].id)
}
