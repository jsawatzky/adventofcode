package main

import (
	"fmt"
	"strings"
)

// Solve times:
// Part 1: 16:42
// Part 2: 5:29
// Total time: 22:12

func day04() {
	input := ReadInput("day04")
	cost := 0
	for barcode := range strings.SplitSeq(input, "\n") {
		cost += PrintCost(barcode)
	}
	fmt.Printf("Part 1: %d\n", cost)
	fmt.Printf("Part 2: %d\n", PrintCost(strings.ReplaceAll(input, "\n", "")))
}

func PrintCost(barcode string) int {
	for i := 1; i < len(barcode); i++ {
		valid := true
	outer:
		for j := range i {
			var c byte
			for k := j; k < len(barcode); k += i {
				if barcode[k] != '?' {
					if c == 0 {
						c = barcode[k]
					} else if c != barcode[k] {
						valid = false
						break outer
					}
				}
			}
		}
		if valid {
			return i
		}
	}
	return len(barcode)
}
