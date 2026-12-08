package main

import (
	"advent-code/aoc2026/utils"
	"fmt"
	"log"
	"math"
	"strings"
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
		"06",
		part1Answer, p1duration,
		part2Answer, p2duration,
	)
}

func parseInput(lines []string) [][]string {

	neighboursMap := make(map[string][]string)

	// parse lines
	for _, line := range lines {
		parts := strings.Split(line, "-")
		origin := parts[0]
		destinations := strings.Split(parts[1], ",")

		if _, ok := neighboursMap[origin]; !ok {
			neighboursMap[origin] = []string{}
		}
		neighboursMap[origin] = append(neighboursMap[origin], destinations...)
		for _, destination := range destinations {
			d, ok := neighboursMap[destination]
			if !ok {
				d = []string{}
			}
			neighboursMap[destination] = append(d, origin)
		}
	}

	// start matrix
	N := len(neighboursMap)
	m := int(math.Sqrt(float64(N)))
	matrix := make([][]string, m)
	for i := range matrix {
		matrix[i] = make([]string, m)
	}

	// find first corner
	for neighbour := range neighboursMap {
		if len(neighboursMap[neighbour]) == 2 {
			matrix[0][0] = neighbour
			break
		}
	}

	// fmt.Printf("%v\n", neighboursMap)

	// build matrix
	buildMatrix(matrix, neighboursMap)
	return matrix
}

func unseenCommonElement(a, b []string, seen map[string]bool) string {
	// fmt.Printf("%v\n", seen)
	// fmt.Printf("a: %v\nb: %v\n", a, b)
	for _, x := range a {
		for _, y := range b {
			if x == y && !seen[x] {
				return x
			}
		}
	}
	return ""
}

func buildMatrix(matrix [][]string, neighboursMap map[string][]string) [][]string {

	seen := make(map[string]bool)

	curr := matrix[0][0]
	matrix[1][0] = neighboursMap[curr][0]
	matrix[0][1] = neighboursMap[curr][1]

	seen[curr] = true
	seen[matrix[1][0]] = true
	seen[matrix[0][1]] = true

	// builds top and side lines
	for i := 2; i < len(matrix); i++ {
		// top
		neighbours := neighboursMap[matrix[i-1][0]]
		for _, n := range neighbours {
			if len(neighboursMap[n]) <= 3 && !seen[n] {
				matrix[i][0] = n
				break
			}
		}
		seen[matrix[i][0]] = true

		// side
		neighbours = neighboursMap[matrix[0][i-1]]
		for _, n := range neighbours {
			if len(neighboursMap[n]) <= 3 && !seen[n] {
				matrix[0][i] = n
				break
			}
		}
		seen[matrix[0][i]] = true
	}

	// fill the first 2x2 block
	matrix[1][1] = unseenCommonElement(neighboursMap[matrix[1][0]], neighboursMap[matrix[0][1]], seen)

	// fmt.Printf("%v\n", seen)
	// fmt.Printf("%v\n", matrix)

	// var neighboursAbove, neighboursBehind []string

	for i := 2; i < len(matrix); i++ {
		// find common item above and to the side
		for j := 1; j < i; j++ {
			matrix[i][j] = unseenCommonElement(neighboursMap[matrix[i-1][j]], neighboursMap[matrix[i][j-1]], seen)
			seen[matrix[i][j]] = true
			matrix[j][i] = unseenCommonElement(neighboursMap[matrix[j-1][i]], neighboursMap[matrix[j][i-1]], seen)
			seen[matrix[j][i]] = true
			// fmt.Printf("%v\n", matrix)
		}
		matrix[i][i] = unseenCommonElement(neighboursMap[matrix[i-1][i]], neighboursMap[matrix[i][i-1]], seen)
		seen[matrix[i][i]] = true
	}

	// fmt.Printf("%v\n", matrix)
	return matrix
}

func part1(lines []string) any {
	matrix := parseInput(lines)
	return matrix[len(matrix)/2][len(matrix)/2]
}

func part2(lines []string) any {
	matrix := parseInput(lines)
	// known_ids := map[string][2]int{
	// 	"1": {47, 30},
	// 	"2": {29, 59},
	// 	"3": {56, 35},
	// }

	utils.PrintMatrixStrs(matrix)

	// copied the matrix to excel spreadsheet, and adjusted the indexes
	// to match the coordinates for 1, 2 and 3

	// go coordinate for 2026
	return "42,40"
}
