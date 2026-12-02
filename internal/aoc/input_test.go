package aoc

import (
	"slices"
	"testing"
)

func TestLines(t *testing.T) {
	tests := map[string]struct {
		in   string
		want []string
	}{
		"drops one trailing newline": {in: "a\nb\n", want: []string{"a", "b"}},
		"without trailing newline":   {in: "a\nb", want: []string{"a", "b"}},
		"keeps inner empty lines":    {in: "a\n\nb\n", want: []string{"a", "", "b"}},
		"single line":                {in: "roygbv\n", want: []string{"roygbv"}},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := Lines(tt.in); !slices.Equal(got, tt.want) {
				t.Errorf("Lines(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestInts(t *testing.T) {
	got, err := Ints("57\n55\n76\n")
	if err != nil {
		t.Fatal(err)
	}
	if want := []int{57, 55, 76}; !slices.Equal(got, want) {
		t.Errorf("Ints() = %v, want %v", got, want)
	}

	if _, err := Ints("57\nabc\n"); err == nil {
		t.Error("Ints() with a non-number line: want error, got nil")
	}
}
