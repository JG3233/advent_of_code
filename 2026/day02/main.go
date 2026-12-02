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

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	program := bytes.TrimSpace(data)
	dist, err := part1(program)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("part1:", dist)
}

// part1 totals a robot distance by stepping through each instruction.
func part1(program []byte) (int, error) {
	const pattern = "roygbv"
	const patternLen = len(pattern)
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
