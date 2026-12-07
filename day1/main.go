package main

import (
	"advent-code/aoc2026/utils"
	"fmt"
	"log"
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
		"01",
		part1Answer, p1duration,
		part2Answer, p2duration,
	)
}

func part1(lines []string) any {
	id_map := make(map[string]int)

	most_common := ""
	second_most_common := ""
	third_most_common := ""
	for _, id := range lines {
		id_map[id] += 1
	}

	for id, count := range id_map {
		if count > id_map[most_common] {
			third_most_common = second_most_common
			second_most_common = most_common
			most_common = id
		} else if count > id_map[second_most_common] {
			third_most_common = second_most_common
			second_most_common = id
		} else if count > id_map[third_most_common] {
			third_most_common = id
		}
	}

	i, _ := strconv.Atoi(most_common)
	j, _ := strconv.Atoi(second_most_common)
	k, _ := strconv.Atoi(third_most_common)

	return i * j * k
}

func part2(lines []string) any {
	id_map := make(map[string]int)

	least_common := ""
	second_least_common := ""
	third_least_common := ""
	for _, id := range lines {
		id_map[id] += 1
	}

	for id, count := range id_map {
		if count < id_map[least_common] || least_common == "" {
			third_least_common = second_least_common
			second_least_common = least_common
			least_common = id
		} else if count < id_map[second_least_common] || second_least_common == "" {
			third_least_common = second_least_common
			second_least_common = id
		} else if count < id_map[third_least_common] || third_least_common == "" {
			third_least_common = id
		}
	}

	i, _ := strconv.Atoi(least_common)
	j, _ := strconv.Atoi(second_least_common)
	k, _ := strconv.Atoi(third_least_common)

	return i * j * k
}
