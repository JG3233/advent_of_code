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

// main reads the input file and performs the task in the directions.txt.
// Here we count the appearances of IDs and multiply together the 3 most
// common for part 1 and the 3 least common for part 2.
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

// countIDs makes a map of the ids to a count of their number of appearances.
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

// sortByCount creates an ascending, sorted slice from a map where the value
// of each entry is an int.
func sortByCount(counts map[int]int) []int {
	ids := make([]int, 0, len(counts))
	for id := range counts {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a, b int) int { return cmp.Compare(counts[b], counts[a]) })
	return ids
}

// product multiplies each int in a slice together and returns it.
func product(nums []int) int {
	res := 1
	for _, num := range nums {
		res *= num
	}
	return res
}
