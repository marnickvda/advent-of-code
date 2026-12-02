package aoc2024

import (
	"testing"
)

func TestDayTwelve(t *testing.T) {
	inputA := `RRRRIICCFF
RRRRIICCCF
VVRRRCCFFF
VVRCCCJFFF
VVVVCJJCFE
VVIVCCJJEE
VVIIICJJEE
MIIIIIJJEE
MIIISIJEEE
MMMISSJEEE`

	inputB := `AAAA
BBCD
BBCC
EEEC`

	inputC := `OOOOO
OXOXO
OOOOO
OXOXO
OOOOO`

	inputD := `EEEEE
EXXXX
EEEEE
EXXXX
EEEEE`

	inputE := `AAAAAA
AAABBA
AAABBA
ABBAAA
ABBAAA
AAAAAA`

	unit := DayTwelve{}

	tests := []struct {
		id  string
		in  string
		ans int
		fn  func(string) (int, error)
	}{
		{
			id:  "1.A",
			in:  inputA,
			ans: 1930,
			fn:  unit.SolvePartOne,
		},
		{
			id:  "1.B",
			in:  inputB,
			ans: 140,
			fn:  unit.SolvePartOne,
		},
		{
			id:  "1.C",
			in:  inputC,
			ans: 772,
			fn:  unit.SolvePartOne,
		},
		{
			id:  "2.A",
			in:  inputA,
			ans: 1206,
			fn:  unit.SolvePartTwo,
		},
		{
			id:  "2.B",
			in:  inputB,
			ans: 80,
			fn:  unit.SolvePartTwo,
		},
		{
			id:  "2.C",
			in:  inputC,
			ans: 436,
			fn:  unit.SolvePartTwo,
		},
		{
			id:  "2.D",
			in:  inputD,
			ans: 236,
			fn:  unit.SolvePartTwo,
		},
		{
			id:  "2.E",
			in:  inputE,
			ans: 368,
			fn:  unit.SolvePartTwo,
		},
	}

	for _, test := range tests {
		ans, err := test.fn(test.in)

		if err != nil {
			t.Error(err)
			continue
		}

		if ans != test.ans {
			t.Errorf("%s | Expected %d, got %d", test.id, test.ans, ans)
		}
	}
}
