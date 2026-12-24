package main

import (
	"fmt"
	"math"
	"os"
	"regexp"
	"slices"
	"sort"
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

	instructions := parseInstructions(input)

	start := time.Now()
	fmt.Println("Part 1:", part1(instructions), time.Since(start))

	start = time.Now()
	fmt.Println("Part 2:", part2(instructions), time.Since(start))
}

// readInput reads the whole file and strips the trailing newline(s).
func readInput(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(data), "\r\n"), nil
}

type kind int

const (
	instrNone kind = iota
	instrAccPlus
	instrMinusAcc
	comparisonNone
	comparisonGt
	comparisonLt
)

type instruction struct {
	instr      kind
	instrParam int
	comp       kind
	compParam  int
}

func parseInstructions(input string) []instruction {
	reAccPlus := regexp.MustCompile(`^acc = acc \+ (-?\d+)`)
	reMinusAcc := regexp.MustCompile(`^acc = (-?\d+) - acc`)
	reIfGt := regexp.MustCompile(`if acc > (-?\d+)`)
	reIfLt := regexp.MustCompile(`if acc < (-?\d+)`)

	instructions := []instruction{}

	lines := strings.SplitSeq(input, "\n")
	for line := range lines {
		instr := instruction{instr: instrNone, comp: comparisonNone}
		if m := reAccPlus.FindStringSubmatch(line); m != nil {
			instr.instr = instrAccPlus
			instr.instrParam, _ = strconv.Atoi(m[1])
		}
		if m := reMinusAcc.FindStringSubmatch(line); m != nil {
			instr.instr = instrMinusAcc
			instr.instrParam, _ = strconv.Atoi(m[1])
		}
		if m := reIfGt.FindStringSubmatch(line); m != nil {
			instr.comp = comparisonGt
			instr.compParam, _ = strconv.Atoi(m[1])
		}
		if m := reIfLt.FindStringSubmatch(line); m != nil {
			instr.comp = comparisonLt
			instr.compParam, _ = strconv.Atoi(m[1])
		}
		instructions = append(instructions, instr)
	}
	return instructions
}

func part1(instructions []instruction) int {

	calculate := func(acc int, instr instruction) int {
		if instr.comp == comparisonGt && acc <= instr.compParam {
			return acc
		} else if instr.comp == comparisonLt && acc >= instr.compParam {
			return acc
		}

		switch instr.instr {
		case instrAccPlus:
			return acc + instr.instrParam
		case instrMinusAcc:
			return instr.instrParam - acc
		}

		return acc // should not happen, but must return something :)
	}

	acc := 2026

	for _, instr := range instructions {
		acc = calculate(acc, instr)
	}

	return acc
}

type interval struct {
	low  int
	high int
}

const (
	negativeInfinity = math.MinInt / 2 // for clipping omparisons
	positiveInfinity = math.MaxInt / 2 // for clipping omparisons
)

// normalization of intervals - sorts them, and merge overlapping/touching
func normalize(intervals []interval) []interval {
	kept := intervals[:0:0] // length 0, capacity 0. not a copy
	for _, iv := range intervals {
		if iv.low <= iv.high {
			kept = append(kept, iv)
		}
	}

	sort.Slice(kept, func(i, j int) bool { return kept[i].low < kept[j].low })

	out := kept[:0] // length 0, capacity of kept. not a copy

	for _, iv := range kept {
		if n := len(out); n > 0 && iv.low <= out[n-1].high+1 {
			if iv.high > out[n-1].high {
				out[n-1].high = iv.high
			}
		} else {
			out = append(out, iv)
		}
	}
	return out
}

func clip(intervals []interval, low, high int) []interval {
	out := make([]interval, 0, len(intervals))
	for _, iv := range intervals {
		if a, b := max(iv.low, low), min(iv.high, high); a <= b {
			out = append(out, interval{a, b})
		}
	}
	return out
}

func stepBack(target []interval, in instruction) []interval {
	// build an interval that would make us reach the target interval...
	// First just the genral intervals to reach the targets...
	out := make([]interval, 0, len(target))
	for _, iv := range target {
		switch in.instr {
		case instrAccPlus:
			out = append(out, interval{iv.low - in.instrParam, iv.high - in.instrParam})
		case instrMinusAcc:
			out = append(out, interval{in.instrParam - iv.high, in.instrParam - iv.low})
		}
	}

	// Next, if there is a condition, we need to clip the intervals to the fire-region...
	// new intervals: INSIDE the fire-region
	// original target: OUTSIDE of the fire-region
	if in.comp != comparisonNone {
		switch in.comp {
		case comparisonGt:
			out = clip(out, in.compParam+1, positiveInfinity)
			out = append(out, clip(target, negativeInfinity, in.compParam)...)
		case comparisonLt:
			out = clip(out, negativeInfinity, in.compParam-1)
			out = append(out, clip(target, in.compParam, positiveInfinity)...)
		}
	}

	// normalize the intervals...
	out = normalize(out)

	return out
}

func part2(instructions []instruction) int {
	// target = 2026, so the interval from 2026 to 2026
	ids := []interval{{2026, 2026}}

	// step backwards to find all starting IDs that would reach the target...
	for _, instr := range slices.Backward(instructions) {
		ids = stepBack(ids, instr)
	}

	// count the number of start values that would get us to the target...
	// (sum the width of the intervals in the set)
	count := 0
	for _, iv := range ids {
		count += iv.high - iv.low + 1
	}

	return count
}
