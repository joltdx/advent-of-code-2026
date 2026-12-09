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

	layout := parseGridLayout(input)

	start := time.Now()
	fmt.Println("Part 1:", part1(layout), time.Since(start))

	start = time.Now()
	fmt.Println("Part 2:", part2(layout), time.Since(start))
}

// readInput reads the whole file and strips the trailing newline(s).
func readInput(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(data), "\r\n"), nil
}

type gridLayout struct {
	width  int
	height int
	grid   map[[2]int]byte
}

func parseGridLayout(input string) gridLayout {
	lines := strings.Split(input, "\n")
	height := len(lines)
	width := len(lines[0])

	layout := gridLayout{
		width:  width,
		height: height,
		grid:   make(map[[2]int]byte, width*height),
	}
	for y, line := range lines {
		for x, ch := range line {
			layout.grid[[2]int{x, y}] = byte(ch)
		}
	}
	return layout
}

func part1(layout gridLayout) int {
	// ok, let's just try to complete the grid thingy as far as possible...

	grid := layout.grid
	width := layout.width
	height := layout.height

	determineTile := func(x, y int) (byte, bool) {
		/*
			# is an obstruction; no traces can pass through this tile.
			. is a damaged trace. A trace clearly was supposed to be here, but you can't tell what shape it needs to be.
			| is a vertical trace. It connects to the tiles above and below it.
			- is a horizontal trace. It connects to its left and right.
			The last four types of tiles are all corner-shaped traces:
				F connects to the tile below it and the tile to the right.
				7 connects to the tile below it and the tile to the left.
				L connects to the tile above it and the tile to the right.
				J connects to the tile above it and the tile to the left.
		*/

		// already known?
		if grid[[2]int{x, y}] != '.' {
			return grid[[2]int{x, y}], true
		}

		// we need to know neighbouring tiles. conveniently we will get a 0 byte for
		// tiles outside of the grid here (due to the Go `map`)
		// coordinates:
		cU := [2]int{x, y - 1}
		cD := [2]int{x, y + 1}
		cL := [2]int{x - 1, y}
		cR := [2]int{x + 1, y}

		// tiles:
		tU := grid[cU]
		tD := grid[cD]
		tL := grid[cL]
		tR := grid[cR]

		// blocked:
		blockedU := tU == 0 || tU == '#' || tU == 'J' || tU == 'L' || tU == '-'
		blockedD := tD == 0 || tD == '#' || tD == '7' || tD == 'F' || tD == '-'
		blockedL := tL == 0 || tL == '#' || tL == '7' || tL == 'J' || tL == '|'
		blockedR := tR == 0 || tR == '#' || tR == 'F' || tR == 'L' || tR == '|'

		// connections:
		connU := tU == '|' || tU == 'F' || tU == '7'
		connD := tD == '|' || tD == 'L' || tD == 'J'
		connL := tL == '-' || tL == 'F' || tL == 'L'
		connR := tR == '-' || tR == '7' || tR == 'J'

		// | is a vertical trace. It connects to the tiles above and below it.
		// If above AND below are connected
		// If above OR below are connected AND we're not blocked in the opposite direction, AND we're blocked to both sides
		if (connU && connD) || (connU && tD == '.' && blockedL && blockedR) || (connD && tU == '.' && blockedL && blockedR) {
			return '|', true
		}
		// Also when blocked in both to the left and right, and both up and down are damaged traces...
		if blockedL && blockedR && tU == '.' && tD == '.' {
			return '|', true
		}

		// - is a horizontal trace. It connects to its left and right.
		// If left AND right are connected
		// If left OR right are connected AND we're not blocked in the opposite direction, AND we're blocked to both sides
		if (connL && connR) || (connL && tR == '.' && blockedU && blockedD) || (connR && tL == '.' && blockedU && blockedD) {
			return '-', true
		}
		// Also when blocked in both above and below, and both left and right are damaged traces...
		if blockedU && blockedD && tL == '.' && tR == '.' {
			return '-', true
		}

		// F connects to the tile below it and the tile to the right.
		// If down and right are connected, or if both up and left are blocked
		if (connD && connR) || (blockedU && blockedL) {
			return 'F', true
		}
		// Also when connection to right, blocked to left and up, and not blocked down
		if connR && blockedL && blockedU && !blockedD {
			return 'F', true
		}
		// Also when connection to down, blocked to up and left, but not blocked right
		if connD && blockedU && blockedL && !blockedR {
			return 'F', true
		}

		// 7 connects to the tile below it and the tile to the left.
		// If down and left are connected, or if both up and right are blocked
		if (connD && connL) || (blockedU && blockedR) {
			return '7', true
		}
		// Also when connection to left, blocked to right and up, and not blocked down
		if connL && blockedR && blockedU && !blockedD {
			return '7', true
		}
		// Also when connection to down, blocked to up and right, and not blocked left
		if connD && blockedU && blockedR && !blockedL {
			return '7', true
		}

		// L connects to the tile above it and the tile to the right.
		// If up and right are connected, or if both below and left are blocked
		if (connU && connR) || (blockedD && blockedL) {
			return 'L', true
		}
		// Also when connection to right, blocked to left and down, and not blocked up
		if connR && blockedL && blockedD && !blockedU {
			return 'L', true
		}
		// Also when connection to up, blocked to down and left, and not blocked right
		if connU && blockedD && blockedL && !blockedR {
			return 'L', true
		}

		// J connects to the tile above it and the tile to the left.
		// if up and left are connected, or if both below and right are blocked
		if (connU && connL) || (blockedD && blockedR) {
			return 'J', true
		}
		// Also when connection to left, blocked to right and down, and not blocked up
		if connL && blockedR && blockedD && !blockedU {
			return 'J', true
		}
		// Also when connection to up, blocked to down and right, and not blocked left
		if connU && blockedD && blockedR && !blockedL {
			return 'J', true
		}

		// we could not determine...
		return '.', false
	}

	// let's naively trying to determine more tiles, until we can't anymore...
	for {
		changed := false
		for y := range height {
			for x := range width {
				if grid[[2]int{x, y}] == '.' {
					tile, ok := determineTile(x, y)
					if ok {
						grid[[2]int{x, y}] = tile
						changed = true
					}
				}
			}
		}
		if !changed {
			break
		}
	}

	// debug output of what the grid looks like now:
	/*
		for y := range height {
			for x := range width {
				fmt.Print(string(grid[[2]int{x, y}]))
			}
			fmt.Println()
		}
		fmt.Println()
	*/

	// calculate printing times
	baseCost := map[byte]int{
		'|': 2,
		'-': 3,
		'F': 5,
		'7': 7,
		'L': 11,
		'J': 13,
	}

	printingCost := 0
	for y := range height {
		for x := range width {
			bc := baseCost[grid[[2]int{x, y}]]
			positionFactor := 1 + y + (1000 * x)
			printingCost += bc * positionFactor
		}
	}

	return printingCost
}

func part2(layout gridLayout) int {
	_ = layout
	return 0
}
