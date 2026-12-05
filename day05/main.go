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

	start := time.Now()
	fmt.Println("Part 1:", part1(input), time.Since(start))

	start = time.Now()
	fmt.Println("Part 2:", part2(input), time.Since(start))
}

type funct struct {
	button string
	a      int
	b      int
}

func getFunctions(input string) []funct {
	buttons := strings.SplitSeq(input, " ")

	var functions []funct

	var (
		// [A]
		reAppend = regexp.MustCompile(`^\[(\d+)\]$`)
		// [*A]
		reMultiply = regexp.MustCompile(`^\[\*(\d+)\]$`)
		// [/A]
		reDivide = regexp.MustCompile(`^\[\/(\d+)\]$`)
		// [A->B]
		reReplace = regexp.MustCompile(`^\[(\d+)->(\d+)\]$`)
	)

	for button := range buttons {
		switch button {
		case "[oct]":
			functions = append(functions, funct{button: "oct"})
		case "[bksp]":
			functions = append(functions, funct{button: "bksp"})
		default:
			appendBtn := reAppend.FindStringSubmatch(button)
			if appendBtn != nil {
				a, _ := strconv.Atoi(appendBtn[1])
				functions = append(functions, funct{button: "append", a: a})
				continue
			}

			multiplyBtn := reMultiply.FindStringSubmatch(button)
			if multiplyBtn != nil {
				a, _ := strconv.Atoi(multiplyBtn[1])
				functions = append(functions, funct{button: "multiply", a: a})
				continue
			}

			divideBtn := reDivide.FindStringSubmatch(button)
			if divideBtn != nil {
				a, _ := strconv.Atoi(divideBtn[1])
				functions = append(functions, funct{button: "divide", a: a})
				continue
			}

			replaceBtn := reReplace.FindStringSubmatch(button)
			if replaceBtn != nil {
				a, _ := strconv.Atoi(replaceBtn[1])
				b, _ := strconv.Atoi(replaceBtn[2])
				functions = append(functions, funct{button: "replace", a: a, b: b})
				continue
			}
		}

	}
	return functions
}

func buttonPress(display int, f funct) int {
	/*
		   [A]:    When pressed, appends A to the displayed value. (If the displayed value was 0, it is replaced with A instead.) So, if the screen currently
		           shows 0, pushing [3] once would change the value to 3, and pushing it a second time would change the value to 33.
		   [*A]:   When pressed, multiplies the displayed value by A. If the screen currently shows 0, pushing [*11] once would leave the value as 0;
		           if the screen currently shows 123, pushing [*11] would change the value to 1353.
		   [/A]:   When pressed, divides the displayed value by A, rounded down. If the screen currently shows 118, pushing [/7] would change the value to 16;
		           pushing [/7] again would change the value to 2.
		   [A->B]: When pressed, replaces all instances of A in the displayed value with B. If the screen currently shows 101, pushing [1->8] would change the
		           value to 808. If the screen currently shows 0, pushing [0->8] would change the value to 8.
		   [oct]:  When pressed, replaces the displayed value with the digits of its octal representation. If the screen currently shows 123, pushing [oct]
		           would change the value to 173; pushing [oct] a second time would change the value to 255.
		   [bksp]: When pressed, removes the rightmost digit of the displayed value. (If the displayed value only had one digit, the value becomes 0 instead.)
		           If the screen currently shows 26, pushing [bksp] would change the value to 2; pushing [bksp] a second time would change the value to 0,
				   and pushing [bksp] again would leave the value as 0.
	*/

	next := display

	switch f.button {
	case "append":
		// [A]: When pressed, appends A to the displayed value. (If the displayed value was 0, it is replaced with A instead.)
		if next == 0 {
			next = f.a
		} else {
			next, _ = strconv.Atoi(strconv.Itoa(next) + strconv.Itoa(f.a))
		}
	case "multiply":
		// [*A]: When pressed, multiplies the displayed value by A. If the screen currently shows 0, pushing [*11] once would leave the value as 0
		next = next * f.a
	case "divide":
		// [/A]: When pressed, divides the displayed value by A, rounded down
		next = next / f.a
	case "replace":
		// [A->B]: When pressed, replaces all instances of A in the displayed value with B
		displayStr := strconv.Itoa(next)
		old := strconv.Itoa(f.a)
		new := strconv.Itoa(f.b)
		displayStr = strings.ReplaceAll(displayStr, old, new)
		next, _ = strconv.Atoi(displayStr)
	case "oct":
		// [oct]: When pressed, replaces the displayed value with the digits of its octal representation
		displayStr := strconv.FormatInt(int64(next), 8)
		next, _ = strconv.Atoi(displayStr)
	case "bksp":
		// [bksp]: When pressed, removes the rightmost digit of the displayed value. (If the displayed value only had one digit, the value becomes 0 instead.)
		displayStr := strconv.Itoa(next)
		if len(displayStr) > 1 {
			displayStr = displayStr[:len(displayStr)-1]
		} else {
			displayStr = "0"
		}
		next, _ = strconv.Atoi(displayStr)
	}
	if next > 9999 {
		return display
	}
	return next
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
	functions := getFunctions(input)

	// recursive closure (that has access to `functions`)
	var spamPress func(display int, pressesLeft int) map[int]bool
	spamPress = func(display int, pressesLeft int) map[int]bool {
		numbers := make(map[int]bool)
		if pressesLeft == 0 {
			numbers[display] = true
		} else {
			// press each of the buttons from here, and collect the new display values
			for i := range functions {
				newNumbers := spamPress(buttonPress(display, functions[i]), pressesLeft-1)
				for num := range newNumbers {
					numbers[num] = true
				}

			}
		}
		return numbers
	}

	numbers := make(map[int]bool)

	// pressing up to 3 times...
	for numPress := range 3 {
		nums := spamPress(0, numPress+1)
		// collect display values
		for num := range nums {
			numbers[num] = true
		}
	}

	// sum the display values
	sum := 0
	for num := range numbers {
		sum += num
	}

	return sum
}

func part2(input string) int {
	functions := getFunctions(input)

	// the button press is limited to 9999, and we want to find all numbers we can reach
	visited := make([]bool, 10000)

	// starting the queue at display value 0, and it's already reached (though it wont add to the sum)
	queue := []int{0}
	visited[0] = true

	// walk through the queue, press each button for each display number, add new display values to the queue, rock on
	for len(queue) > 0 {
		// pop the queue
		display := queue[0]
		queue = queue[1:]

		// figure out what each button press would do from here
		for _, f := range functions {
			next := buttonPress(display, f)
			// if new display value, mark as seen and add to queue
			if !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}

	// sum the display values
	sum := 0
	for num := range visited {
		if visited[num] {
			sum += num
		}
	}

	return sum
}
