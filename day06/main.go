package main

import (
	"fmt"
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

	grid := parseNodes(input)

	start := time.Now()
	fmt.Println("Part 1:", part1(grid), time.Since(start))

	start = time.Now()
	fmt.Println("Part 2:", part2(grid), time.Since(start))
}

// readInput reads the whole file and strips the trailing newline(s).
func readInput(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(data), "\r\n"), nil
}

type node struct {
	corner bool
	edge   bool
	next   []int
}

func parseNodes(input string) map[int]node {
	/*
		7-8
		6-9,8
		1-4,6
		5-7,6,2
		9-2,4
		3-1
		8-3
	*/

	grid := make(map[int]node)
	lines := strings.SplitSeq(input, "\n")
	for line := range lines {
		lights := strings.Split(line, "-")

		lightId, _ := strconv.Atoi(lights[0])
		lightNode := grid[lightId]

		nextLights := strings.SplitSeq(lights[1], ",")
		for next := range nextLights {
			nextId, _ := strconv.Atoi(next)
			nextNode := grid[nextId]

			lightNode.next = append(lightNode.next, nextId)
			grid[lightId] = lightNode

			nextNode.next = append(nextNode.next, lightId)
			grid[nextId] = nextNode
		}
	}

	for node := range grid {
		thisNode := grid[node]
		switch len(thisNode.next) {
		case 2:
			thisNode.corner = true
		case 3:
			thisNode.edge = true
		}
		grid[node] = thisNode
	}

	return grid
}

type layout struct {
	width   int
	height  int
	byCoord map[[2]int]int // [x,y] -> id
	byID    map[int][2]int // id -> [x,y]
}

func buildLayout(grid map[int]node) layout {
	// find the corners
	var corners []int
	for node := range grid {
		if grid[node].corner {
			corners = append(corners, node)
		}
	}

	// function to find the next edge (including corner)
	var nextEdge func(this node, prev int) int
	nextEdge = func(this node, prev int) int {
		for _, n := range this.next {
			if n != prev && (grid[n].edge || grid[n].corner) {
				return n
			}
		}
		return 0
	}

	// large, square grid of lights
	lsgol := make(map[[2]int]int)
	// reverse mapping
	byId := make(map[int][2]int)

	// let's use the first corner as 0,0, have the "first next" be horizontal direction and fill the y=0 row
	lsgol[[2]int{0, 0}] = corners[0]
	byId[corners[0]] = [2]int{0, 0}

	lsgol[[2]int{1, 0}] = grid[corners[0]].next[0]
	byId[grid[corners[0]].next[0]] = [2]int{1, 0}

	x := 1
	for {
		x++
		prev := lsgol[[2]int{x - 1, 0}]
		next := nextEdge(grid[prev], lsgol[[2]int{x - 2, 0}])
		lsgol[[2]int{x, 0}] = next
		byId[next] = [2]int{x, 0}
		if grid[next].corner {
			break
		}
	}
	width := x + 1

	// nice, now "second next" of first corner is vertival direction and let's fill the x = 0 row
	lsgol[[2]int{0, 1}] = grid[corners[0]].next[1]
	y := 1
	for {
		y++
		prev := lsgol[[2]int{0, y - 1}]
		next := nextEdge(grid[prev], lsgol[[2]int{0, y - 2}])
		lsgol[[2]int{0, y}] = next
		byId[next] = [2]int{0, y}
		if grid[next].corner {
			break
		}
	}
	height := y + 1

	// cool, now we place all the nodes in the left to right, row by row...
	sharedNeighbor := func(a, b node, exclude int) int {
		for _, x := range a.next {
			if x != exclude && slices.Contains(b.next, x) {
				return x
			}
		}
		return 0
	}

	for y := 1; y < height; y++ {
		for x := 1; x < width; x++ {
			diagonalId := lsgol[[2]int{x - 1, y - 1}]
			left := lsgol[[2]int{x - 1, y}]
			above := lsgol[[2]int{x, y - 1}]
			lsgol[[2]int{x, y}] = sharedNeighbor(grid[above], grid[left], diagonalId)
			byId[lsgol[[2]int{x, y}]] = [2]int{x, y}
		}
	}

	return layout{width: width, height: height, byCoord: lsgol, byID: byId}

}

func part1(grid map[int]node) int {
	// do all the things
	l := buildLayout(grid)

	// ok, which one is the center node now?
	return l.byCoord[[2]int{l.width / 2, l.height / 2}]
}

func part2(grid map[int]node) [2]int {
	// do all the things
	l := buildLayout(grid)

	// ok, what the heck, so we can do a slice of functions in Go, huh...
	// so here is then like a slice of all possible orientations of the coordinates
	orientations := []func([2]int) [2]int{
		func(p [2]int) [2]int { return [2]int{p[0], p[1]} },   // identity
		func(p [2]int) [2]int { return [2]int{p[1], p[0]} },   // swap x and y
		func(p [2]int) [2]int { return [2]int{-p[0], p[1]} },  // flip x
		func(p [2]int) [2]int { return [2]int{p[0], -p[1]} },  // flip y
		func(p [2]int) [2]int { return [2]int{-p[0], -p[1]} }, // flip both x and y
		func(p [2]int) [2]int { return [2]int{-p[1], p[0]} },  // rotate 90 degrees
		func(p [2]int) [2]int { return [2]int{p[1], -p[0]} },  // rotate 270 degrees
		func(p [2]int) [2]int { return [2]int{-p[1], -p[0]} }, // reflection
	}

	// points math
	add := func(a, b [2]int) [2]int { return [2]int{a[0] + b[0], a[1] + b[1]} }
	sub := func(a, b [2]int) [2]int { return [2]int{a[0] - b[0], a[1] - b[1]} }

	// we want to find some offset + orientation that have these specific coordinates
	target1 := [2]int{47, 30}
	target2 := [2]int{29, 59}
	target3 := [2]int{56, 35}

	offset := [2]int{0, 0}
	coords2026 := l.byID[2026]
	for _, o := range orientations {
		offset = sub(target1, o(l.byID[1]))
		if add(o(l.byID[2]), offset) == target2 && add(o(l.byID[3]), offset) == target3 {
			coords2026 = add(o(l.byID[2026]), offset)
			break
		}
	}

	return coords2026
}
