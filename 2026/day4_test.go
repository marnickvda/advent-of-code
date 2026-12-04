package aoc2026

import "testing"

const dayFourExample = `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???
`

func TestDayFourPartOne(t *testing.T) {
	tests := []struct {
		name     string
		barcodes string
		want     int
	}{
		{"repeating pattern cut off mid-cycle", "rgbrgbrgbr", 3},
		{"unknown color picked freely", "?rv", 2},
		{"unknowns between sparse known colors", "o??v???y", 5},
		{"unknowns around a repeating pair", "??bg?v??", 4},
		{"single known color", "??b?????", 1},
		{"fully illegible", "???", 1},
		{"single color", "r", 1},
		{"same color repeated", "rrrr", 1},
		{"no repetition", "roygbv", 6},
		{"unknowns can't bridge conflicting colors", "r?g?r", 3},
		{"example", dayFourExample, 16},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DayFour{}.SolvePartOne(tt.barcodes)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("SolvePartOne() = %d, want %d", got, tt.want)
			}
		})
	}
}
