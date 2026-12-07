package main

import (
	"fmt"
	"math/big"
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

	locInst := parseInput(input)
	eqs := parseToEquations(input)

	start := time.Now()
	fmt.Println("Part 1:", part1(locInst), time.Since(start))

	start = time.Now()
	fmt.Println("Part 2:", part2(eqs), time.Since(start))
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
	kindIsAt kind = iota
	kindIsFrom
	kindIsBetween
)

type instr struct {
	what kind
	x    int
	y    int
	from string
	to   string
}

func parseInput(input string) map[string]instr {
	lines := strings.Split(input, "\n")

	locInst := make(map[string]instr, len(lines))

	// A is at 10606,13707
	reIsAt := regexp.MustCompile(`(\w+) is at (\d+),(\d+)`)

	// B is +17,-161 from A
	reIsFrom := regexp.MustCompile(`(\w+) is ([+-]?\d+),([+-]?\d+) from (\w+)`)

	// D is between E and B
	reIsBetween := regexp.MustCompile(`(\w+) is between (\w+) and (\w+)`)

	for _, line := range lines {
		isAt := reIsAt.FindStringSubmatch(line)
		if isAt != nil {
			x, _ := strconv.Atoi(isAt[2])
			y, _ := strconv.Atoi(isAt[3])
			locInst[isAt[1]] = instr{what: kindIsAt, x: x, y: y}
			continue
		}

		isBetween := reIsBetween.FindStringSubmatch(line)
		if isBetween != nil {
			locInst[isBetween[1]] = instr{what: kindIsBetween, from: isBetween[2], to: isBetween[3]}
			continue
		}

		isFrom := reIsFrom.FindStringSubmatch(line)
		if isFrom != nil {
			x, _ := strconv.Atoi(isFrom[2])
			y, _ := strconv.Atoi(isFrom[3])
			locInst[isFrom[1]] = instr{what: kindIsFrom, x: x, y: y, from: isFrom[4]}
			continue
		}
	}

	return locInst
}

func resolve(locInst map[string]instr, target string) [2]int {
	// we already know some locations...
	known := make(map[string][2]int)
	for loc, inst := range locInst {
		if inst.what == kindIsAt {
			known[loc] = [2]int{inst.x, inst.y}
		}
	}

	// We want to figure out the location of "target", so let's find it
	// build a queue of unknowns to figure out, until queue empty and
	// then we would know it

	var queue []string

	getUnknowns := func(loc string) []string {
		var unknowns []string

		switch locInst[loc].what {
		case kindIsFrom:
			if _, ok := known[locInst[loc].from]; !ok {
				unknowns = append(unknowns, locInst[loc].from)
			}

		case kindIsBetween:
			if _, ok := known[locInst[loc].from]; !ok {
				unknowns = append(unknowns, locInst[loc].from)
			}
			if _, ok := known[locInst[loc].to]; !ok {
				unknowns = append(unknowns, locInst[loc].to)
			}
		}
		return unknowns
	}

	getWhereIsAt := func(inst instr) [2]int {
		switch inst.what {
		case kindIsAt:
			return [2]int{inst.x, inst.y}
		case kindIsFrom:
			from := known[inst.from]
			return [2]int{from[0] + inst.x, from[1] + inst.y}
		case kindIsBetween:
			from := known[inst.from]
			to := known[inst.to]
			return [2]int{(from[0] + to[0]) / 2, (from[1] + to[1]) / 2}
		}
		return [2]int{}
	}

	queue = getUnknowns(target)

	for len(queue) > 0 {
		loc := queue[0]
		queue = queue[1:]
		unknowns := getUnknowns(loc)
		queue = append(queue, unknowns...)
		// If there are no unknowns, we can mark this location as known
		if len(unknowns) == 0 {
			known[loc] = getWhereIsAt(locInst[loc])
		} else {
			// need to revisit myself again...
			queue = append(queue, loc)
		}
	}

	// now we should have everything we need to know where "target" is at...
	known[target] = getWhereIsAt(locInst[target])
	return known[target]
}

// An equation represents one instruction as a linear constraint:
//
//	sum(coeffs[name] * name) = rhs      (solved on both axes at once)
//
// The *big.Rat values are only ever replaced, never mutated in place, so
// sharing them between equations is safe.
type equation struct {
	coeffs map[string]*big.Rat
	rhs    [2]*big.Rat
}

// parseToEquations turns every line into its own equation. It must return a
// slice, not a map keyed by name: locations are defined more than once in the
// input, and the solver needs every one of those definitions, not just the last.
func parseToEquations(input string) []equation {
	lines := strings.Split(input, "\n")
	eqs := make([]equation, 0, len(lines))

	// A is at 10606,13707
	reIsAt := regexp.MustCompile(`(\w+) is at (\d+),(\d+)`)

	// B is +17,-161 from A
	reIsFrom := regexp.MustCompile(`(\w+) is ([+-]?\d+),([+-]?\d+) from (\w+)`)

	// D is between E and B
	reIsBetween := regexp.MustCompile(`(\w+) is between (\w+) and (\w+)`)

	for _, line := range lines {
		if m := reIsAt.FindStringSubmatch(line); m != nil {
			// "A is at X,Y"  ->  { A:1 } = [X,Y]   //  A = (x,y)
			x, _ := strconv.Atoi(m[2])
			y, _ := strconv.Atoi(m[3])
			eqs = append(eqs, equation{
				coeffs: map[string]*big.Rat{m[1]: big.NewRat(1, 1)},
				rhs:    [2]*big.Rat{big.NewRat(int64(x), 1), big.NewRat(int64(y), 1)},
			})
			continue
		}

		if m := reIsBetween.FindStringSubmatch(line); m != nil {
			// "A is between B and C"  ->  { A:2, B:-1, C:-1 } = [0,0]   // 2A - B - C = 0
			eqs = append(eqs, equation{
				coeffs: map[string]*big.Rat{
					m[1]: big.NewRat(2, 1),
					m[2]: big.NewRat(-1, 1),
					m[3]: big.NewRat(-1, 1),
				},
				rhs: [2]*big.Rat{big.NewRat(0, 1), big.NewRat(0, 1)},
			})
			continue
		}

		if m := reIsFrom.FindStringSubmatch(line); m != nil {
			// "A is dx,dy from B"  ->  { A:1, B:-1 } = [dx,dy]   // A - B = (dx,dy)
			x, _ := strconv.Atoi(m[2])
			y, _ := strconv.Atoi(m[3])
			eqs = append(eqs, equation{
				coeffs: map[string]*big.Rat{
					m[1]: big.NewRat(1, 1),
					m[4]: big.NewRat(-1, 1),
				},
				rhs: [2]*big.Rat{big.NewRat(int64(x), 1), big.NewRat(int64(y), 1)},
			})
			continue
		}
	}

	return eqs
}

// axpy performs e <- e - f*p over the coefficients and both rhs components,
// dropping any coefficient that cancels to zero.
func axpy(e *equation, f *big.Rat, p *equation) {
	for k, v := range p.coeffs {
		cur, ok := e.coeffs[k]
		if !ok {
			cur = new(big.Rat) // zero
		}
		diff := new(big.Rat).Sub(cur, new(big.Rat).Mul(f, v))
		if diff.Sign() == 0 {
			delete(e.coeffs, k)
		} else {
			e.coeffs[k] = diff
		}
	}
	for i := range e.rhs {
		e.rhs[i] = new(big.Rat).Sub(e.rhs[i], new(big.Rat).Mul(f, p.rhs[i]))
	}
}

// normalizeEq divides the whole equation by c, scaling the chosen pivot to 1.
func normalizeEq(e *equation, c *big.Rat) {
	for k := range e.coeffs {
		e.coeffs[k] = new(big.Rat).Quo(e.coeffs[k], c)
	}
	for i := range e.rhs {
		e.rhs[i] = new(big.Rat).Quo(e.rhs[i], c)
	}
}

// reduce substitutes away every variable in e that is already a pivot, leaving
// e expressed only in not-yet-pivoted variables.
func reduce(e *equation, pivots map[string]*equation) {
	for {
		var hit string
		for v := range e.coeffs {
			if _, ok := pivots[v]; ok {
				hit = v
				break
			}
		}
		if hit == "" {
			return
		}
		axpy(e, e.coeffs[hit], pivots[hit])
	}
}

// cloneEq copies an equation's structure so the originals in eqs are left
// untouched. Sharing the *big.Rat values is safe (they are never mutated).
func cloneEq(src *equation) *equation {
	dst := &equation{coeffs: make(map[string]*big.Rat, len(src.coeffs))}
	for k, v := range src.coeffs {
		dst.coeffs[k] = v
	}
	dst.rhs = src.rhs
	return dst
}

// solveLinear runs Gauss-Jordan elimination over all equations and returns
// every location the system pins down to a single point.
func solveLinear(eqs []equation) map[string][2]*big.Rat {
	pivots := make(map[string]*equation)

	for i := range eqs {
		e := cloneEq(&eqs[i])
		reduce(e, pivots)
		if len(e.coeffs) == 0 {
			continue // reduced to 0 == rhs: no new information
		}

		// Pick any surviving variable as this row's pivot and scale it to 1.
		var pv string
		for k := range e.coeffs {
			pv = k
			break
		}
		normalizeEq(e, new(big.Rat).Set(e.coeffs[pv]))

		// Eliminate pv from every existing pivot row (the "-Jordan" half),
		// so each pivot row stays free of other pivots' variables.
		for _, oe := range pivots {
			if co, ok := oe.coeffs[pv]; ok {
				axpy(oe, co, e)
			}
		}
		pivots[pv] = e
	}

	determined := make(map[string][2]*big.Rat)
	for pv, e := range pivots {
		if len(e.coeffs) == 1 { // only pv itself remains -> fully determined
			determined[pv] = e.rhs
		}
	}
	return determined
}

func part1(locInst map[string]instr) string {
	location := resolve(locInst, "SHOVEL")
	return fmt.Sprintf("%d,%d", location[0], location[1])
}

func part2(eqs []equation) string {
	// Yeah, so there are too many unknowns to find "X" using the part 1 approach.
	// buuuut, we can combine different instructions, with common unknown, to
	// solve them like equations... Nice.
	// Or not, I didn't have the time or energy to dive that deep into the maths
	// again, and Go libraries and math/big.Rag and whatnot, so when I realized
	// I needed that, I asked my awesome clanker friend for help so the part2
	// stuff is mostly generated. Yeah, well, It's my life, I do what I want with
	// the time that I have. :)

	solved := solveLinear(eqs)
	p, ok := solved["X"]
	if !ok {
		return "X is undetermined"
	}
	// Both denominators are 1 for a determined point; RatString prints the
	// integer, or a/b if something ever left it fractional (a useful tell).
	return fmt.Sprintf("%s,%s", p[0].RatString(), p[1].RatString())
}
