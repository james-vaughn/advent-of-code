package main

import (
	"fmt"
	"log"
	"os"
	"slices"
)

var WaypointTable = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func main() {
	content, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	input := string(content)
	p1Distance := calcInputDistance(input)
	fmt.Printf("Solution part 1: %d\n", p1Distance)

	p2Input := maxDistanceInput(input)
	p2Distance := calcInputDistance(p2Input)
	fmt.Printf("Solution part 2: %d\n", p2Distance)
}

func calcInputDistance(input string) int {
	distance := 0
	currentWaypoint := 'r'
	for _, nextCheckpoint := range input {
		delta := calcWaypointDistance(currentWaypoint, nextCheckpoint)
		distance += delta
		currentWaypoint = nextCheckpoint
	}

	return distance
}

func calcWaypointDistance(start, end rune) int {
	startVal := WaypointTable[start]
	endVal := WaypointTable[end]
	return (endVal-startVal+5)%6 + 1
}

func maxDistanceInput(input string) string {
	r := []rune(input)
	slices.SortFunc(r, func(a, b rune) int {
		return calcWaypointDistance('r', b) - calcWaypointDistance('r', a)
	})
	return string(r)
}
