// Day01 solves Advent of Code 2026 day 1: multiply the three most
// common IDs (part 1) and the three least common (part 2).
//
// https://adventofcode.com/2026/day/1
package main

import (
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")

	counts, err := countIDs(lines)
	if err != nil {
		log.Fatal(err)
	}
	ids := sortByCount(counts)
	fmt.Println("part1:", product(ids[:3]))
	fmt.Println("part2:", product(ids[len(ids)-3:]))
}

// countIDs makes a map of the ids to a count of their number of appearances
// and returns an error identifying the first line that isn't an integer.
func countIDs(lines []string) (map[int]int, error) {
	counts := make(map[int]int)
	for i, line := range lines {
		id, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		counts[id]++
	}
	return counts, nil
}

// sortByCount returns the IDs in counts ordered from most to least frequent.
func sortByCount(counts map[int]int) []int {
	ids := make([]int, 0, len(counts))
	for id := range counts {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a, b int) int { return cmp.Compare(counts[b], counts[a]) })
	return ids
}

// product returns the product of nums.
func product(nums []int) int {
	res := 1
	for _, num := range nums {
		res *= num
	}
	return res
}
