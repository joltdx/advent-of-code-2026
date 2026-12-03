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

	mapData, size := parseInput(input)

	start := time.Now()
	fmt.Println("Part 1:", part1(mapData, size), time.Since(start))

	start = time.Now()
	fmt.Println("Part 2:", part2(mapData, size), time.Since(start))
}

// readInput reads the whole file and strips the trailing newline(s).
func readInput(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(data), "\r\n"), nil
}

func parseInput(input string) ([][]bool, int) {
	lines := strings.Split(input, "\n")

	size := len(lines) // yeah, let's just say we always have square input...

	// generate a size x size 2d array:
	mapData := make([][]bool, size)
	for y := range size {
		mapData[y] = make([]bool, size)
		for x := range size {
			mapData[y][x] = lines[y][x] == '#'
		}
	}
	return mapData, size
}

func part1(mapData [][]bool, size int) int {
	// finding squares in a 2d grid thingy
	sum := 0

	for y := range size {
		for x := range size {
			// tree here?
			if mapData[y][x] {
				maxSizeHere := min(size-x, size-y)
				for s := 1; s < maxSizeHere; s++ {
					// trees in the other s sized square corners?
					if mapData[y][x+s] && mapData[y+s][x] && mapData[y+s][x+s] {
						sum++
					}
				}
			}
		}

	}

	return sum
}

func part2(mapData [][]bool, size int) int {
	// finding rotated squares in a 2d grid thingy (and straight ones)
	sum := 0

	for y := range size - 1 {
		for x := range size - 1 {
			// tree here?
			if mapData[y][x] {
				maxSizeHere := min(size-x, size-y)
				// find a next clockwise corner, in a section to the right and below of this one
				// we can't go lower than we're already in from the left border due to rotation of future tree positions
				maxDy := x
				for dy := 0; dy <= maxDy; dy++ {
					// and we can't go wider than allows a next tree to be in bounds
					maxDx := min(maxSizeHere, size-y-dy)
					for dx := 1; dx < maxDx; dx++ {
						if mapData[y+dy][x+dx] {
							// oh, a clockwise next tree found. Do we have the two remaining ones also?
							if mapData[y+dy+dx][x+dx-dy] && mapData[y+dx][x-dy] {
								sum++
							}
						}
					}
				}
			}
		}
	}

	return sum
}
