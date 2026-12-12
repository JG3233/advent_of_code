// Day09 solves Advent of Code 2026 day 9: finds forced tiles
// based on the rules and computes the time to build that PCB (part1).
// Part 2 is left open and is a backtracking algorithm to solve for
// a complete single trace loop.
//
// https://adventofcode.com/2026/day/9
package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

type state int

const (
	unknown state = iota
	must
	cant
)

const (
	up = iota
	right
	down
	left
)

var dirs = [4][2]int{
	up:    {-1, 0},
	right: {0, 1},
	down:  {1, 0},
	left:  {0, -1},
}

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	fmt.Println("part1:", part1(lines))
}

// part1 solves a grid for all forced tiles and calculates build time
func part1(lines []string) int {
	grid := getGrid(lines)
	changed := true
	for changed {
		changed = false
		for r := range grid {
			for c := range grid[r] {
				if grid[r][c] == '.' {
					tile, f := forced(grid, r, c)
					if f {
						grid[r][c] = tile
						changed = true
					}
				}
			}
		}
	}
	return manipulateTime(grid)
}

func part2(lines []string) int {
	// solve forced parts of grid
	// backtracking with done and impossible checks
	return 0
}

func getGrid(lines []string) [][]byte {
	var arr [][]byte
	for _, l := range lines {
		arr = append(arr, []byte(l))
	}
	return arr
}

func printGrid(grid [][]byte) {
	for _, row := range grid {
		fmt.Println(string(row))
	}
	fmt.Println()
}

// connects determines if tile has an opening in direction d
func connects(tile byte, d int) bool {
	switch d {
	case up:
		return tile == 'J' || tile == 'L' || tile == '|'
	case down:
		return tile == 'F' || tile == '7' || tile == '|'
	case right:
		return tile == 'F' || tile == 'L' || tile == '-'
	case left:
		return tile == 'J' || tile == '7' || tile == '-'
	}
	return false
}

// forced calculates if a tile is forced and what tile is forced in that location
// forced is 2 categories:
// 2 musts, otherwise
// must + unknown == 2
func forced(grid [][]byte, r int, c int) (byte, bool) {
	var possible [4]state
	mCt := 0
	uCt := 0
	for i, d := range dirs {
		nr, nc := r+d[0], c+d[1]
		if nr < 0 || nr >= len(grid) || nc < 0 || nc >= len(grid[0]) ||
			grid[nr][nc] == '#' {
			possible[i] = cant
		} else if connects(grid[nr][nc], (i+2)%4) {
			possible[i] = must
			mCt++
		} else if grid[nr][nc] == '.' {
			possible[i] = unknown
			uCt++
		} else {
			possible[i] = cant
		}
	}

	if mCt == 2 {
		for i := range possible {
			if possible[i] == unknown {
				possible[i] = cant
				uCt--
			}
		}
	}

	if mCt+uCt == 2 {
		return determineTile(possible), true
	}
	return 0, false

}

// determineTile returns the tile for a forced location
func determineTile(possible [4]state) byte {
	var openDirs [4]bool
	for i, d := range possible {
		if d == must || d == unknown {
			openDirs[i] = true
		}
	}
	switch {
	case openDirs[up] && openDirs[left]:
		return 'J'
	case openDirs[up] && openDirs[down]:
		return '|'
	case openDirs[up] && openDirs[right]:
		return 'L'
	case openDirs[right] && openDirs[left]:
		return '-'
	case openDirs[down] && openDirs[left]:
		return '7'
	case openDirs[down] && openDirs[right]:
		return 'F'
	default:
		return 0
	}
}

// manipulateTime returns the time in microseconds based on the solved grid
func manipulateTime(grid [][]byte) int {
	micros := 0
	for r := range grid {
		for c := range grid[r] {
			factor := 1 + r + 1000*c
			value := 0
			switch grid[r][c] {
			case '|':
				value = 2
			case '-':
				value = 3
			case 'F':
				value = 5
			case '7':
				value = 7
			case 'L':
				value = 11
			case 'J':
				value = 13
			}
			micros += factor * value
		}
	}
	return micros
}
