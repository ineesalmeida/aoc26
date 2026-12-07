package main

import (
	"advent-code/aoc2026/utils"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"time"
)

func main() {
	lines, err := utils.FileToLines("input.txt")
	if err != nil {
		log.Fatalf("[!] %s\n", err)
	}

	p1start := time.Now()
	part1Answer := part1(lines)
	p1duration := time.Since(p1start)

	p2start := time.Now()
	part2Answer := part2(lines)
	p2duration := time.Since(p2start)

	fmt.Printf("[+] day %s\n> part 1: %d (%s)\n> part 2: %d (%s)\n",
		"07",
		part1Answer, p1duration,
		part2Answer, p2duration,
	)
}

type Coord struct {
	has_coords bool
	X          int
	Y          int
	has_delta  bool
	Xdelta     int
	Ydelta     int
	between    bool
	related_to []string
}

func find(name string, positions map[string]Coord) Coord {
	coord, _ := positions[name]
	if !coord.has_coords {
		// find which these are related to
		if coord.has_delta {
			from := coord.related_to[0]
			relatedCoord := find(from, positions)
			coord.X = relatedCoord.X + coord.Xdelta
			coord.Y = relatedCoord.Y + coord.Ydelta
		} else if coord.between {
			first := coord.related_to[0]
			second := coord.related_to[1]
			firstCoord := find(first, positions)
			secondCoord := find(second, positions)
			coord.X = (firstCoord.X + secondCoord.X) / 2
			coord.Y = (firstCoord.Y + secondCoord.Y) / 2
		}
	}
	return coord
}

func parsePositions(lines []string) map[string]Coord {
	positions := make(map[string]Coord)
	var positionRE = regexp.MustCompile(
		`^(?P<origin>[A-Z]+) is (?:` +
			`at (?P<x>-?\d+),(?P<y>-?\d+)|` +
			`(?P<dx>[+-]\d+),(?P<dy>[+-]\d+) from (?P<from>[A-Z]+)|` +
			`between (?P<first>[A-Z]+) and (?P<second>[A-Z]+))$`,
	)
	for _, line := range lines {
		if line == "" {
			continue
		}
		reex := positionRE.FindStringSubmatch(line)

		parseCapture := func(name string) int {
			value := reex[positionRE.SubexpIndex(name)]
			if value == "" {
				return -999999999999999999
			}
			number, _ := strconv.Atoi(value)
			return number
		}
		_from := []string{reex[positionRE.SubexpIndex("from")]}

		_between := false
		if reex[positionRE.SubexpIndex("first")] != "" {
			_between = true
			_from = []string{reex[positionRE.SubexpIndex("first")], reex[positionRE.SubexpIndex("second")]}
		}

		positions[reex[positionRE.SubexpIndex("origin")]] = Coord{
			has_coords: parseCapture("x") != -999999999999999999 || parseCapture("y") != -999999999999999999,
			X:          parseCapture("x"),
			Y:          parseCapture("y"),
			has_delta:  parseCapture("dx") != -999999999999999999 || parseCapture("dy") != -999999999999999999,
			Xdelta:     parseCapture("dx"),
			Ydelta:     parseCapture("dy"),
			between:    _between,
			related_to: _from,
		}
	}

	// fmt.Print(positions)
	return positions

}

func part1(lines []string) any {
	positions := parsePositions(lines)
	shovel := find("SHOVEL", positions)
	return fmt.Sprintf("%d,%d", shovel.X, shovel.Y)
}

func part2(lines []string) any {
	positions := parsePositions(lines)
	shovel := find("X", positions)
	return fmt.Sprintf("%d,%d", shovel.X, shovel.Y)
}
