// Day04 solves Advent of Code 2026 day 4: find the minimum number of
// printer instructions to reproduce each barcode (part 1), and the
// whole input joined into one long barcode (part 2).
//
// https://adventofcode.com/2026/day/4
package main

import (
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
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")

	instructions := sumBarcodes(lines)
	bigBarcodeInstructions := countBarcode(strings.Join(lines, ""))
	fmt.Println("part1:", instructions)
	fmt.Println("part2:", bigBarcodeInstructions)
}

// sumBarcodes sums up each instruction count after
// passing individual barcodes to countBarcode.
func sumBarcodes(lines []string) int {
	total := 0
	for _, barcode := range lines {
		total += countBarcode(barcode)
	}
	return total
}

// fits reports whether instructions of length size can produce barcode,
// i.e. no slot contains two different known colors.
func fits(barcode string, size int) bool {
	for slot := range size {
		knownDigit := byte('?')
		for i := slot; i < len(barcode); i += size {
			c := barcode[i]
			if c == '?' {
				continue
			}
			if knownDigit != '?' && c != knownDigit {
				return false
			}
			knownDigit = c
		}
	}
	return true
}

// countBarcode determines the minimum number of instructions
// that would satisfy the given barcode.
func countBarcode(barcode string) int {
	for size := 1; size <= len(barcode); size++ {
		if fits(barcode, size) {
			return size
		}
	}
	return len(barcode)
}
