package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"regexp"
)

type LightGraph = map[string][]string

func main() {
	lightGraph := buildLightGraph()

	i := 0
	corners := make([]string, 4)
	cornerDistanceTables := make([]map[string]int, 4)
	for light := range lightGraph {
		if isCorner(light, lightGraph) {
			fmt.Printf("Corner: %s\n", light)
			corners[i] = light
			cornerDistanceTables[i] = distancesToLights(light, lightGraph)
			i += 1
		}
	}

	// Solution part 1
	for light := range lightGraph {
		dist1 := cornerDistanceTables[0][light]
		dist2 := cornerDistanceTables[1][light]
		dist3 := cornerDistanceTables[2][light]
		dist4 := cornerDistanceTables[3][light]
		if dist1 == dist2 && dist2 == dist3 && dist3 == dist4 {
			fmt.Printf("Center at: %s\n", light)
		}
	}

	// Part 2

	// Try to figure out which corner is which
	// Distances from each point 1, 2, 3 to the corner should be equivalent
	// So we should be able to figure out the coordinate of each corner
	// Then using knowledge of where the corners are we can calc the coordinates of 2026
	const point1X = 47
	const point1Y = 30
	const point2X = 29
	const point2Y = 59
	const point3X = 56
	const point3Y = 35

	var cornerTopLeft, cornerTopRight, cornerBottomLeft, cornerBottomRight string
	var topLeftSum, topRightDiff int
	for _, corner := range corners {
		distFromCorner := distancesToLights(corner, lightGraph)
		d1, d2, d3 := distFromCorner["1"], distFromCorner["2"], distFromCorner["3"]

		// check if corner is top left
		// Test (pointX - cornerX) + (pointY - cornerY) = dist
		// In other words cx + cy = -dist + pX + pY for all points
		tl1 := point1X + point1Y - d1
		tl2 := point2X + point2Y - d2
		tl3 := point3X + point3Y - d3

		// try corner as top right
		// Test (cornerX - pointX) + (pointY - cornerY) = dist
		tr1 := d1 + point1X - point1Y
		tr2 := d2 + point2X - point2Y
		tr3 := d3 + point3X - point3Y

		// try corner as bottom left
		// Test (pointX - cornerX) + (cornerY - pointY) = dist
		bl1 := d1 - point1X + point1Y
		bl2 := d2 - point2X + point2Y
		bl3 := d3 - point3X + point3Y

		// try corner as bottom right
		// Test (cornerX - pointX) + (cornerY - pointY) = dist
		br1 := d1 + point1X + point1Y
		br2 := d2 + point2X + point2Y
		br3 := d3 + point3X + point3Y

		switch {
		case allEqual(tl1, tl2, tl3):
			cornerTopLeft = corner
			topLeftSum = tl1
		case allEqual(tr1, tr2, tr3):
			cornerTopRight = corner
			topRightDiff = tr1
		case allEqual(bl1, bl2, bl3):
			cornerBottomLeft = corner
		case allEqual(br1, br2, br3):
			cornerBottomRight = corner
		}
	}

	fmt.Printf("Corners: top left %s, top right %s, bottom left %s, bottom right %s\n",
		cornerTopLeft, cornerTopRight, cornerBottomLeft, cornerBottomRight)

	// Using corner info, solve position of 2026
	topLeftDist := distancesToLights(cornerTopLeft, lightGraph)
	topRightDist := distancesToLights(cornerTopRight, lightGraph)
	side := topLeftDist[cornerTopRight]

	topLeftX := (topLeftSum + topRightDiff - side) / 2
	topLeftY := (topLeftSum - topRightDiff + side) / 2
	topRightX := topLeftX + side
	topRightY := topLeftY

	sum := topLeftDist["2026"] + topLeftX + topLeftY
	diff := topRightDist["2026"] - topRightX + topRightY
	x := (sum - diff) / 2
	y := (sum + diff) / 2

	fmt.Printf("2026 at: %d,%d\n", x, y)
}

func allEqual(a, b, c int) bool {
	return a == b && b == c
}

func buildLightGraph() LightGraph {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	scanner := bufio.NewScanner(file)
	lightGraph := make(LightGraph)
	re := regexp.MustCompile(`\d+`)

	for scanner.Scan() {
		line := scanner.Text()

		matches := re.FindAllString(line, -1)

		for _, match := range matches[1:] {
			// Create bidirectional connection between lights
			lightGraph[matches[0]] = append(lightGraph[matches[0]], match)
			lightGraph[match] = append(lightGraph[match], matches[0])
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return lightGraph
}

func isCorner(light string, lightGraph LightGraph) bool {
	return len(lightGraph[light]) == 2
}

func distancesToLights(from string, lightGraph LightGraph) map[string]int {
	distances := make(map[string]int)

	for entry := range lightGraph {
		distances[entry] = -1
	}

	distances[from] = 0

	queue := make([]string, 0, 100)
	queue = append(queue, from)

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, neighbor := range lightGraph[current] {
			if distances[neighbor] == -1 {
				distances[neighbor] = distances[current] + 1
				queue = append(queue, neighbor)
			}
		}
	}

	return distances
}
