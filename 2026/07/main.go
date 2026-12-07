package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
)

type Point struct {
	X, Y int
}

func (p Point) Add(p2 Point) Point {
	return Point{
		p.X + p2.X,
		p.Y + p2.Y,
	}
}

func (p Point) Sub(p2 Point) Point {
	return Point{
		p.X - p2.X,
		p.Y - p2.Y,
	}
}

func (p Point) Div(n int) Point {
	return Point{
		p.X / n,
		p.Y / n,
	}
}

type Instruction struct {
	Point
	Location string
	Kind     string
	A, B     string // locations between, from
}

func main() {
	instructionTable, err := buildInstructionTable()

	if err != nil {
		log.Fatal(err)
	}

	shovelPoint := calcPosition("SHOVEL", instructionTable)
	fmt.Println("Shovel Point", shovelPoint)

	// JBH is between X and WMJVQ
	// X is thus 2x the distance from JBH to WMJVQ
	jbh := calcPosition("JBH", instructionTable)
	wmjvq := calcPosition("WMJVQ", instructionTable)
	delta := jbh.Sub(wmjvq)
	xPoint := jbh.Sub(delta)
	fmt.Println("X Point", xPoint)
}

func buildInstructionTable() (map[string]Instruction, error) {
	file, err := os.Open("input.txt")

	if err != nil {
		return nil, err
	}

	scanner := bufio.NewScanner(file)
	instructions := make(map[string]Instruction)

	// World's worst parser
	instructionRegex := regexp.MustCompile(`^(\w+) is (?:(at) ([+-]?\d+),([+-]?\d+)|([+-]\d+),([+-]\d+) (from) (\w+)|(between) (\w+) and (\w+))$`)
	for scanner.Scan() {
		m := instructionRegex.FindStringSubmatch(scanner.Text())
		if m == nil {
			return nil, fmt.Errorf("Failed to parse %s", scanner.Text())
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
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return instructions, nil
}

func calcPosition(location string, instructionTable map[string]Instruction) Point {
	instruction, ok := instructionTable[location]
	if !ok {
		log.Fatalf("no instruction for location %q", location)
	}

	var point Point
	switch instruction.Kind {
	case "at":
		point = instruction.Point
		fmt.Println(point)
	case "from":
		fromPos := calcPosition(instruction.A, instructionTable)
		point = fromPos.Add(instruction.Point)
	case "between":
		point1 := calcPosition(instruction.A, instructionTable)
		point2 := calcPosition(instruction.B, instructionTable)
		point = point1.Add(point2).Div(2)
	default:
		log.Fatalf("Unreachable: %v", instruction)
	}

	return point
}
