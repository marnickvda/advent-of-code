package input

import (
	"embed"
	"fmt"
	"log"
	"strconv"
	"strings"
)

//go:embed *.txt
var InputFiles embed.FS

func ReadInput(day int) ([]string, error) {
	filename := fmt.Sprintf("day%d.txt", day)

	log.Printf("Loading in input from file '%s'\n", filename)
	data, err := InputFiles.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(data), "\n")

	if len(lines[len(lines)-1]) == 0 {
		lines = lines[:len(lines)-1]
	}

	log.Printf("Succesfully loaded %d lines!", len(lines))

	return lines, err
}

func strToIntSlice(lines []string) (integers []int, err error) {
	integers = make([]int, len(lines))
	for i, line := range lines {
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, err
		}
		integers[i] = n
	}
	return integers, nil
}

func ReadInputAsInts(day int) ([]int, error) {
	lines, err := ReadInput(day)
	if err != nil {
		return nil, err
	}
	return strToIntSlice(lines)
}
