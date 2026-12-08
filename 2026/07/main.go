package main

import (
	"bufio"
	"fmt"
	"log"
	"math/big"
	"os"
	"regexp"
	"strconv"

	"github.com/james-vaughn/advent-of-code/utils"
)

type Instruction struct {
	utils.Point
	Location string
	Kind     string
	A, B     string // locations between, from
}

func main() {
	instructionTable, instructionList, err := buildInstructionTable()

	if err != nil {
		log.Fatal(err)
	}

	shovelPoint := calcPosition("SHOVEL", instructionTable)
	fmt.Println("Shovel Point", shovelPoint)

	xPoint, ok := reversePositionCalc("X", instructionList)
	if !ok {
		log.Fatal("Failed to find X")
	}
	fmt.Println("X Point", xPoint)
}

func buildInstructionTable() (map[string]Instruction, []Instruction, error) {
	file, err := os.Open("input.txt")

	if err != nil {
		return nil, nil, err
	}

	scanner := bufio.NewScanner(file)
	instructions := make(map[string]Instruction)
	var instructionList []Instruction

	// World's worst parser
	instructionRegex := regexp.MustCompile(`^(\w+) is (?:(at) ([+-]?\d+),([+-]?\d+)|([+-]\d+),([+-]\d+) (from) (\w+)|(between) (\w+) and (\w+))$`)
	for scanner.Scan() {
		m := instructionRegex.FindStringSubmatch(scanner.Text())
		if m == nil {
			return nil, nil, fmt.Errorf("Failed to parse %s", scanner.Text())
		}

		instruction := Instruction{Location: m[1]}
		switch {
		// different capture groups used for different types of instructions
		// at capture groups
		case m[2] != "":
			instruction.Kind = m[2]
			instruction.X, _ = strconv.Atoi(m[3])
			instruction.Y, _ = strconv.Atoi(m[4])
		// from capture groups
		case m[7] != "":
			instruction.Kind = m[7]
			instruction.X, _ = strconv.Atoi(m[5])
			instruction.Y, _ = strconv.Atoi(m[6])
			instruction.A = m[8]
		// between capture groups
		case m[9] != "":
			instruction.Kind = m[9]
			instruction.A = m[10]
			instruction.B = m[11]
		}

		instructions[instruction.Location] = instruction
		instructionList = append(instructionList, instruction)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return instructions, instructionList, nil
}

func calcPosition(location string, instructionTable map[string]Instruction) utils.Point {
	instruction, ok := instructionTable[location]

	if !ok {
		log.Fatalf("Failed to find instruction %v", instruction)
	}

	var point utils.Point
	switch instruction.Kind {
	case "at":
		point = instruction.Point
	case "from":
		fromPos := calcPosition(instruction.A, instructionTable)
		point = fromPos.Add(instruction.Point)
	case "between":
		point1 := calcPosition(instruction.A, instructionTable)
		point2 := calcPosition(instruction.B, instructionTable)
		point = point1.Add(point2).Div(2)
	default:
		log.Fatalf("Uh oh")
	}

	return point
}

func reversePositionCalc(location string, instructions []Instruction) (utils.Point, bool) {
	x, okX := solveAxis(location, instructions, func(p utils.Point) int { return p.X })
	y, okY := solveAxis(location, instructions, func(p utils.Point) int { return p.Y })
	return utils.Point{X: x, Y: y}, okX && okY
}

type equation struct {
	terms    map[string]*big.Rat
	constant *big.Rat
}

func newEquation(constant int, terms map[string]int64) equation {
	eq := equation{terms: make(map[string]*big.Rat), constant: big.NewRat(int64(constant), 1)}
	for name, coefficient := range terms {
		eq.add(name, big.NewRat(coefficient, 1))
	}
	return eq
}

func (e equation) add(name string, amount *big.Rat) {
	term, ok := e.terms[name]
	if !ok {
		term = new(big.Rat)
		e.terms[name] = term
	}
	term.Add(term, amount)
	if term.Sign() == 0 {
		delete(e.terms, name)
	}
}

func (e equation) eliminate(pivot string, row equation) {
	factor, ok := e.terms[pivot]
	if !ok {
		return
	}
	factor = new(big.Rat).Set(factor)
	for name, coefficient := range row.terms {
		e.add(name, new(big.Rat).Neg(new(big.Rat).Mul(factor, coefficient)))
	}
	e.constant.Sub(e.constant, new(big.Rat).Mul(factor, row.constant))
}

func solveAxis(location string, instructions []Instruction, axis func(utils.Point) int) (int, bool) {
	pivots := make(map[string]equation)

	for _, instruction := range instructions {
		var eq equation
		switch instruction.Kind {
		case "at":
			eq = newEquation(axis(instruction.Point), map[string]int64{instruction.Location: 1})
		case "from":
			eq = newEquation(axis(instruction.Point), map[string]int64{instruction.Location: 1})
			eq.add(instruction.A, big.NewRat(-1, 1))
		case "between":
			eq = newEquation(0, map[string]int64{instruction.Location: 2})
			eq.add(instruction.A, big.NewRat(-1, 1))
			eq.add(instruction.B, big.NewRat(-1, 1))
		}

		for pivot, row := range pivots {
			eq.eliminate(pivot, row)
		}
		if len(eq.terms) == 0 {
			continue
		}

		var pivot string
		for name := range eq.terms {
			pivot = name
			break
		}
		scale := new(big.Rat).Inv(eq.terms[pivot])
		for _, coefficient := range eq.terms {
			coefficient.Mul(coefficient, scale)
		}
		eq.constant.Mul(eq.constant, scale)

		for _, row := range pivots {
			row.eliminate(pivot, eq)
		}
		pivots[pivot] = eq
	}

	target := newEquation(0, map[string]int64{location: 1})
	for pivot, row := range pivots {
		target.eliminate(pivot, row)
	}
	if len(target.terms) != 0 {
		return 0, false
	}

	value := new(big.Rat).Neg(target.constant)
	if !value.IsInt() {
		return 0, false
	}
	return int(value.Num().Int64()), true
}
