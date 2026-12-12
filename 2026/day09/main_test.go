package main

import "testing"

func TestPart1(t *testing.T) {
	tests := []struct {
		name  string
		board []string
		want  int
	}{
		{
			name: "deduction example",
			board: []string{
				"...#..",
				"......",
				"F...F.",
				"L..7..",
				"......",
				"...#..",
			},
			want: 290521,
		},
		{
			name: "tiny loop",
			board: []string{
				"F-7",
				"|#|",
				"L-J",
			},
			want: 50104,
		},
		{
			name: "larger board",
			board: []string{
				"..........",
				".|.F..|...",
				"..|....-..",
				"...L.F-..J",
				"L...#...-.",
				".....-...|",
				"..7#L..|..",
				"|.........",
				"..||..-.-.",
				"..........",
			},
			want: 1853455,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := part1(test.board)
			if got != test.want {
				t.Errorf("part1() = %d, want %d", got, test.want)
			}
		})
	}
}
