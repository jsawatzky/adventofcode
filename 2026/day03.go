package main

import (
	"fmt"
	"strings"
)

// Solve times:
// Part 1: 14:35
// Part 2: 6:52
// Total time: 21:27

type Tree struct {
	X int
	Y int
}

func day03() {
	input := strings.Split(ReadInput("day03"), "\n")

	treeMap := map[Tree]struct{}{}
	trees := []Tree{}
	for y, r := range input {
		for x, c := range r {
			if c == '#' {
				treeMap[Tree{X: x, Y: y}] = struct{}{}
				trees = append(trees, Tree{X: x, Y: y})
			}
		}
	}

	squares := 0
	for i, t1 := range trees {
		for _, t2 := range trees[i:] {
			if t1.X >= t2.X || t1.Y >= t2.Y {
				continue
			}
			if Abs(t1.X-t2.X) == Abs(t1.Y-t2.Y) {
				if _, ok := treeMap[Tree{X: t1.X, Y: t2.Y}]; !ok {
					continue
				}
				if _, ok := treeMap[Tree{X: t2.X, Y: t1.Y}]; !ok {
					continue
				}
				squares++
			}
		}
	}

	fmt.Printf("Part 1: %d\n", squares)

	squares = 0
	for i, t1 := range trees {
		for _, t2 := range trees[i:] {
			if t1.X >= t2.X {
				continue
			}
			xDist := Abs(t1.X - t2.X)
			yDist := Abs(t1.Y - t2.Y)
			if _, ok := treeMap[Tree{X: t1.X - yDist, Y: t1.Y + xDist}]; !ok {
				continue
			}
			if _, ok := treeMap[Tree{X: t2.X - yDist, Y: t2.Y + xDist}]; !ok {
				continue
			}
			squares++
		}
	}

	fmt.Printf("Part 2: %d\n", squares)
}

func Abs[T ~int | ~int8 | ~int16 | ~int32 | ~int64](x T) T {
	if x < 0 {
		return -x
	}
	return x
}
