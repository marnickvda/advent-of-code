package aoc

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func ReadInput(year, day int) (string, error) {
	data, err := os.ReadFile(filepath.Join(strconv.Itoa(year), "input", fmt.Sprintf("day%d.txt", day)))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func Lines(in string) []string {
	return strings.Split(strings.TrimSuffix(in, "\n"), "\n")
}

func Grid(in string) [][]string {
	lines := Lines(in)
	grid := make([][]string, len(lines))
	for i, line := range lines {
		grid[i] = strings.Split(line, "")
	}
	return grid
}

func GridFn[out any](in string, fn func(string) out) [][]out {
	lines := Lines(in)
	grid := make([][]out, len(lines))
	for i, line := range lines {
		cols := strings.Split(line, "")
		grid[i] = make([]out, len(cols))
		for j, col := range cols {
			grid[i][j] = fn(col)
		}
	}
	return grid
}

func Ints(in string) ([]int, error) {
	lines := Lines(in)
	ints := make([]int, len(lines))
	for i, line := range lines {
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		ints[i] = n
	}
	return ints, nil
}
