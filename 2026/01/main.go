package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
)

func main() {
	file, err := os.Open("input.txt")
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

	type FrequencyResults struct {
		val  int
		freq int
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

	// sort by freq descending
	slices.SortFunc(resultsList, func(i, j FrequencyResults) int {
		return j.freq - i.freq
	})

	fmt.Println(resultsList[0].val * resultsList[1].val * resultsList[2].val)
}
