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
	part1Answer := part1(lines)
	p1duration := time.Since(p1start)

	p2start := time.Now()
	part2Answer := part2(lines)
	p2duration := time.Since(p2start)

	fmt.Printf("[+] day %s\n> part 1: %d (%s)\n> part 2: %d (%s)\n",
		"03",
		part1Answer, p1duration,
		part2Answer, p2duration,
	)
}

func part1(lines []string) int {
	// For each item in the matrix, get # and then evaluate if there are squares
	// where that's the left top corner

	square_count := 0

	for i, line := range lines {
		for j, char := range line {
			if char == '#' {
				for k := 1; i+k < len(lines) && j+k < len(line); k++ {
					if lines[i+k][j] == '#' && lines[i][j+k] == '#' && lines[i+k][j+k] == '#' {
						square_count++
					}
				}
			}
		}
	}

	return square_count
}

func part2(lines []string) int {
	// Count the non rotated squares first
	square_count := part1(lines)

	// Count the rotated squares next
	for i, line := range lines {
		for j, char := range line {
			if char == '#' {
				for ki := 1; i+ki < len(lines); ki++ {
					for kj := 1; j+kj < len(line); kj++ {
						// this would be the top right corner of a rotated square
						if lines[i+ki][j+kj] == '#' {
							if i+kj > 0 && j-ki >= 0 && i+ki+kj < len(lines) && j+kj-ki < len(line) && lines[i+kj][j-ki] == '#' && lines[i+ki+kj][j+kj-ki] == '#' {
								square_count++
							}
						}
					}
				}
			}
		}
	}

	return square_count
}

// .#...   i = 0, j = 1, ki = 1, kj = 3 --> i + ki, j + kj; i+kj, j-ki; i+ki+kj, j+kj-ki
// ....#
// .....
// #....
// ...#.
