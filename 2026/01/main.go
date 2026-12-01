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
	solution := calculateSolution(frequencyResults)
	fmt.Println(solution)
}

func buildFrequencyResults(filename string) []FrequencyResults {
	file, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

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

	resultsList := make([]FrequencyResults, len(frequencyTable))
	index := 0
	for k, v := range frequencyTable {
		resultsList[index] = FrequencyResults{
			val:  k,
			freq: v,
		}
		index += 1
	}

	return resultsList
}

func calculateSolution(frequencyList []FrequencyResults) int {
	// sort by freq descending
	slices.SortFunc(frequencyList, func(i, j FrequencyResults) int {
		return j.freq - i.freq
	})

	return frequencyList[0].val * frequencyList[1].val * frequencyList[2].val
}
