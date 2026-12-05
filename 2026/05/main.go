package main

import (
	"fmt"
	"strconv"
	"strings"
)

type CalcTree struct {
	Val         int
	Instruction string
	Parent      *CalcTree
	Children    []*CalcTree
}

func (ct *CalcTree) Depth() int {
	if ct == nil || ct.Parent == nil {
		return 0
	}

	return 1 + ct.Parent.Depth()
}

func (ct *CalcTree) Print() {
	if ct == nil {
		return
	}

	fmt.Printf("%d: %d, %s\n", ct.Depth(), ct.Val, ct.Instruction)

	for _, child := range ct.Children {
		child.Print()
	}
}

const MAX_DEPTH = 3

var UNIQUE = make(map[int]struct{}) //set of uniques

func main() {
	_ = BuildCalcTreePart1()

	sum := 0
	for val := range UNIQUE {
		sum += val
	}
	fmt.Printf("Solution part 1: %d\n", sum)

	// Reset
	UNIQUE = make(map[int]struct{})
	sum = 0

	_ = BuildCalcTreePart2()

	for val := range UNIQUE {
		sum += val
	}
	fmt.Printf("Solution part 2: %d\n", sum)
}

func BuildCalcTreePart1() *CalcTree {
	root := &CalcTree{
		Val:         0,
		Instruction: "",
		Children:    make([]*CalcTree, len(instructions)),
	}

	UNIQUE[0] = struct{}{}
	for i, instruction := range instructions {
		child := buildCalcTreePart1(root, instruction)
		root.Children[i] = child
	}
	return root
}

func buildCalcTreePart1(parent *CalcTree, instruction string) *CalcTree {
	depth := parent.Depth()
	if depth >= MAX_DEPTH {
		return nil
	}

	newVal := calcInstruction(parent.Val, instruction)
	UNIQUE[newVal] = struct{}{}

	node := &CalcTree{
		Val:         newVal,
		Instruction: instruction,
		Parent:      parent,
	}

	if depth == MAX_DEPTH {
		return node
	}

	node.Children = make([]*CalcTree, len(instructions))
	for i, instruction := range instructions {
		child := buildCalcTreePart1(node, instruction)
		node.Children[i] = child
	}

	return node
}

func BuildCalcTreePart2() *CalcTree {
	root := &CalcTree{
		Val:         0,
		Instruction: "",
		Children:    make([]*CalcTree, len(instructions)),
	}

	UNIQUE[0] = struct{}{}
	for i, instruction := range instructions {
		child := buildCalcTreePart2(root, instruction)
		root.Children[i] = child
	}

	return root
}

func buildCalcTreePart2(parent *CalcTree, instruction string) *CalcTree {
	newVal := calcInstruction(parent.Val, instruction)

	node := &CalcTree{
		Val:         newVal,
		Instruction: instruction,
		Parent:      parent,
	}

	// Only continue testing instructions if we haven't already seen this number before
	if _, ok := UNIQUE[newVal]; ok {
		return node
	}

	UNIQUE[newVal] = struct{}{}

	node.Children = make([]*CalcTree, len(instructions))
	for i, instruction := range instructions {
		child := buildCalcTreePart2(node, instruction)
		node.Children[i] = child
	}

	return node
}

var instructions = strings.Fields("[0->9] [5] [1->9] [oct] [*7] [bksp] [7] [*9] [/3]")

// I ain't implementing a parser, hardcoding will do
func calcInstruction(val int, instruction string) int {
	var newVal int
	switch instruction {
	case "[0->9]":
		str := strconv.Itoa(val)
		str = strings.ReplaceAll(str, "0", "9")
		newVal, _ = strconv.Atoi(str)
	case "[5]":
		if val == 0 {
			newVal = 5
		}
		newVal = val*10 + 5
	case "[1->9]":
		str := strconv.Itoa(val)
		str = strings.ReplaceAll(str, "1", "9")
		newVal, _ = strconv.Atoi(str)
	case "[oct]":
		octal := strconv.FormatInt(int64(val), 8)
		newVal, _ = strconv.Atoi(octal)
	case "[*7]":
		newVal = val * 7
	case "[bksp]":
		newVal = val / 10
	case "[7]":
		if val == 0 {
			newVal = 7
		}
		newVal = val*10 + 7
	case "[*9]":
		newVal = val * 9
	case "[/3]":
		newVal = val / 3
	default:
		newVal = 0
	}

	if newVal >= 10000 {
		return val
	}

	return newVal
}
