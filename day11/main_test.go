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
		{"example", `
acc = acc + 48 if acc < 460
acc = 1538 - acc
acc = 2109 - acc if acc > 1055
acc = acc + 513
acc = acc + -8 if acc > 1554
acc = 3937 - acc
acc = 4773 - acc if acc > 2385
acc = acc + 1 if acc > 2380
acc = 4765 - acc if acc < 2382
acc = acc + -1 if acc < 2384
acc = 4769 - acc if acc < 2385
acc = acc + -359
`, 3545},
		// {"single line", "abc", 0},
		// {"edge case", `
		// ...
		// `, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part1(parseInstructions(tidy(tt.input))); got != tt.want {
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
		{"example", example, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part2(parseInstructions(tidy(tt.input))); got != tt.want {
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
	input := benchInput(b)
	for b.Loop() {
		part1(parseInstructions(input))
	}
}

func BenchmarkPart2(b *testing.B) {
	input := benchInput(b)
	for b.Loop() {
		part2(parseInstructions(input))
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
