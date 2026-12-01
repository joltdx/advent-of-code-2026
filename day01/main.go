package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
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
func readInput(path string) ([]int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	input := strings.TrimRight(string(data), "\r\n")

	return parseInts(input)
}

// parseInts returns a slice of ints from the input string
func parseInts(input string) ([]int, error) {
	// get a slice of lines from the input string
	lines := strings.Split(input, "\n")

	// declare a slice of ints already with the expected capacity
	ints := make([]int, 0, len(lines))

	// iterate over the slice of lines
	for _, line := range lines {
		// convert string to int
		num, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("parsing %q: %w", line, err)
		}
		// append the converted int to the slice (need to reassign ints here)
		ints = append(ints, num)
	}

	return ints, nil
}

// multiply the three most common ids
func part1(input []int) int64 {
	// count the number of times each id occurs, in a map
	counts := make(map[int]int)
	for _, n := range input {
		counts[n]++
	}

	// collect the found ids into a slice
	ids := slices.Collect(maps.Keys(counts))

	// sort the slice of ids by value in the map, descending
	slices.SortFunc(ids, func(a, b int) int {
		return cmp.Compare(counts[b], counts[a])
	})

	// top three ids
	top := ids[:3]
	var sum int64 = 1
	for _, id := range top {
		sum *= int64(id)
	}
	return sum
}

func part2(input []int) int64 {
	// count the number of times each id occurs, in a map
	counts := make(map[int]int)
	for _, n := range input {
		counts[n]++
	}

	// collect the found ids into a slice
	ids := slices.Collect(maps.Keys(counts))

	// sort the slice of ids by value in the map, ascending order
	slices.SortFunc(ids, func(a, b int) int {
		return cmp.Compare(counts[a], counts[b])
	})

	// top three ids (which are now the least common ones)
	top := ids[:3]
	var sum int64 = 1
	for _, id := range top {
		sum *= int64(id)
	}
	return sum
}
