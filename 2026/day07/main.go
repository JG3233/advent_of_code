// Day07 solves Advent of Code 2026 day 7: finds the location of
// SHOVEL (part1) and tries to find X (part2).
//
// NOTE: part2 is not yet solved here. There is more math involved and saving offsets
// but it will require a heavier rewrite (may continue using AI later for my own learning).
//
// https://adventofcode.com/2026/day/7
package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type kind int

const (
	exact    kind = iota // 0: we are given the Point
	offset               // 1: "is -2,+8 from X"
	midpoint             // 2: "is between X and Y"
)

type Point struct {
	X, Y int
}

type Instruction struct {
	name string
	kind kind
	deps []string
	pt   Point
}

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	fmt.Println("part1:", part1(lines))
	fmt.Println("part2:", part2(lines))
}

func part1(lines []string) string {
	instructions, locations := parseInstructions(lines)
	stack := []string{"SHOVEL"}
	for len(stack) > 0 {
		top := stack[len(stack)-1] // peek
		_, ok := locations[top]
		if ok {
			stack = stack[:len(stack)-1] // pop
			continue
		}
		deps := checkDeps(instructions[top], locations)
		if len(deps) > 0 {
			stack = append(stack, deps...)
			continue
		}
		pt, err := solve(instructions[top], locations)
		if err != nil {
			log.Fatalf("solving %q: %v", top, err)
		}
		locations[top] = pt
		stack = stack[:len(stack)-1] // pop
	}
	p := locations["SHOVEL"]
	shovPt := fmt.Sprintf("%d,%d", p.X, p.Y)
	return shovPt
}

// part 2 tries to find X. NOT successful: does determine 303 locations vs 225 in part1
func part2(lines []string) string {
	instructions, locations := parseRelations(lines)
	// for every line in lines, if we only have 1 unknown, solve for it (update between and from)
	for {
		before := len(locations)
		for _, ins := range instructions {
			unknowns := 0
			unknown := ""
			_, ok := locations[ins.name]
			if !ok {
				unknowns++
				unknown = ins.name
			}
			for _, dep := range ins.deps {
				_, ok := locations[dep]
				if !ok {
					unknowns++
					unknown = dep
				}
			}
			if unknowns == 1 {
				pt, err := solveFor(ins, unknown, locations)
				if err != nil {
					log.Fatalf("solving %q: %v", ins.name, err)
				}
				locations[unknown] = pt
			}
		}
		if len(locations) == before {
			break
		}
	}
	p := locations["X"]
	x := fmt.Sprintf("%d,%d", p.X, p.Y)
	return x
}

// parseInstructions creates maps of Instructions and Points from the names.
func parseInstructions(lines []string) (map[string]Instruction, map[string]Point) {
	instructions := make(map[string]Instruction)
	locations := make(map[string]Point)
	for _, line := range lines {
		name, ins, err := parseInstruction(line)
		if err != nil {
			log.Fatal(err)
		}
		if name == "NOOP" {
			continue
		}
		if ins.kind == exact {
			locations[name] = ins.pt
		} else {
			instructions[name] = ins
		}
	}
	return instructions, locations
}

// parseRelations creates a slice of Instructions from the lines.
func parseRelations(lines []string) ([]Instruction, map[string]Point) {
	instructions := []Instruction{}
	locations := make(map[string]Point)
	for _, line := range lines {
		name, ins, err := parseInstruction(line)
		if err != nil {
			log.Fatal(err)
		}
		if name == "NOOP" {
			continue
		}
		if ins.kind == exact {
			locations[name] = ins.pt
		} else {
			instructions = append(instructions, ins)
		}
	}
	return instructions, locations
}

// parseInstruction produces an Instruction for a single line.
func parseInstruction(line string) (string, Instruction, error) {
	words := strings.Split(line, " ")
	if strings.Contains(line, "between") {
		i := Instruction{
			name: words[0],
			kind: midpoint,
			deps: []string{words[3], words[5]},
			pt:   Point{},
		}
		return words[0], i, nil
	} else if strings.Contains(line, "from") {
		parsedPt, err := parsePoint(words[2])
		if err != nil {
			return "", Instruction{}, err
		}
		i := Instruction{
			name: words[0],
			kind: offset,
			deps: []string{words[4]},
			pt:   parsedPt,
		}
		return words[0], i, nil
	} else if strings.Contains(line, "is at") {
		parsedPt, err := parsePoint(words[len(words)-1])
		if err != nil {
			return "", Instruction{}, err
		}
		i := Instruction{
			name: words[0],
			kind: exact,
			deps: []string{},
			pt:   parsedPt,
		}
		return words[0], i, nil
	} else {
		return "NOOP", Instruction{}, fmt.Errorf("cant find instruction on line: %s", line)
	}
}

// parsePoint deduces a Point from a coordinate string.
func parsePoint(s string) (Point, error) {
	coordinates := strings.Split(s, ",")
	x, err := strconv.Atoi(coordinates[0])
	if err != nil {
		return Point{}, err
	}
	y, err := strconv.Atoi(coordinates[1])
	if err != nil {
		return Point{}, err
	}
	return Point{X: x, Y: y}, nil
}

// checkDeps returns only the dependencies without a known location.
func checkDeps(ins Instruction, locations map[string]Point) []string {
	unsolved := []string{}
	for _, dep := range ins.deps {
		_, ok := locations[dep]
		if !ok {
			unsolved = append(unsolved, dep)
		}
	}
	return unsolved
}

// solveFor uses a formula to call calculating functions.
func solveFor(ins Instruction, unknown string, locations map[string]Point) (Point, error) {
	if unknown == ins.name {
		return solve(ins, locations)
	}
	switch ins.kind {
	case offset:
		pt := locations[ins.name]
		dist := ins.pt
		return Point{
			X: pt.X - dist.X,
			Y: pt.Y - dist.Y,
		}, nil
	case midpoint:
		_, ok := locations[ins.deps[0]]
		if ok {
			pt := locations[ins.deps[0]]
			mid := locations[ins.name]
			return Point{
				X: 2*mid.X - pt.X,
				Y: 2*mid.Y - pt.Y,
			}, nil
		} else {
			pt := locations[ins.deps[1]]
			mid := locations[ins.name]
			return Point{
				X: 2*mid.X - pt.X,
				Y: 2*mid.Y - pt.Y,
			}, nil
		}

	default:
		return Point{}, fmt.Errorf("unknown kind %d", ins.kind)
	}
}

// solve determines the Point for a given instruction.
func solve(ins Instruction, locations map[string]Point) (Point, error) {
	switch ins.kind {
	case offset:
		return from(ins, locations), nil
	case midpoint:
		return between(ins, locations), nil
	default:
		return Point{}, fmt.Errorf("unknown kind %d", ins.kind)
	}
}

// between finds a Point from given locations and a 'between' instruction.
func between(ins Instruction, locations map[string]Point) Point {
	pt1 := locations[ins.deps[0]]
	pt2 := locations[ins.deps[1]]
	return Point{
		X: (pt1.X + pt2.X) / 2,
		Y: (pt1.Y + pt2.Y) / 2,
	}
}

// from finds a Point from given locations and a 'from' instruction.
func from(ins Instruction, locations map[string]Point) Point {
	pt := locations[ins.deps[0]]
	dist := ins.pt
	return Point{
		X: pt.X + dist.X,
		Y: pt.Y + dist.Y,
	}
}
