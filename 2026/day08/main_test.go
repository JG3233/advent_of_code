package main

import "testing"

func TestPart1(t *testing.T) {
	tests := []struct {
		seed   string
		start  int
		length int
		want   string
	}{
		{"abcde", 60, 8, "dceacbed"},
	}
	for _, test := range tests {
		got := part1(test.seed, test.start, test.length)
		if got != test.want {
			t.Errorf("part1(%s) = %s, want %s", test.seed, got, test.want)
		}
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		seed   string
		start  int
		length int
		want   string
	}{
		{"abcde", 60, 8, "edebcaac"},
	}
	for _, test := range tests {
		got := part2(test.seed, test.start, test.length)
		if got != test.want {
			t.Errorf("part2(%s) = %s, want %s", test.seed, got, test.want)
		}
	}
}
