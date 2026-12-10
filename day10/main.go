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

func parseRegions(input string) [][]string {
	var regions [][]string
	inputRegions := strings.SplitSeq(input, "\n\n")
	for region := range inputRegions {
		regions = append(regions, strings.Split(region, "\n"))
	}
	return regions
}

func findAllIn(char byte, region []string) [][2]int {
	var positions [][2]int
	for y, line := range region {
		for x := 0; x < len(line); x++ {
			if line[x] == char {
				positions = append(positions, [2]int{y, x})
			}
		}
	}
	return positions
}

func part1(input string) int {
	regions := parseRegions(input)

	// directions: Up, Down, Left, Right
	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	sum := 1

	for _, region := range regions {
		regionSum := 0

		// find all robots '@' in region...
		initialRobots := findAllIn('@', region)

		for _, robot := range initialRobots {
			// distance grid, sized to the region, initialized to -1 = not visited
			dist := make([][]int, len(region))
			for i := range dist {
				dist[i] = make([]int, len(region[i]))
				for j := range dist[i] {
					dist[i][j] = -1
				}
			}

			canVisitNext := func(pos [2]int) [][2]int {
				next := [][2]int{}
				for _, dir := range dirs {
					row := pos[0] + dir[0]
					col := pos[1] + dir[1]
					if region[row][col] != '#' && dist[row][col] == -1 {
						next = append(next, [2]int{row, col})
					}
				}
				return next
			}

			// starting point
			row := robot[0]
			col := robot[1]
			// starting queue
			queue := [][2]int{{row, col}}
			dist[row][col] = 0

			instrCount := 0

			for len(queue) > 0 {
				cell := queue[0]
				queue = queue[1:]

				row = cell[0]
				col = cell[1]

				if region[row][col] == 'S' {
					instrCount = dist[row][col]
					break
				}

				nextUp := canVisitNext(cell)
				for _, next := range nextUp {
					queue = append(queue, next)
					nextRow := next[0]
					nextCol := next[1]
					dist[nextRow][nextCol] = dist[row][col] + 1
				}
			}
			regionSum += instrCount
		}
		sum *= regionSum
	}

	return sum
}

type node struct {
	robots [][2]int
	depth  int
}

func part2(input string) int {
	sum := 1
	regions := parseRegions(input)

	if 1 == 2 { // yeah this is way too slow, so I'll just commit for my part 1 first :)
		// directions: Up, Down, Left, Right
		dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

		for _, region := range regions {
			regionCount := 0
			regionWidth := len(region[0])

			// distance grid, key = encoded joint state of robots, value = steps to reach it
			dist := map[string]int{}

			// find all robots '@' in region...
			initialRobots := findAllIn('@', region)

			encodeState := func(robotStates [][2]int) string {
				var b strings.Builder
				for _, pos := range robotStates {
					s := pos[0]*regionWidth + pos[1]
					// s can exceed 255 so we need 2 bytes here:
					b.WriteByte(byte(s >> 8))   // high byte
					b.WriteByte(byte(s & 0xff)) // low byte
				}
				return b.String()
			}

			queue := []node{} //[][2]int{}
			queue = append(queue, node{robots: initialRobots, depth: 0})
			dist[encodeState(initialRobots)] = 0

			for len(queue) > 0 {
				robotsNode := queue[0]
				queue = queue[1:]
				robots := robotsNode.robots
				depth := robotsNode.depth

				if len(dist)%100000 == 0 {
					fmt.Println("region robots:", len(initialRobots), "states:", len(dist), "depth:", depth)
				}

				allAtS := true
				for _, r := range robots {
					if region[r[0]][r[1]] != 'S' {
						allAtS = false
						break
					}
				}
				if allAtS {
					regionCount = depth
					break
				}

				for _, dir := range dirs {
					next := make([][2]int, len(robots))

					for i, r := range robots {
						row := r[0] + dir[0]
						col := r[1] + dir[1]
						if region[row][col] != '#' {
							next[i] = [2]int{row, col}
						} else {
							next[i] = [2]int{r[0], r[1]}
						}
					}

					nextKey := encodeState(next)
					if _, ok := dist[nextKey]; !ok {
						dist[nextKey] = depth + 1
						queue = append(queue, node{robots: next, depth: depth + 1})
					}
				}
			}

			sum *= regionCount
		}
	}

	return sum
}
