package main

import (
	"aoc2026/aoc"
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

func part1(input string) int {
	// These are the waypoint colors, in order
	const colors = "roygbv"

	// Let's index them for lookup
	var colorIndex = make(map[byte]int)
	for i := range len(colors) {
		colorIndex[colors[i]] = i
	}

	// Let's make a 2D array of dists between the waypoint colors
	var dist [6][6]int
	for s := range 6 { // source, 0 to 6
		for d := range 6 { // destination, 0 to 6
			dist[s][d] = aoc.Mod(d-s-1, 6) + 1 // distance between the indexes, wrapped around using euclidian modulo
		}
	}

	// now, let's follow the input and calculate the distance
	sum := 0
	prev := 0 // We always start at a red waypoint, index 0
	for i := 0; i < len(input); i++ {
		c := colorIndex[input[i]] // let's just trust the input
		sum += dist[prev][c]
		prev = c
	}

	return sum
}

func part2(input string) int {
	// These are the waypoint colors, in order
	const colors = "roygbv"

	// Let's index them for lookup
	var colorIndex = make(map[byte]int)
	for i := range len(colors) {
		colorIndex[colors[i]] = i
	}

	// get the count of each waypoint in the input
	var counts [6]int
	for i := range len(input) {
		c := colorIndex[input[i]] // trust the input
		counts[c]++
	}

	// generate the longest path, starting with all the 'r', and then going
	// "backwards" to always find the longest next step
	sum := 0
	prev := 0
	for i := range 6 {
		r := aoc.Mod(6-i, 6) // 0, 5, 4, 3, 2, 1

		// none of these waypoints available? then skip to next
		if counts[r] == 0 {
			continue
		}

		// at least one of these, so let's step here and count
		dist := aoc.Mod(r-prev-1, 6) + 1
		sum += dist
		counts[r]--

		// are there more of the same type available, step to them for length 6
		sum += 6 * counts[r]

		prev = r
	}

	return sum
}
