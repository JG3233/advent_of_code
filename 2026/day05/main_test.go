package main

import "testing"

func TestPart1(t *testing.T) {
	got, err := part1("[9] [*9] [/2] [1->9] [oct] [bksp]")
	if err != nil {
		t.Fatalf("part1(example) error: %v", err)
	}
	want := 4268
	if got != want {
		t.Errorf("part1(example) = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	got, err := part2("[9] [*9] [/2] [1->9] [oct] [bksp]")
	if err != nil {
		t.Fatalf("part2(example) error: %v", err)
	}
	want := 35332647
	if got != want {
		t.Errorf("part2(example) = %d, want %d", got, want)
	}
}
