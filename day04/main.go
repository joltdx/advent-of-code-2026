package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	// Input file from the command line, defaulting to input.txt
	path := "input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	input, err := readInput(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	start := time.Now()
	fmt.Println("Part 1:", part1(input), time.Since(start))

	start = time.Now()
	fmt.Println("Part 2:", part2(input), time.Since(start))
}

// readInput reads the whole file and strips the trailing newline(s).
func readInput(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(data), "\r\n"), nil
}

func feasible(line string, d int) bool {
	sequence := make([]byte, d)

	for i := 0; i < len(line); i++ {
		c := line[i]

		//for i, c := range line {
		// free character, or matchin position?
		if c == '?' || c == sequence[i%d] {
			continue // we're good
		}

		// need a specific character here, position free?
		if sequence[i%d] == 0 {
			sequence[i%d] = c // free, lock it
			continue          // we're good
		}

		// no more valid ways left
		return false
	}

	// if we're here, we're all good
	return true
}

func part1(input string) int {
	// find the shortest recurring sequence for each line of the input
	sum := 0

	lines := strings.SplitSeq(input, "\n")

	for code := range lines {
		for seqLen := 1; seqLen <= len(code); seqLen++ {
			if feasible(code, seqLen) {
				sum += seqLen
				break
			}
		}
	}

	return sum
}

func part2(input string) int {
	// wiw, not the barcode is actually all of the lines, same problem though so same solution
	lines := strings.Split(input, "\n")
	barcode := strings.Join(lines, "")

	for seqLen := 1; seqLen <= len(barcode); seqLen++ {
		if feasible(barcode, seqLen) {
			return seqLen
		}
	}

	return 0
}
