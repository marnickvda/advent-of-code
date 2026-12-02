# Advent of Code

- 2022: Kotlin
- 2023: Golang
- 2024: Golang
- 2025: Golang
- 2026: Golang

## Go years

All Go years share one module. Run a day from the repo root; `-year` defaults to the current year:

```sh
go run . -day 1 -part 2
go run . -year 2025 -day 3
go test ./...
```

Put your puzzle input in `<year>/input/day<N>.txt` (gitignored).

To add a day: create `<year>/day<N>.go` implementing `aoc.Challenge` (use `aoc.Lines` / `aoc.Ints` to parse), add a test with the puzzle example, and register it in `<year>/challenges.go`. For a new year, also add the year's `Challenges` map to `main.go`.
