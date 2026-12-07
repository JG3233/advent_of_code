// Day05 solves Advent of Code 2026 day 5: find all total states for
// the microwave display after 3 pushes (part 1) and for an unlimited
// number of presses with the display capped at 4 digits (part 2).
//
// https://adventofcode.com/2026/day/5
package main

import (
	"fmt"
	"log"
	"maps"
	"math"
	"os"
	"strconv"
	"strings"
)

const unlimited = math.MaxInt

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	count1, err := part1(string(data))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("part1:", count1)

	count2, err := part2(string(data))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("part2:", count2)
}

// part1 computes the sum of the results of all possible button pushes for 3 presses.
func part1(data string) (int, error) {
	buttons := strings.Fields(data)
	buttonFuncs, err := parseButtons(buttons)
	if err != nil {
		return 0, err
	}

	total := sum(reachable(buttonFuncs, 3))
	return total, nil
}

// part2 computes the sum of the results of all possible button pushes with a cap.
func part2(data string) (int, error) {
	buttons := strings.Fields(data)
	buttonFuncs, err := parseButtons(buttons)
	if err != nil {
		return 0, err
	}

	for i, btn := range buttonFuncs {
		buttonFuncs[i] = capped(btn)
	}
	total := sum(reachable(buttonFuncs, unlimited))
	return total, nil
}

// reachable computes the reachable states for a slice of buttons and a number of presses.
func reachable(buttons []func(int) int, presses int) map[int]bool {
	possibleNums := make(map[int]bool)
	possibleNums[0] = true
	for range presses {
		next := make(map[int]bool)
		for n := range possibleNums {
			for _, btn := range buttons {
				next[btn(n)] = true
			}
		}
		preLen := len(possibleNums)
		maps.Copy(possibleNums, next)
		if len(possibleNums) == preLen {
			break
		}
	}
	return possibleNums
}

// parseButtons handles all the inputs returns the full slice of funcs.
func parseButtons(buttons []string) ([]func(int) int, error) {
	buttonFuncs := make([]func(int) int, 0, len(buttons))
	for _, b := range buttons {
		btn, err := parseButton(b)
		if err != nil {
			return nil, err
		}
		buttonFuncs = append(buttonFuncs, btn)
	}
	return buttonFuncs, nil
}

// sum adds all valid keys in the map.
func sum(nums map[int]bool) int {
	total := 0
	for e := range nums {
		total += e
	}
	return total
}

// parseButton provides a function given a fancy microwave button.
func parseButton(s string) (func(int) int, error) {
	s = strings.Trim(s, "[]")
	switch {
	case s == "oct":
		return oct(), nil
	case s == "bksp":
		return bksp(), nil
	case strings.HasPrefix(s, "*"):
		a, err := strconv.Atoi(strings.TrimPrefix(s, "*"))
		if err != nil {
			return nil, fmt.Errorf("invalid button %q", s)
		}
		return mul(a), nil
	case strings.HasPrefix(s, "/"):
		a, err := strconv.Atoi(strings.TrimPrefix(s, "/"))
		if err != nil {
			return nil, fmt.Errorf("invalid button %q", s)
		}
		if a == 0 {
			return nil, fmt.Errorf("invalid button %q", s)
		}
		return div(a), nil
	case strings.Contains(s, "->"):
		a, b, _ := strings.Cut(s, "->") // "1->9" → "1", "9"
		if _, err := strconv.Atoi(a); err != nil {
			return nil, fmt.Errorf("invalid button %q", s)
		}
		if _, err := strconv.Atoi(b); err != nil {
			return nil, fmt.Errorf("invalid button %q", s)
		}
		return rep(a, b), nil
	default:
		if _, err := strconv.Atoi(s); err != nil {
			return nil, fmt.Errorf("invalid button %q", s)
		}
		return app(s), nil
	}
}

// oct converts the display to its octal representation.
func oct() func(int) int {
	return func(n int) int {
		octVal := strconv.FormatInt(int64(n), 8)
		decVal, _ := strconv.Atoi(octVal) // octal is only 0-7, so cannot fail to decimal
		return decVal
	}
}

// bksp removes the last digit from the display.
func bksp() func(int) int {
	return func(n int) int {
		return n / 10
	}
}

// mul returns a button that multiplies the display times a digit.
func mul(a int) func(int) int {
	return func(n int) int {
		return n * a
	}
}

// div returns a button that divides the display by a digit.
func div(a int) func(int) int {
	return func(n int) int {
		return n / a
	}
}

// rep replaces each occurence of a with b in the display.
func rep(from string, to string) func(int) int {
	return func(n int) int {
		s := strconv.Itoa(n)
		s = strings.ReplaceAll(s, from, to)
		res, _ := strconv.Atoi(s) // digits validated in parseButton
		return res
	}
}

// app returns a button that appends the digits a to the display.
func app(a string) func(int) int {
	return func(n int) int {
		s := a
		if n != 0 {
			s = strconv.Itoa(n) + a
		}
		res, _ := strconv.Atoi(s) // digits validated in parseButton
		return res
	}
}

// capped enforces that any operation that would force the display
// to go beyond 4 digits instead returns the original value
func capped(btn func(int) int) func(int) int {
	return func(n int) int {
		res := btn(n)
		if res > 9999 {
			return n
		}
		return res
	}
}
