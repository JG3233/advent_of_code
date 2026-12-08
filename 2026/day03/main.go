// Day03 solves Advent of Code 2026 day 3: count the number of squares
// in a grid of trees.
//
// https://adventofcode.com/2026/day/3
package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

// Point is a row/column coordinate in the grid.
type Point struct {
	R, C int
}

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")

	trees, size := makeTrees(lines)
	squares := countSquares(trees, size)
	rotatedSquares := countRotatedSquares(trees, size)
	fmt.Println("part1:", squares)
	fmt.Println("part2:", rotatedSquares)
}

// makeTrees constructs a map of Points representing where trees
// exist in the grid. Also return grid size for use by square counters.
func makeTrees(lines []string) (map[Point]bool, int) {
	trees := make(map[Point]bool)
	for r, line := range lines {
		for c, ch := range line {
			if ch == '#' {
				trees[Point{r, c}] = true
			}
		}
	}
	return trees, len(lines)
}

// countSquares counts the number of squares in a square grid.
func countSquares(trees map[Point]bool, size int) int {
	squares := 0
	for p := range trees {
		for s := 1; s < size; s++ {
			if trees[Point{p.R + s, p.C}] &&
				trees[Point{p.R, p.C + s}] &&
				trees[Point{p.R + s, p.C + s}] {
				squares++
			}
		}
	}
	return squares
}

// countRotatedSquares counts the number of squares in a square grid
// including those that are rotated, not just axis-aligned.
func countRotatedSquares(trees map[Point]bool, size int) int { // NOSONAR: brute-force puzzle loop
	squares := 0
	for r := 0; r < size; r++ {
		for c := 0; c < size; c++ {
			for boxSize := 1; boxSize < size; boxSize++ {
				for tilt := 0; tilt < boxSize; tilt++ {
					if trees[Point{r, c + tilt}] &&
						trees[Point{r + tilt, c + boxSize}] &&
						trees[Point{r + boxSize, c + boxSize - tilt}] &&
						trees[Point{r + boxSize - tilt, c}] {
						squares++
					}
				}
			}
		}
	}
	return squares
}
