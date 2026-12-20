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
	grid   [][]byte
}

func parseGridLayout(input string) gridLayout {
	lines := strings.Split(input, "\n")
	height := len(lines)
	width := len(lines[0])

	layout := gridLayout{
		width:  width,
		height: height,
		grid:   make([][]byte, height),
	}
	for y, line := range lines {
		layout.grid[y] = []byte(line)
	}
	return layout
}

func part1(layout gridLayout) int {
	// ok, let's just try to complete the grid thingy as far as possible...

	// clone the layout grid:
	grid := make([][]byte, len(layout.grid))
	for y, row := range layout.grid {
		grid[y] = make([]byte, len(row))
		copy(grid[y], row)
	}
	width := layout.width
	height := layout.height

	// at returns the tile at (x, y), or a 0 byte for coordinates outside the grid.
	at := func(x, y int) byte {
		if x < 0 || x >= width || y < 0 || y >= height {
			return 0
		}
		return grid[y][x]
	}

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
		if at(x, y) != '.' {
			return at(x, y), true
		}

		// we need to know neighbouring tiles. the at() closure conveniently
		// returns a 0 byte for tiles outside of the grid.
		tU := at(x, y-1)
		tD := at(x, y+1)
		tL := at(x-1, y)
		tR := at(x+1, y)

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
				if grid[y][x] == '.' {
					tile, ok := determineTile(x, y)
					if ok {
						grid[y][x] = tile
						changed = true
					}
				}
			}
		}
		if !changed {
			break
		}
	}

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
			bc := baseCost[grid[y][x]]
			positionFactor := 1 + y + (1000 * x)
			printingCost += bc * positionFactor
		}
	}

	return printingCost
}

func part2(layout gridLayout) int {
	// ok, let's try to use edges here instead of the glyph approach in part 1...
	// edge byte indicators:
	// 'y' = yeah there's a tile connection here
	// 'n' = naaah, some kind of block
	//  0  = unknown
	H := make([][]byte, layout.width)
	for x := range H {
		H[x] = make([]byte, layout.height)
	}

	V := make([][]byte, layout.width)
	for x := range V {
		V[x] = make([]byte, layout.height)
	}

	width := layout.width
	height := layout.height
	grid := layout.grid

	// at returns the tile at (x, y), or a 0 byte for coordinates outside the grid.
	at := func(x, y int) byte {
		if x < 0 || x >= width || y < 0 || y >= height {
			return 0
		}
		return grid[y][x]
	}

	hEdge := func(x, y int) byte {
		if x < 0 || x >= width-1 || y < 0 || y >= height {
			return 'n' // outside grid, no connection
		}
		return H[x][y]
	}

	vEdge := func(x, y int) byte {
		if x < 0 || x >= width || y < 0 || y >= height-1 {
			return 'n' // outside grid, no connection
		}
		return V[x][y]
	}

	setV := func(x, y int, b byte) {
		if x < 0 || x >= width || y < 0 || y >= height-1 {
			return // off-board vertical edge: nothing to store
		}
		V[x][y] = b
	}

	setH := func(x, y int, b byte) {
		if x < 0 || x >= width-1 || y < 0 || y >= height {
			return // off-board horizontal edge: nothing to store
		}
		H[x][y] = b
	}

	// let's initialize the known edges from the layout grid
	for y := range layout.height {
		for x := range layout.width {
			switch at(x, y) {
			case '|': // connecting above and below
				setV(x, y-1, 'y')
				setV(x, y, 'y')
				setH(x-1, y, 'n')
				setH(x, y, 'n')
			case '-': // connecting left and right
				setV(x, y-1, 'n')
				setV(x, y, 'n')
				setH(x-1, y, 'y')
				setH(x, y, 'y')
			case 'F': // connecting right and below
				setV(x, y-1, 'n')
				setV(x, y, 'y')
				setH(x-1, y, 'n')
				setH(x, y, 'y')
			case '7': // connecting left and below
				setV(x, y-1, 'n')
				setV(x, y, 'y')
				setH(x-1, y, 'y')
				setH(x, y, 'n')
			case 'L': // connecting right and above
				setV(x, y-1, 'y')
				setV(x, y, 'n')
				setH(x-1, y, 'n')
				setH(x, y, 'y')
			case 'J': // connecting left and above
				setV(x, y-1, 'y')
				setV(x, y, 'n')
				setH(x-1, y, 'y')
				setH(x, y, 'n')
			case '#': // block, no connections
				setV(x, y-1, 'n')
				setV(x, y, 'n')
				setH(x-1, y, 'n')
				setH(x, y, 'n')
			}
		}
	}

	// --- solver: backtracking search over the edges ---

	// propagate runs the degree-2 rules to a fixpoint:
	//  - a cell with two 'y' edges has its remaining unknowns closed to 'n'.
	//  - a cell with two 'n' edges has its remaining two unknowns forced 'y'.
	// each flip informs the neighbour sharing that edge, hence the fixpoint.
	// returns false on an impossible cell (a dead branch for the search).
	propagate := func() bool {
		for {
			changed := false
			for y := range height {
				for x := range width {
					if at(x, y) == '#' {
						continue
					}
					edges := [4]byte{
						vEdge(x, y-1), // up
						vEdge(x, y),   // down
						hEdge(x-1, y), // left
						hEdge(x, y),   // right
					}
					yes, no := 0, 0
					for _, e := range edges {
						switch e {
						case 'y':
							yes++
						case 'n':
							no++
						}
					}
					switch {
					case yes > 2: // too many connections
						return false
					case no > 2: // fewer than 2 slots left to connect
						return false
					case yes == 2: // connections known; close the rest
						if edges[0] == 0 {
							setV(x, y-1, 'n')
							changed = true
						}
						if edges[1] == 0 {
							setV(x, y, 'n')
							changed = true
						}
						if edges[2] == 0 {
							setH(x-1, y, 'n')
							changed = true
						}
						if edges[3] == 0 {
							setH(x, y, 'n')
							changed = true
						}
					case no == 2: // only two slots remain; both must connect
						if edges[0] == 0 {
							setV(x, y-1, 'y')
							changed = true
						}
						if edges[1] == 0 {
							setV(x, y, 'y')
							changed = true
						}
						if edges[2] == 0 {
							setH(x-1, y, 'y')
							changed = true
						}
						if edges[3] == 0 {
							setH(x, y, 'y')
							changed = true
						}
					}
				}
			}
			if !changed {
				return true
			}
		}
	}

	// snapshot / restore let a wrong guess be undone.
	snapshot := func() ([][]byte, [][]byte) {
		h := make([][]byte, len(H))
		for i := range H {
			h[i] = append([]byte(nil), H[i]...)
		}
		v := make([][]byte, len(V))
		for i := range V {
			v[i] = append([]byte(nil), V[i]...)
		}
		return h, v
	}
	restore := func(h, v [][]byte) {
		for i := range H {
			copy(H[i], h[i])
		}
		for i := range V {
			copy(V[i], v[i])
		}
	}

	// findUnknown returns the first undecided edge: found, isVertical, x, y.
	findUnknown := func() (bool, bool, int, int) {
		for x := range width {
			for y := range height {
				if y < height-1 && V[x][y] == 0 {
					return true, true, x, y
				}
				if x < width-1 && H[x][y] == 0 {
					return true, false, x, y
				}
			}
		}
		return false, false, 0, 0
	}

	// totalCells is how many non-'#' cells the final single loop must cover.
	totalCells := 0
	for y := range height {
		for x := range width {
			if at(x, y) != '#' {
				totalCells++
			}
		}
	}

	// neighbours returns the cells a cell connects to via its 'y' edges.
	neighbours := func(x, y int) [][2]int {
		var ns [][2]int
		if vEdge(x, y-1) == 'y' {
			ns = append(ns, [2]int{x, y - 1})
		}
		if vEdge(x, y) == 'y' {
			ns = append(ns, [2]int{x, y + 1})
		}
		if hEdge(x-1, y) == 'y' {
			ns = append(ns, [2]int{x - 1, y})
		}
		if hEdge(x, y) == 'y' {
			ns = append(ns, [2]int{x + 1, y})
		}
		return ns
	}

	// hasPrematureLoop reports whether any 'y'-connected group of cells has
	// already sealed into a closed loop (every cell in it has its two 'y'
	// edges set) that is smaller than the whole board. Such a loop can never
	// grow or join anything else, so the branch that produced it is dead.
	hasPrematureLoop := func() bool {
		visited := make([][]bool, width)
		for x := range visited {
			visited[x] = make([]bool, height)
		}
		for y := range height {
			for x := range width {
				if at(x, y) == '#' || visited[x][y] {
					continue
				}
				// flood the 'y'-connected component containing (x,y).
				complete := true
				size := 0
				stack := [][2]int{{x, y}}
				visited[x][y] = true
				for len(stack) > 0 {
					c := stack[len(stack)-1]
					stack = stack[:len(stack)-1]
					size++
					ns := neighbours(c[0], c[1])
					if len(ns) != 2 { // still has a free end: not sealed
						complete = false
					}
					for _, n := range ns {
						if !visited[n[0]][n[1]] {
							visited[n[0]][n[1]] = true
							stack = append(stack, n)
						}
					}
				}
				if complete && size < totalCells {
					return true // a sealed loop that misses cells
				}
			}
		}
		return false
	}

	// isSingleLoop reports whether the fully-decided edges form exactly one
	// loop that covers every non-'#' cell. It walks from any starting cell:
	// each cell has exactly two 'y' edges, so at every step we leave by the
	// edge we didn't arrive through, and count cells until we return.
	isSingleLoop := func() bool {
		if totalCells == 0 {
			return false
		}
		startX, startY := -1, -1
		for y := 0; y < height && startX < 0; y++ {
			for x := range width {
				if at(x, y) != '#' {
					startX, startY = x, y
					break
				}
			}
		}

		prevX, prevY := -1, -1
		curX, curY := startX, startY
		visited := 0
		for {
			visited++
			ns := neighbours(curX, curY)
			if len(ns) != 2 {
				return false // not a clean degree-2 cell
			}
			nx, ny := ns[0][0], ns[0][1]
			if nx == prevX && ny == prevY {
				nx, ny = ns[1][0], ns[1][1]
			}
			prevX, prevY = curX, curY
			curX, curY = nx, ny
			if curX == startX && curY == startY {
				break
			}
		}
		return visited == totalCells
	}

	var solve func() bool
	solve = func() bool {
		if !propagate() {
			return false // contradiction
		}
		if hasPrematureLoop() {
			return false // a sealed sub-loop: dead branch
		}
		found, isV, ex, ey := findUnknown()
		if !found {
			// every edge decided and degree-2 everywhere: a valid 2-factor.
			return isSingleLoop()
		}
		// branch: try this edge 'y', then 'n'.
		h, v := snapshot()
		if isV {
			setV(ex, ey, 'y')
		} else {
			setH(ex, ey, 'y')
		}
		if solve() {
			return true
		}
		restore(h, v)
		if isV {
			setV(ex, ey, 'n')
		} else {
			setH(ex, ey, 'n')
		}
		return solve()
	}

	solve()

	// --- reconstruct glyphs from the solved edges and sum the print cost ---
	baseCost := map[byte]int{'|': 2, '-': 3, 'F': 5, '7': 7, 'L': 11, 'J': 13}

	printingCost := 0
	for y := range height {
		for x := range width {
			if at(x, y) == '#' {
				continue
			}
			up := vEdge(x, y-1)
			down := vEdge(x, y)
			left := hEdge(x-1, y)
			right := hEdge(x, y)
			var glyph byte
			switch {
			case up == 'y' && down == 'y':
				glyph = '|'
			case left == 'y' && right == 'y':
				glyph = '-'
			case down == 'y' && right == 'y':
				glyph = 'F'
			case down == 'y' && left == 'y':
				glyph = '7'
			case up == 'y' && right == 'y':
				glyph = 'L'
			case up == 'y' && left == 'y':
				glyph = 'J'
			}
			printingCost += baseCost[glyph] * (1 + y + 1000*x)
		}
	}

	return printingCost
}
