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

type simpleCoord struct {
	X int
	Y int
}

type TypeStatement int

const (
	DELTA_FROM TypeStatement = iota
	BETWEEN
)

type coordStatement struct {
	origin         string
	typeStatement  TypeStatement
	dx             int
	dy             int
	from           string
	between_first  string
	between_second string
}

func parsePositionStatements(lines []string) ([]coordStatement, map[string]simpleCoord) {
	statements := []coordStatement{}
	positions := make(map[string]simpleCoord)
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

		atoi := func(value string) int {
			number, _ := strconv.Atoi(value)
			return number
		}

		// at coords
		_x := reex[positionRE.SubexpIndex("x")]
		_y := reex[positionRE.SubexpIndex("y")]

		// delta
		_dx := reex[positionRE.SubexpIndex("dx")]
		_dy := reex[positionRE.SubexpIndex("dy")]
		_from := reex[positionRE.SubexpIndex("from")]

		//between
		_between_first := reex[positionRE.SubexpIndex("first")]
		_between_second := reex[positionRE.SubexpIndex("second")]

		_typeStatement := DELTA_FROM
		if _x != "" && _y != "" {
			// If statement is coordinates, no need to keep it
			positions[reex[positionRE.SubexpIndex("origin")]] = simpleCoord{
				X: atoi(_x),
				Y: atoi(_y),
			}
			continue
		} else if _dx != "" && _dy != "" {
			_typeStatement = DELTA_FROM
		} else if _between_first != "" && _between_second != "" {
			_typeStatement = BETWEEN
		} else {
			panic(fmt.Sprintf("Invalid statement: %v", line))
		}

		statements = append(statements, coordStatement{
			origin:         reex[positionRE.SubexpIndex("origin")],
			typeStatement:  _typeStatement,
			dx:             atoi(_dx),
			dy:             atoi(_dy),
			from:           _from,
			between_first:  _between_first,
			between_second: _between_second,
		})
	}

	// fmt.Print(positions)
	return statements, positions
}

func statementParse(statement coordStatement, positions map[string]simpleCoord) bool {
	pos, ok := positions[statement.origin]
	if statement.typeStatement == DELTA_FROM {
		// if we have the "from" position, we can calculate the current position
		// if we have the current position but not the from, we can calculate the from position
		_from_pos, _from_ok := positions[statement.from]
		if _from_ok && !ok {
			positions[statement.origin] = simpleCoord{
				X: _from_pos.X + statement.dx,
				Y: _from_pos.Y + statement.dy,
			}
			return true
		} else if ok && !_from_ok {
			positions[statement.from] = simpleCoord{
				X: pos.X - statement.dx,
				Y: pos.Y - statement.dy,
			}
			return true
		} else if ok && _from_ok {
			// both positions are known, nothing to do
			fmt.Printf("Both positions are known!")
			return true
		}
	} else {
		// statement type is between
		_between_first_pos, _between_first_ok := positions[statement.between_first]
		_between_second_pos, _between_second_ok := positions[statement.between_second]

		if _between_first_ok && _between_second_ok && !ok {
			// calculate pos
			positions[statement.origin] = simpleCoord{
				X: (_between_first_pos.X + _between_second_pos.X) / 2,
				Y: (_between_first_pos.Y + _between_second_pos.Y) / 2,
			}
			return true
		} else if _between_first_ok && !_between_second_ok && ok {
			positions[statement.between_second] = simpleCoord{
				X: _between_first_pos.X + (pos.X-_between_first_pos.X)*2,
				Y: _between_first_pos.Y + (pos.Y-_between_first_pos.Y)*2,
			}
			return true
		} else if !_between_first_ok && _between_second_ok && ok {
			positions[statement.between_first] = simpleCoord{
				X: _between_second_pos.X + (pos.X-_between_second_pos.X)*2,
				Y: _between_second_pos.Y + (pos.Y-_between_second_pos.Y)*2,
			}
			return true
		} else if _between_first_ok && _between_second_ok && ok {
			fmt.Printf("All positions are known!")
			return true
		}
	}

	return false
}

func part2(lines []string) any {
	statement_queue, positions := parsePositionStatements(lines)
	fmt.Printf("Positions: %v\nStatement stack: %v\n", len(positions), len(statement_queue))
	fmt.Printf("Initial positions: %v\n", positions)
	fmt.Printf("Statements: %v\n", statement_queue)
	var x simpleCoord

	// parse statement stack
	for len(statement_queue) > 0 {
		statement := statement_queue[0]
		statement_queue = statement_queue[1:]
		// fmt.Printf("Processing statement: %v; length statements: %d\n; length positions: %d\n", statement, len(statement_queue), len(positions))

		// parse statement: if we dont have all the necessary info, readd to the stack
		if !statementParse(statement, positions) {
			statement_queue = append(statement_queue, statement)
		}

		_, found_X := positions["X"]
		if found_X {
			break
		}
	}

	x = positions["X"]
	return fmt.Sprintf("%d,%d", x.X, x.Y)
}
