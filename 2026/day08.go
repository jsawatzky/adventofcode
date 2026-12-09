package main

import (
	"fmt"
	"math"
	"slices"
)

// Solve times:
// Part 1: 10:55
// Part 2: 39:12
// Total time: 50:07

func day08() {
	input := ReadInput("day08")
	var seed []byte
	var passStart, passLen int
	fmt.Sscanf(input, "Seed: %s\nPassword start: %d\nPassword length: %d\n", &seed, &passStart, &passLen)

	extend := func(seed []byte, step int) []byte {
		tmp := slices.Clone(seed[step : 2*step+1])
		slices.Reverse(tmp)
		seed = append(seed, tmp...)
		return seed
	}
	var i int
	for len(seed) < passStart+passLen {
		seed = extend(seed, i)
		i++
	}
	fmt.Printf("Part 1: %s\n", seed[passStart-1:passStart+passLen-1])

	fmt.Sscanf(input, "Seed: %s\nPassword start: %d\nPassword length: %d\n", &seed, &passStart, &passLen)
	passStart += 100000000000000

	var getLetter func(idx int) byte
	getLetter = func(idx int) byte {
		if idx < len(seed) {
			return seed[idx]
		}
		// Thank you WolframAlpha
		step := int(math.Ceil(0.5 * (math.Sqrt(float64(8*idx-(len(seed)-1)*8)) - 1)))
		l := len(seed) + (step*(step+1))/2
		idx2 := l - idx - 1
		return getLetter(step - 1 + idx2)
	}

	var pass []byte
	for i := passStart - 1; i < passStart+passLen-1; i++ {
		pass = append(pass, getLetter(i))
	}
	fmt.Printf("Part 2: %s\n", pass)
}
