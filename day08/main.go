package main

import (
	"fmt"
	"math"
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
func readInput(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(data), "\r\n"), nil
}

func part1(input string) string {
	// we just trust the input is fine here in regards to lengths and whatnot...
	lines := strings.Split(input, "\n")
	pwdSeed := strings.Split(lines[0], ": ")[1]
	pwdStart, _ := strconv.Atoi(strings.Split(lines[1], ": ")[1])
	pwdLength, _ := strconv.Atoi(strings.Split(lines[2], ": ")[1])

	// build the string (as a slice of bytes)
	extension := []byte(pwdSeed)
	n := 0
	for len(extension) < pwdStart+pwdLength {
		snipped := slices.Clone(extension[n : 2*n+1])
		slices.Reverse(snipped)
		extension = append(extension, snipped...)
		n++
	}

	from := pwdStart - 1
	password := string(extension[from : from+pwdLength])

	return password
}

func part2(input string) string {
	// we just trust the input is fine here in regards to lengths and whatnot...
	lines := strings.Split(input, "\n")
	pwdSeed := strings.Split(lines[0], ": ")[1]
	pwdStart, _ := strconv.Atoi(strings.Split(lines[1], ": ")[1])
	pwdLength, _ := strconv.Atoi(strings.Split(lines[2], ": ")[1])

	/*
	 oookay, os the password now will start somewhere around 100 000 000 000 000
	 yeah, let's not build that string... Time to think out loud

	 maybe there's a repeating pattern, but with all the reversing and growing
	 it might just be chaotic and crazy

	 let's see if the math is mathing

	 each iteration adds more and more to the length
	 +1, +2, +3, +4, +5, ..., +n   => this is n * (n + 1) / 2

	 reversing that, to see how many times the string has grown
	 grown = length - seed length
	 n * (n + 1) / 2 = grown

	 looks like a classical andragradsekvation where x is my n
	 a * x^2 + b * x + c = 0
	 a = 1
	 b = 1
	 c = - 2 * g

	 solved by x = (-b +/- square root of (b^2 -4*a*c)) / 2*a

	 so n = (-1 + sqrt(1 + 8 * grown )) / 2

	 ok, ok, cool, and we need a string that is at least pwdStart + pwdLength long
	 Might not be the _entire_ string, but if we just round that n up, we should
	 have enough...

	 But we don't need to build a string as every appended character is just a
	 copy of an earlier one (a reversed snip), nothing new is ever invented.
	 so any position is really pointing at some earlier position... which points at
	 an even earlier one... until we fall back into the seed, where the real letters
	 actually live. so instead of growing forwards, let's hop backwards!

	 given a position past the seed, how far into the grown part are we?
	 g = pos - seed length      (the chunks only start _after_ the seed)

	 which chunk did we land in? same andragradsekvation trick as above, but floor it
	 k = floor( (-1 + sqrt(1 + 8*g)) / 2 )

	 and how far into that chunk? whatever is left over
	 j = g - k * (k + 1) / 2

	 now the fun part: undo the reverse. chunk k is extension[k : 2k+1] flipped,
	 so the source indices run k, k+1, ..., 2k, and the _top_ one (2k) is where
	 offset 0 ended up. so
	 source = 2*k - j

	 set pos = source and repeat while we're still past the seed. each hop roughly
	 square-roots the position, so even 100 000 000 000 060 drops into the seed
	 after just a handful of steps. no 100 TB string required :)
	*/

	backwardWalk := func(p int) byte {
		pos := p
		for pos >= len(pwdSeed) {
			g := pos - len(pwdSeed)
			k := int(math.Floor((-1 + math.Sqrt(1+8*float64(g))) / 2))

			// floor safety for very big sqrts
			for (k+1)*(k+2)/2 <= g {
				k++
			}
			for k*(k+1)/2 > g {
				k--
			}

			j := g - k*(k+1)/2
			pos = 2*k - j
		}
		return pwdSeed[pos]
	}

	farAwayStart := 100_000_000_000_000 + pwdStart - 1

	var password []byte
	for c := range pwdLength {
		password = append(password, backwardWalk(farAwayStart+c))
	}

	return string(password)
}
