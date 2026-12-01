package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
)

type FrequencyResults struct {
	val  int
	freq int
}

func main() {
	frequencyResults := buildFrequencyResults("input.txt")

	// sort by freq descending
	slices.SortFunc(frequencyResults, func(i, j FrequencyResults) int {
		return j.freq - i.freq
	})
	p1Solution := calculatePart1Solution(frequencyResults)
	p2Solution := calculatePart2Solution(frequencyResults)

	fmt.Printf("Part 1: %d\n", p1Solution)
	fmt.Printf("Part 2: %d\n", p2Solution)
}

func buildFrequencyResults(filename string) []FrequencyResults {
	file, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	// Read values into a map to build up the frequency results
	// Avoids n^2 looping to build the frequency table
	frequencyTable := make(map[int]int)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		intVal, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal(err)
		}

		frequencyTable[intVal] = frequencyTable[intVal] + 1
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	// Dump frequency results into a table for processing the min/max values
	resultsList := make([]FrequencyResults, 0, len(frequencyTable))
	for k, v := range frequencyTable {
		resultsList = append(resultsList, FrequencyResults{
			val:  k,
			freq: v,
		})
	}

	return resultsList
}

func calculatePart1Solution(frequencyList []FrequencyResults) int {
	return frequencyList[0].val * frequencyList[1].val * frequencyList[2].val
}

func calculatePart2Solution(frequencyList []FrequencyResults) int {
	listLen := len(frequencyList)
	return frequencyList[listLen-1].val * frequencyList[listLen-2].val * frequencyList[listLen-3].val
}
