package main

import (
	"bufio"
	"bytes"
	"fmt"
	"image"
	"iter"
	"log"
	"os"
)

const TreeByte byte = '#'

type ForestMap [][]byte

// Top left = (0, 0)
// X = col, Y = row
func (fm ForestMap) At(x, y int) byte {
	return fm[y][x]
}

func (fm ForestMap) ContainsSquare(p1, p2 image.Point) bool {
	// taking the vector between P1 and P2, then rotating 90 deg clockwise
	dx := p2.X - p1.X
	dy := p2.Y - p1.Y

	rotDx := -dy
	rotDy := dx

	// check from P1 and P2 if points exist when adding the rotation vec
	return fm.InBounds(p1.X+rotDx, p1.Y+rotDy) &&
		fm.InBounds(p2.X+rotDx, p2.Y+rotDy) &&
		fm.At(p1.X+rotDx, p1.Y+rotDy) == TreeByte &&
		fm.At(p2.X+rotDx, p2.Y+rotDy) == TreeByte
}

func (fm ForestMap) InBounds(x, y int) bool {
	return y >= 0 && y < len(fm) && x >= 0 && x < len(fm[y])
}

func (fm ForestMap) TreePoints() iter.Seq[image.Point] {
	return func(yield func(image.Point) bool) {
		for y := range len(fm) {
			for x := range len(fm[y]) {
				if fm.At(x, y) == TreeByte {
					if !yield(image.Point{
						X: x,
						Y: y,
					}) {
						return
					}
				}
			}
		}
	}
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	defer file.Close()

	forestMap := make(ForestMap, 141)

	scanner := bufio.NewScanner(file)
	i := 0
	for scanner.Scan() {
		forestMap[i] = bytes.Clone(scanner.Bytes())
		i += 1
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Part 1 solution: %d\n", gridAlignedCount(forestMap))
	fmt.Printf("Part 2 solution: %d\n", gridUnalignedCount(forestMap))
}

func gridAlignedCount(forestMap ForestMap) int {
	rowPoints := make([]image.Point, 0, 10)
	prevY := -1
	squareCount := 0
	for p := range forestMap.TreePoints() {
		if p.Y != prevY {
			// Check for squares by taking each length between 2 points on the same row
			// And looking for squares starting from the top left point
			if len(rowPoints) > 1 {
				for topLeft := 0; topLeft < len(rowPoints)-1; topLeft++ {
					for topRight := topLeft + 1; topRight < len(rowPoints); topRight++ {
						if forestMap.ContainsSquare(rowPoints[topLeft], rowPoints[topRight]) {
							squareCount += 1
						}
					}
				}
			}

			// clear row points
			rowPoints = rowPoints[:0]
			prevY = p.Y
		}

		rowPoints = append(rowPoints, p)
	}

	return squareCount
}

func gridUnalignedCount(forestMap ForestMap) int {
	points := make([]image.Point, 0, 10)
	squareCount := 0
	for p := range forestMap.TreePoints() {
		points = append(points, p)
	}

	for point1 := 0; point1 < len(points)-1; point1++ {
		for point2 := point1 + 1; point2 < len(points); point2++ {
			if forestMap.ContainsSquare(points[point1], points[point2]) {
				squareCount += 1
			}
		}
	}

	// If a square looks like this
	// ..#.. (p1)
	// ....# (p2)
	// .#... (p3)
	// ...#. (p4)
	// This solution will find that (p1, p2) is a square
	// but also (p2, p4) is a square because both of those find their counterpoints
	// using a 90 deg clockwise rotation
	// (p3, p4) doesn't get counted as it would require a counter-clockwise rotation
	// Must div by 2 to correct for overcounting
	return squareCount / 2
}
