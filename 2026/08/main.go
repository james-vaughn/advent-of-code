package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Args struct {
	Seed   string
	Start  int
	Length int
}

func main() {
	args, err := readInput("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Part 1", password(args))

	args.Start += 100000000000000
	fmt.Println("Part 2", passwordPart2(args))
}

func readInput(path string) (Args, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Args{}, err
	}

	lines := strings.Split(string(data), "\n")
	lastWord := func(line string) string {
		fields := strings.Fields(line)
		return fields[len(fields)-1]
	}

	var args Args
	args.Seed = lastWord(lines[0])
	args.Start, _ = strconv.Atoi(lastWord(lines[1]))
	args.Length, _ = strconv.Atoi(lastWord(lines[2]))

	return args, nil
}

func password(args Args) string {
	seedArr := []rune(args.Seed)
	offset := 0
	run := 1
	for len(seedArr) < args.Start+args.Length {
		subStr := slices.Clone(seedArr[offset : offset+run])
		slices.Reverse(subStr)
		seedArr = append(seedArr, subStr...)

		offset = offset + 1
		run += 1
	}

	return string(seedArr[args.Start-1 : args.Start-1+args.Length])
}

func passwordPart2(args Args) string {
	password := make([]rune, args.Length)

	for i := range args.Length {
		password[i] = passwordCharAt(i+args.Start, args)
	}
	return string(password)
}

func passwordCharAt(offset int, args Args) rune {
	if offset <= len(args.Seed) {
		return rune(args.Seed[offset-1])
	}

	k := offset - len(args.Seed)
	step := stepContaining(k, len(args.Seed))
	j := k - (step-1)*step/2

	// char at offset should match char at
	return passwordCharAt(2*step-j, args)
}

func stepContaining(k int, seedLen int) int {
	n := int((math.Sqrt(float64(1+seedLen*k)) - 1) / 2)
	for n*(n+1)/2 < k {
		n++
	}
	for n > 1 && (n-1)*n/2 >= k {
		n--
	}
	return n
}
