package aoc2025

import "github.com/marnickvda/aoc/internal/aoc"

var Challenges = map[int]aoc.Challenge{
	1: NewDayOne(),
	2: &DayTwo{},
	3: &DayThree{},
	4: &DayFour{},
	5: &DayFive{},
	6: &DaySix{
		ValueRows: 4,
	},
	7: &DaySeven{},
	8: &DayEight{
		MaxConnections: 1000,
	},
	9: &DayNine{},
}
