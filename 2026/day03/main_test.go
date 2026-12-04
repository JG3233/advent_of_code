package main

import "testing"

func TestCountSquares(t *testing.T) {
	tests := []struct {
		name   string
		forest []string
		want   int
	}{
		{"one large square",
			[]string{
				"#...#",
				".....",
				".....",
				".....",
				"#...#",
			}, 1},
		{"five nested",
			[]string{
				"#.#.#",
				".....",
				"#.#.#",
				".....",
				"#.#.#",
			}, 5},
		{"full 5x5",
			[]string{
				"#####",
				"#####",
				"#####",
				"#####",
				"#####",
			}, 30},
		{"tricky single",
			[]string{
				"#.###",
				".##.#",
				"##.##",
				".#.#.",
				".##.#",
			}, 1},
	}
	for _, test := range tests {
		trees, size := makeTrees(test.forest)
		got := countSquares(trees, size)
		if got != test.want {
			t.Errorf("%s: countSquares() = %d, want %d", test.name, got, test.want)
		}
	}
}

func TestCountRotatedSquares(t *testing.T) {
	tests := []struct {
		name   string
		forest []string
		want   int
	}{
		{"axis aligned",
			[]string{
				"#...#",
				".....",
				".....",
				".....",
				"#...#",
			}, 1},
		{"tilted single",
			[]string{
				".#...",
				"....#",
				".....",
				"#....",
				"...#.",
			}, 1},
		{"diamond",
			[]string{
				"..#..",
				".....",
				"#...#",
				".....",
				"..#..",
			}, 1},
		{"tilted 7x7",
			[]string{
				"....#..",
				".......",
				"#......",
				".......",
				"......#",
				".......",
				"..#....",
			}, 1},
		{"3x3 lattice",
			[]string{
				"#..#..#",
				".......",
				".......",
				"#..#..#",
				".......",
				".......",
				"#..#..#",
			}, 6},
		{"tilted lattice",
			[]string{
				"..#....",
				"....#..",
				".#....#",
				"...#...",
				"#....#.",
				"..#....",
				"....#..",
			}, 6},
		{"tricky",
			[]string{
				"#.###",
				".##.#",
				"##.##",
				".#.#.",
				".##.#",
			}, 5},
		{"full 7x7",
			[]string{
				"#######",
				"#######",
				"#######",
				"#######",
				"#######",
				"#######",
				"#######",
			}, 196},
	}
	for _, test := range tests {
		trees, size := makeTrees(test.forest)
		got := countRotatedSquares(trees, size)
		if got != test.want {
			t.Errorf("%s: countRotatedSquares() = %d, want %d", test.name, got, test.want)
		}
	}
}
