package main

import (
	"advent-code/aoc2025/utils"
	"fmt"
	"log"
	"time"
)

func main() {
	lines, err := utils.FileToLines("input.txt")
	if err != nil {
		log.Fatalf("[!] %s\n", err)
	}

	p1start := time.Now()
	part1Answer := part1(lines[0])
	p1duration := time.Since(p1start)

	p2start := time.Now()
	part2Answer := part2(lines[0])
	p2duration := time.Since(p2start)

	fmt.Printf("[+] day %s\n> part 1: %d (%s)\n> part 2: %d (%s)\n",
		"02",
		part1Answer, p1duration,
		part2Answer, p2duration,
	)
}

func part1(line string) any {
	distance := 0

	pattern := map[rune]int{
		'r': 1,
		'o': 2,
		'y': 3,
		'g': 4,
		'b': 5,
		'v': 6,
	}

	curr := 'r'
	for _, char := range line {
		fmt.Printf("%c\n", char)
		_dist := pattern[char] - pattern[curr]
		if _dist <= 0 {
			_dist += 6
		}
		distance += _dist
		curr = char
	}

	return distance
}

func part2(line string) any {
	distance := 0
	order := []rune{'r', 'v', 'b', 'g', 'y', 'o'}

	color_map := make(map[rune]int)
	for _, char := range line {
		color_map[char] += 1
	}

	pattern := map[rune]int{
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
		'r': 6,
	}

	curr := 'r'
	for _, color := range order {
		if color_map[color] > 0 {
			// initial step
			_dist := pattern[color] - pattern[curr]
			if _dist <= 0 {
				_dist += 6
			}
			distance += _dist

			distance += (color_map[color] - 1) * 6
			curr = color
		}
	}

	return distance
}

//
// r (6), vvv (5 + 6 + 6), b (4), g (3) = 36
