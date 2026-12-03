package main

import (
	"fmt"
	"sort"
	"strings"
)

// Solve times:
// Part 1: 11:17
// Part 2: 7:22
// Total time: 18:40

func day02() {
	input := strings.TrimSpace(ReadInput("day02"))

	pat := "roygbv"

	curIdx := 0
	dist := 0
	for _, r := range input {
		i := strings.IndexRune(pat, r)
		d := (i - curIdx) % 6
		if d <= 0 {
			d += 6
		}
		dist += d
		curIdx = i
	}

	fmt.Printf("Part 1: %d\n", dist)

	optimal := "rvbgyo"
	sortedInput := []rune(input)
	sort.Slice(sortedInput, func(i, j int) bool {
		return strings.IndexRune(optimal, sortedInput[i]) < strings.IndexRune(optimal, sortedInput[j])
	})

	curIdx = 0
	dist = 0
	for _, r := range sortedInput {
		i := strings.IndexRune(pat, r)
		d := (i - curIdx) % 6
		if d <= 0 {
			d += 6
		}
		dist += d
		curIdx = i
	}

	fmt.Printf("Part 2: %d\n", dist)
}
