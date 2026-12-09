// Day08 solves Advent of Code 2026 day 8: finds the password
// given a seed, start, and length (part1). Same after massive
// offset for part 2.
//
// https://adventofcode.com/2026/day/8
package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

const offset = 100_000_000_000_000

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	seed, start, length := parseInputs(lines)
	password1 := part1(seed, start, length)
	fmt.Println("part1:", password1)
	password2 := part2(seed, start, length)
	fmt.Println("part2:", password2)
}

func parseInputs(lines []string) (string, int, int) {
	seed := strings.Split(lines[0], " ")[1]
	start := strings.Split(lines[1], " ")[2]
	startNum, err := strconv.Atoi(start)
	if err != nil {
		log.Fatal(err)
	}
	length := strings.Split(lines[2], " ")[2]
	lengthNum, err := strconv.Atoi(length)
	if err != nil {
		log.Fatal(err)
	}
	return seed, startNum, lengthNum
}

// part1 builds the string naively, works like a charm.
func part1(seed string, start int, length int) string {
	built := []byte(seed)
	i := 0
	for len(built) < start+length-1 {
		appendage := slices.Clone(built[i : 2*i+1])
		slices.Reverse(appendage)
		built = append(built, appendage...)
		i++
	}
	return string(built[start-1 : start+length-1])
}

// part2 instead has to find N when the password can be found
// then compute each digit in the password with a function.
func part2(seed string, start int, length int) string {
	password := ""
	for i := offset + start - 1; i < offset+start+length-1; i++ {
		password += calcIndexValue(seed, i)
	}
	return password
}

// calcIndexValue can compute a location in the string on loop N from the seed and N
// 1. find n and the last length
// 2. determine what offset (k) is from the current index by subtracting last length
// 3. use the offset (k) to find the last index (from)
// 4. continue until within seed, that's the letter.
func calcIndexValue(seed string, index int) string {
	for index >= len(seed) {
		n, oldLen := calcN(index, len(seed))
		k := index - oldLen
		from := 2*n - 2 - k
		index = from
	}
	return string(seed[index])
}

// calcN determines which step the index was added in.
func calcN(index int, seedLength int) (int, int) {
	n := 1
	built := seedLength
	for built+n <= index {
		built = built + n
		n++
	}
	return n, built
}
