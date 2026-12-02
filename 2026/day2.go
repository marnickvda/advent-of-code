package main

import (
	"log"
)

func solveDayTwo(in string) {
	// red (r), orange (o), yellow (y), green (g), blue (b), and violet (v)
	// roygbv repeated
	// travel to the next of that color
	// roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv

	index := func(color rune) int {
		switch color {
		case 'r':
			return 0
		case 'o':
			return 1
		case 'y':
			return 2
		case 'g':
			return 3
		case 'b':
			return 4
		case 'v':
			return 5
		}

		return -1
	}

	calcDiff := func(cur, target int) int {
		if cur == target {
			return 6
		} else if cur < target {
			return target - cur
		} else {
			return 6 - cur + target
		}
	}

	curI := 0
	distance := 0
	for _, a := range in {
		target := index(a)

		diff := calcDiff(curI, target)

		// log.Printf("curI: %d, targetI: %d, total diff: %d", curI, target, diff)
		distance += diff
		curI = target
	}

	log.Printf("day two, part one: %d", distance)

	// Part 2

	// every starting point has a ranking
	ranking := make(map[int][]int)
	ranking[0] = []int{0, 5, 4, 3, 2, 1}
	ranking[1] = []int{1, 0, 5, 4, 3, 2}
	ranking[2] = []int{2, 1, 0, 5, 4, 3}
	ranking[3] = []int{3, 2, 1, 0, 5, 4}
	ranking[4] = []int{4, 3, 2, 1, 0, 5}
	ranking[5] = []int{5, 4, 3, 2, 1, 0}

	counts := make([]int, 6)
	for _, c := range in {
		counts[index(c)]++
	}

	// starting point
	distance = 0
	cursor := 0

	for range len(in) {
		for z := range 5 {
			// are there still optimal ranks left?
			optimal := ranking[cursor][z]

			if counts[optimal] > 0 {
				// update counts
				counts[optimal]--

				// add to distance
				distance += calcDiff(cursor, optimal)

				// set cursor to new location
				cursor = optimal

				// go to next rune
				break
			}
		}
	}

	log.Printf("day two, part two: %d", distance)
}
