package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Solve times: 7:10
// Part 1: 6:36
// Part 2: 0:34
// Total time:

type Pair struct {
	X int
	Y int
}

func day01() {
	input := strings.Split(ReadInput("day01"), "\n")
	counts := make(map[string]int)
	for _, i := range input {
		counts[i] += 1
	}
	pairs := make([]Pair, 0, len(counts))
	for x, y := range counts {
		xi, err := strconv.Atoi(x)
		if err != nil {
			panic(err)
		}
		pairs = append(pairs, Pair{X: xi, Y: y})
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].Y < pairs[j].Y })
	fmt.Printf("Part 1: %d\n", pairs[len(pairs)-1].X*pairs[len(pairs)-2].X*pairs[len(pairs)-3].X)
	fmt.Printf("Part 1: %d\n", pairs[0].X*pairs[1].X*pairs[2].X)
}
