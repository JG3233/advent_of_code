// Day02 solves Advent of Code day 2: determine the distance a robot travels
// along a pattern given a program (part 1).
//
// https://adventofcode.com/2026/day/2
package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"strings"
)

const (
	pattern    = "roygbv"
	patternLen = len(pattern)
)

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	program := bytes.TrimSpace(data)

	dist1, err := part1(program)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("part1:", dist1)

	dist2, err := part2(program)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("part2:", dist2)
}

// part1 totals a robot distance by stepping through each instruction.
func part1(program []byte) (int, error) {
	current := 0
	total := 0

	for i, c := range program {
		dest := strings.IndexByte(pattern, c)
		if dest == -1 {
			return 0, fmt.Errorf("invalid instruction %q at position %d", c, i)
		}

		if dest == current {
			total += patternLen
		} else {
			total += (dest - current + patternLen) % patternLen
		}
		current = dest
	}

	return total, nil
}

// countColors makes a map of each index (color in a pattern) to a count in the program.
func countColors(program []byte) (map[int]int, error) {
	colorMap := make(map[int]int)
	for i, c := range program {
		dest := strings.IndexByte(pattern, c)
		if dest == -1 {
			return nil, fmt.Errorf("invalid instruction %q at position %d", c, i)
		}
		colorMap[dest]++
	}
	return colorMap, nil
}

// part2 'rearranges' the colors in the robot's program so that
// each color causes the robot to move as far as possible.
func part2(program []byte) (int, error) {
	current := 0
	total := 0

	// first, identify colors and their counts
	colorMap, err := countColors(program)
	if err != nil {
		return 0, err
	}
	// second, take the color with the biggest diff and decrement it until all are gone
	for range len(program) {
		for k := range patternLen {
			target := (current - k + patternLen) % patternLen
			if colorMap[target] > 0 {
				total += patternLen - k
				colorMap[target]--
				current = target
				break
			}
		}
	}
	return total, nil
}
