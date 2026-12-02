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
