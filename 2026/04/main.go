package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"time"
)

func main() {
	// file changed between part 1 and part 2
	// code is otherwise untouched
	file, err := os.Open("input.txt")

	if err != nil {
		log.Fatal(err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	now := time.Now()
	totalInstructions := 0
	for scanner.Scan() {
		totalInstructions += minInstructions(scanner.Text())
	}
	ellapsed := time.Since(now)

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Min instructions: %d\n", totalInstructions)
	fmt.Printf("Ellapsed: %s\n", ellapsed)
}

func minInstructions(barcode string) int {
	for instructions := 1; instructions < len(barcode); instructions++ {
		prefix := []byte(barcode[:instructions])

		failed := false
		for i, ch := range barcode {
			prefixIndex := i % len(prefix)
			expected := prefix[prefixIndex]

			if ch != rune(expected) && ch != '?' {
				if expected == '?' {
					prefix[prefixIndex] = byte(ch)
				} else {
					failed = true
					break
				}
			}
		}

		if !failed {
			return instructions
		}
	}

	return len(barcode)
}
