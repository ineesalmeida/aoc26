package main

import (
	"advent-code/aoc2026/utils"
	"fmt"
	"log"
	"math/big"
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

	return combineStatements(statements), positions
}

func combineStatements(statements []coordStatement) []coordStatement {
	seen := make(map[coordStatement]bool, len(statements))
	for _, statement := range statements {
		seen[statement] = true
	}

	addDelta := func(origin, from string, dx, dy int) {
		if origin == from {
			return
		}
		statement := coordStatement{
			origin: origin, typeStatement: DELTA_FROM, from: from, dx: dx, dy: dy,
		}
		if !seen[statement] {
			seen[statement] = true
			statements = append(statements, statement)
		}
	}

	combineBetweenAndDelta := func(between, delta coordStatement) {
		dx, dy := delta.dx, delta.dy
		if delta.origin == between.between_second && delta.from == between.between_first {
			dx, dy = -dx, -dy
		} else if delta.origin != between.between_first || delta.from != between.between_second {
			return
		}
		// An odd offset cannot be represented as an integer offset from the midpoint.
		if dx%2 != 0 || dy%2 != 0 {
			return
		}
		addDelta(between.origin, between.between_first, -dx/2, -dy/2)
		addDelta(between.origin, between.between_second, dx/2, dy/2)
	}

	originalCount := len(statements)
	for i := 0; i < originalCount; i++ {
		for j := i + 1; j < originalCount; j++ {
			first, second := statements[i], statements[j]
			switch {
			case first.typeStatement == DELTA_FROM && second.typeStatement == DELTA_FROM:
				if first.from == second.from {
					addDelta(first.origin, second.origin, first.dx-second.dx, first.dy-second.dy)
				}
				if first.origin == second.origin {
					addDelta(first.from, second.from, second.dx-first.dx, second.dy-first.dy)
				}
				if first.origin == second.from {
					addDelta(second.origin, first.from, first.dx+second.dx, first.dy+second.dy)
				}
				if first.from == second.origin {
					addDelta(first.origin, second.from, first.dx+second.dx, first.dy+second.dy)
				}
			case first.typeStatement == BETWEEN && second.typeStatement == DELTA_FROM:
				combineBetweenAndDelta(first, second)
			case first.typeStatement == DELTA_FROM && second.typeStatement == BETWEEN:
				combineBetweenAndDelta(second, first)
			case first.typeStatement == BETWEEN && second.typeStatement == BETWEEN:
				if (first.between_first == second.between_first && first.between_second == second.between_second) ||
					(first.between_first == second.between_second && first.between_second == second.between_first) {
					addDelta(first.origin, second.origin, 0, 0)
				}
			}
		}
	}
	return statements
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
			// fmt.Printf("Both positions are known!")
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
			// fmt.Printf("All positions are known!")
			return true
		}
	}

	return false
}

type equation struct {
	coefficients map[string]*big.Rat
	x, y         *big.Rat
}

func solvePosition(name string, statements []coordStatement, positions map[string]simpleCoord) (simpleCoord, error) {
	if position, ok := positions[name]; ok {
		return position, nil
	}

	pivots := make(map[string]equation)
	for _, statement := range statements {
		row := equation{coefficients: make(map[string]*big.Rat), x: new(big.Rat), y: new(big.Rat)}
		addTerm := func(variable string, coefficient int64) {
			factor := big.NewRat(coefficient, 1)
			if position, ok := positions[variable]; ok {
				row.x.Sub(row.x, new(big.Rat).Mul(factor, big.NewRat(int64(position.X), 1)))
				row.y.Sub(row.y, new(big.Rat).Mul(factor, big.NewRat(int64(position.Y), 1)))
			} else {
				value := new(big.Rat).Set(factor)
				if previous, ok := row.coefficients[variable]; ok {
					value.Add(value, previous)
				}
				if value.Sign() == 0 {
					delete(row.coefficients, variable)
				} else {
					row.coefficients[variable] = value
				}
			}
		}

		switch statement.typeStatement {
		case DELTA_FROM:
			row.x.SetInt64(int64(statement.dx))
			row.y.SetInt64(int64(statement.dy))
			addTerm(statement.origin, 1)
			addTerm(statement.from, -1)
		case BETWEEN:
			addTerm(statement.origin, 2)
			addTerm(statement.between_first, -1)
			addTerm(statement.between_second, -1)
		default:
			return simpleCoord{}, fmt.Errorf("unknown statement type: %v", statement.typeStatement)
		}

		for len(row.coefficients) > 0 {
			var pivot string
			for variable := range row.coefficients {
				if pivot == "" || variable < pivot {
					pivot = variable
				}
			}
			factor := new(big.Rat).Set(row.coefficients[pivot])
			if previous, ok := pivots[pivot]; ok {
				for variable, coefficient := range previous.coefficients {
					value := new(big.Rat).Mul(factor, coefficient)
					if current, exists := row.coefficients[variable]; exists {
						value.Sub(current, value)
					} else {
						value.Neg(value)
					}
					if value.Sign() == 0 {
						delete(row.coefficients, variable)
					} else {
						row.coefficients[variable] = value
					}
				}
				row.x.Sub(row.x, new(big.Rat).Mul(factor, previous.x))
				row.y.Sub(row.y, new(big.Rat).Mul(factor, previous.y))
			} else {
				for variable, coefficient := range row.coefficients {
					row.coefficients[variable] = new(big.Rat).Quo(coefficient, factor)
				}
				row.x.Quo(row.x, factor)
				row.y.Quo(row.y, factor)
				pivots[pivot] = row
				break
			}
		}
		if len(row.coefficients) == 0 && (row.x.Sign() != 0 || row.y.Sign() != 0) {
			return simpleCoord{}, fmt.Errorf("position statements are inconsistent")
		}
	}

	// Substitute pivot equations until the requested position has no unknown terms.
	terms := map[string]*big.Rat{name: big.NewRat(1, 1)}
	x, y := new(big.Rat), new(big.Rat)
	for len(terms) > 0 {
		var variable string
		for candidate := range terms {
			if variable == "" || candidate < variable {
				variable = candidate
			}
		}
		factor := terms[variable]
		delete(terms, variable)
		row, ok := pivots[variable]
		if !ok {
			return simpleCoord{}, fmt.Errorf("position %s is not uniquely determined", name)
		}
		x.Add(x, new(big.Rat).Mul(factor, row.x))
		y.Add(y, new(big.Rat).Mul(factor, row.y))
		for other, coefficient := range row.coefficients {
			if other == variable {
				continue
			}
			value := new(big.Rat).Neg(new(big.Rat).Mul(factor, coefficient))
			if previous, exists := terms[other]; exists {
				value.Add(value, previous)
			}
			if value.Sign() == 0 {
				delete(terms, other)
			} else {
				terms[other] = value
			}
		}
	}

	if !x.IsInt() || !y.IsInt() || !x.Num().IsInt64() || !y.Num().IsInt64() {
		return simpleCoord{}, fmt.Errorf("position %s is not representable as integer coordinates", name)
	}
	x64, y64 := x.Num().Int64(), y.Num().Int64()
	if int64(int(x64)) != x64 || int64(int(y64)) != y64 {
		return simpleCoord{}, fmt.Errorf("position %s is outside the integer range", name)
	}
	return simpleCoord{X: int(x64), Y: int(y64)}, nil
}

func part2(lines []string) any {
	statement_queue, positions := parsePositionStatements(lines)
	fmt.Printf("Positions: %v\nStatement stack: %v\n", len(positions), len(statement_queue))
	// fmt.Printf("Initial positions: %v\n", positions)
	// fmt.Printf("Statements: %v\n", statement_queue)
	unresolved := 0

	// parse statement stack
	for len(statement_queue) > 0 && unresolved < len(statement_queue) {
		if x, found := positions["X"]; found {
			return fmt.Sprintf("%d,%d", x.X, x.Y)
		}
		statement := statement_queue[0]
		statement_queue = statement_queue[1:]
		fmt.Printf("Processing statement: %v; length statements: %d\n; length positions: %d\n", statement, len(statement_queue), len(positions))

		// parse statement: if we dont have all the necessary info, readd to the stack
		if !statementParse(statement, positions) {
			statement_queue = append(statement_queue, statement)
			unresolved++
		} else {
			unresolved = 0
		}
	}

	x, err := solvePosition("X", statement_queue, positions)
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("%d,%d", x.X, x.Y)
}
