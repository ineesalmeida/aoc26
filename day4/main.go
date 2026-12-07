package main

import (
	"advent-code/aoc2026/utils"
	"fmt"
	"log"
	"strings"
	"time"
)

func main() {
	lines, err := utils.FileToLines("test-input.txt")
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
		"04",
		part1Answer, p1duration,
		part2Answer, p2duration,
	)
}

func part1(lines []string) any {
	result := 0
	for _, line := range lines {
		// Trim the line for '?' characters at the start and end
		// They don't make a difference for the minimum instructions calculation
		result += minimumIntructions(trimString(line))
	}
	return result
}

func part2(lines []string) any {
	// merge all lines
	line := strings.Join(lines, "")

	// make map of character with each index where they exist (excluding ?)
	charIndexMap := make(map[rune][]int)

	// Empty subline
	subline := make([]rune, len(line))
	for i, char := range line {
		if char != '?' {
			if _, ok := charIndexMap[char]; !ok {
				// subline at this index should be this char, regardless of what is before
				subline[i] = char
			}
			charIndexMap[char] = append(charIndexMap[char], i)
		}
	}

	// print subline with '?' where there are no characters set
	for i := 0; i < len(subline); i++ {
		if subline[i] == 0 {
			subline[i] = '?'
		}
	}
	fmt.Printf("%s\n", string(subline))

	return 0
}

func trimString(s string) string {
	return strings.Trim(s, "?")
}

func compareStrings(line, subline string) bool {
	// fmt.Printf("Compare string %s with %s\n", line, subline)
	s2 := strings.Repeat(subline, (len(line)/len(subline))+1)[:len(line)]

	for i := 0; i < len(line); i++ {
		if line[i] != s2[i] && line[i] != '?' {
			return false
		}
	}
	// fmt.Printf("%d\n", len(subline))
	return true
}

func getCharOptions(line string) map[rune]struct{} {
	charOptions := make(map[rune]struct{})
	for _, char := range line {
		if char != '?' {
			charOptions[char] = struct{}{}
		}
	}
	return charOptions
}

func minimumIntructions(line string) int {
	if len(line) <= 1 {
		// fmt.Printf("1\n")
		return 1
	}

	charOptions := getCharOptions(line)

	// Grow string and check for repetitions
	queue := []string{line[:1]}
	for len(queue) > 0 {
		subline := queue[0]
		if compareStrings(line, subline) {
			return len(subline)
		}

		// Add next possible sublines
		if line[len(subline)] == '?' {
			for char, _ := range charOptions {
				queue = append(queue, subline+string(char))
			}
		} else {
			queue = append(queue, subline+string(line[len(subline)]))
		}
		queue = queue[1:]
	}

	// fmt.Printf("%d\n", len(line))
	return len(line)
}
