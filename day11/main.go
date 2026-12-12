package main

import (
	"fmt"
	"os"
	"regexp"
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

func part2(instructions []instruction) int {
	return 0
}
