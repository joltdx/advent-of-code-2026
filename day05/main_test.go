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
		{"example", `[9] [*9] [/2] [1->9] [oct] [bksp]`, 4268},
		// {"single line", "abc", 0},
		// {"edge case", `
		// ...
		// `, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part1(tidy(tt.input)); got != tt.want {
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
		{"example", `[9] [*9] [/2] [1->9] [oct] [bksp]`, 35332647},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part2(tidy(tt.input)); got != tt.want {
				t.Errorf("part2() = %d, want %d", got, tt.want)
			}
		})
	}
}

// TestButtonPress checks each button type against the worked examples from the
// puzzle text (the explanation comments in buttonPress).
func TestButtonPress(t *testing.T) {
	tests := []struct {
		name    string
		display int
		f       funct
		want    int
	}{
		// [A] appends A (replaces the value if it was 0).
		{"append onto 0", 0, funct{button: "append", a: 3}, 3},
		{"append again", 3, funct{button: "append", a: 3}, 33},
		// [*A] multiplies by A.
		{"multiply 0", 0, funct{button: "multiply", a: 11}, 0},
		{"multiply 123", 123, funct{button: "multiply", a: 11}, 1353},
		// [/A] divides by A, rounded down.
		{"divide 118", 118, funct{button: "divide", a: 7}, 16},
		{"divide again", 16, funct{button: "divide", a: 7}, 2},
		// [A->B] replaces all instances of A with B.
		{"replace 101", 101, funct{button: "replace", a: 1, b: 8}, 808},
		{"replace onto 0", 0, funct{button: "replace", a: 0, b: 8}, 8},
		// [oct] replaces the value with its octal representation's digits.
		{"oct 123", 123, funct{button: "oct"}, 173},
		{"oct again", 173, funct{button: "oct"}, 255},
		// [bksp] removes the rightmost digit (one-digit value becomes 0).
		{"bksp 26", 26, funct{button: "bksp"}, 2},
		{"bksp to 0", 2, funct{button: "bksp"}, 0},
		{"bksp stays 0", 0, funct{button: "bksp"}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := buttonPress(tt.display, tt.f); got != tt.want {
				t.Errorf("buttonPress(%d, %+v) = %d, want %d", tt.display, tt.f, got, tt.want)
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
		part1(input)
	}
}

func BenchmarkPart2(b *testing.B) {
	input := benchInput(b)
	for b.Loop() {
		part2(input)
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
