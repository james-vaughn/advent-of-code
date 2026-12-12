package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"strconv"
)

type Instruction struct {
	Left, Right string
	Op          func(int64, int64) int64
	Conditional func(int64) bool
}

var programInstructions []Instruction

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	defer file.Close()

	if err := parseProgram(file); err != nil {
		log.Fatal(err)
	}

	part1 := runProgram(2026)
	fmt.Printf("Solution part 1: %d\n", part1)
}

func parseProgram(reader io.Reader) error {
	parseRegex := regexp.MustCompile(`^acc = (acc|-?\d+) ([+-]) (acc|-?\d+)(?: if acc ([<>]) (-?\d+))?$`)

	scanner := bufio.NewScanner(reader)

	for scanner.Scan() {
		line := scanner.Text()

		instruction := Instruction{
			Conditional: PassThrough,
		}

		m := parseRegex.FindStringSubmatch(line)
		if m == nil {
			return fmt.Errorf("invalid instruction: %q", line)
		}

		instruction.Left = m[1]
		instruction.Right = m[3]

		if m[2] == "+" {
			instruction.Op = Add
		} else {
			instruction.Op = Sub
		}

		if m[4] != "" {
			limit, err := strconv.ParseInt(m[5], 10, 64)
			if err != nil {
				return err
			}

			if m[4] == ">" {
				instruction.Conditional = GreaterThan(limit)
			} else {
				instruction.Conditional = LessThan(limit)
			}
		}

		programInstructions = append(programInstructions, instruction)
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	return nil
}

func runProgram(start int64) int64 {
	acc := start

	for _, instruction := range programInstructions {
		var left, right int64

		if instruction.Left == "acc" {
			left = acc
		} else {
			left, _ = strconv.ParseInt(instruction.Left, 10, 64)
		}

		if instruction.Right == "acc" {
			right = acc
		} else {
			right, _ = strconv.ParseInt(instruction.Right, 10, 64)
		}

		if instruction.Conditional(acc) {
			acc = instruction.Op(left, right)
		}
	}
	return acc
}

func Add(left, right int64) int64 {
	return left + right
}

func Sub(left, right int64) int64 {
	return left - right
}

func PassThrough(acc int64) bool {
	return true
}

func GreaterThan(limit int64) func(int64) bool {
	return func(acc int64) bool {
		return acc > limit
	}
}

func LessThan(limit int64) func(int64) bool {
	return func(acc int64) bool {
		return acc < limit
	}
}
