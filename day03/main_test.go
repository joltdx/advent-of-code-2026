package main

import (
	"strings"
	"testing"
)

// Example input from the puzzle text. Backtick strings are raw: newlines and
// spaces are kept exactly, so don't indent the lines inside them.
const example = `
paste
example
here
`

// tidy removes the leading/trailing newlines that come from writing a raw
// string on its own lines, matching what readInput does with a file.
// Leading spaces on the first line are kept (some puzzles need them).
func tidy(s string) string {
	return strings.Trim(s, "\r\n")
}

func TestPart1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"one square 1", `
#...#
.....
.....
.....
#...#
`, 1},
		{"one square 2", `
.#..#
.....
.....
.#..#
.....
`, 1},
		{"one square 3", `
.....
.....
.##..
.##..
.....
`, 1},
		{"one square 4", `
#.###
.##.#
##.##
.#.#.
.##.#
`, 1},
		{"five squares", `
#.#.#
.....
#.#.#
.....
#.#.#
`, 5},
		{"30 squares", `
#####
#####
#####
#####
#####
`, 30},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mapData, size := parseInput(tidy(tt.input))
			if got := part1(mapData, size); got != tt.want {
				t.Errorf("part1() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"one square 1", `
#...#
.....
.....
.....
#...#
`, 1},
		{"one square 2", `
.#...
....#
.....
#....
...#.
`, 1},
		{"one square 3", `
..#..
.....
#...#
.....
..#..
`, 1},
		{"one square 4", `
....#..
.......
#......
.......
......#
.......
..#....
`, 1},
		{"six squares 1", `
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#
`, 6},
		{"six squares 2", `
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..
`, 6},
		{"five squares", `
#.###
.##.#
##.##
.#.#.
.##.#
`, 5},
		{"onehundredandninetysix squares", `
#######
#######
#######
#######
#######
#######
#######
`, 196},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mapData, size := parseInput(tidy(tt.input))
			if got := part2(mapData, size); got != tt.want {
				t.Errorf("part2() = %d, want %d", got, tt.want)
			}
		})
	}
}

// Benchmarks run against the real input.txt: go test -bench . -run '^$'
// (add -benchmem to also see allocations). Skipped if input.txt is missing or empty.
//
// If part1/part2 take parsed data instead of a string, parse once *before*
// the loop so only the solving is timed, e.g.:
//
//	data, err := parse(benchInput(b))
//	if err != nil {
//		b.Fatal(err)
//	}
//	for b.Loop() {
//		part1(data)
//	}
func BenchmarkPart1(b *testing.B) {
	mapData, size := parseInput(benchInput(b))
	for b.Loop() {
		part1(mapData, size)
	}
}

func BenchmarkPart2(b *testing.B) {
	mapData, size := parseInput(benchInput(b))
	for b.Loop() {
		part2(mapData, size)
	}
}

func benchInput(b *testing.B) string {
	b.Helper()
	input, err := readInput("input.txt")
	if err != nil {
		b.Skip("no input.txt:", err)
	}
	if input == "" {
		b.Skip("input.txt is empty")
	}
	return input
}

// Helper functions in main.go can be tested the same way, e.g.:
//
// func TestParseLine(t *testing.T) {
// 	got := parseLine("1,2,3")
// 	want := []int{1, 2, 3}
// 	if !slices.Equal(got, want) {
// 		t.Errorf("parseLine() = %v, want %v", got, want)
// 	}
// }
