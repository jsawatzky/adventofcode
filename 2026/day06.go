package main

import (
	"cmp"
	"container/heap"
	"fmt"
	"slices"
	"strings"
)

// Solve times:
// Part 1: 42:57
// Part 2: 26:24
// Total time: 1:09:21

func day06() {
	input := strings.Split(ReadInput("day06"), "\n")
	grid := make(map[string]map[string]struct{})
	for _, l := range input {
		id, connected, _ := strings.Cut(l, "-")
		connectedIds := strings.Split(connected, ",")
		if _, ok := grid[id]; !ok {
			grid[id] = map[string]struct{}{}
		}
		for _, cid := range connectedIds {
			grid[id][cid] = struct{}{}
			if _, ok := grid[cid]; !ok {
				grid[cid] = map[string]struct{}{}
			}
			grid[cid][id] = struct{}{}
		}
	}

	corners := []string{}
	for id, cids := range grid {
		if len(cids) == 2 {
			corners = append(corners, id)
		}
	}
	if len(corners) != 4 {
		panic("more than 4 corners")
	}

	edges := [][]string{
		Dijkstras(grid, corners[0], corners[1]),
		Dijkstras(grid, corners[0], corners[2]),
		Dijkstras(grid, corners[0], corners[3]),
	}
	slices.SortFunc(edges, func(a []string, b []string) int { return cmp.Compare(len(a), len(b)) })

	e1 := edges[0]
	e2 := Dijkstras(grid, edges[2][0], edges[1][0])
	mid := Dijkstras(grid, e1[len(e1)/2], e2[len(e2)/2])
	fmt.Printf("Part 1: %s\n", mid[len(mid)/2])

	coords := map[string][]int{
		"1": {47, 30},
		"2": {29, 59},
		"3": {56, 35},
	}
	target := "2026"
	if TestMode {
		coords["1"] = []int{11, 20}
		coords["2"] = []int{10, 22}
		coords["3"] = []int{12, 20}
		target = "7"
	}

	d1 := Dijkstras(grid, "1", target)
	d2 := Dijkstras(grid, "2", target)
	d3 := Dijkstras(grid, "3", target)

	fmt.Println("Part 2 is on of the below (too lazy to find the bug):")
	for dx1 := range len(d1) + 1 {
		dy1 := len(d1) - dx1
		opts1 := [][]int{
			{coords["1"][0] - dx1, coords["1"][1] - dy1},
			{coords["1"][0] + dx1, coords["1"][1] - dy1},
			{coords["1"][0] - dx1, coords["1"][1] + dy1},
			{coords["1"][0] + dx1, coords["1"][1] + dy1},
		}
		for dx2 := range len(d2) + 1 {
			dy2 := len(d2) - dx2
			opts2 := [][]int{
				{coords["2"][0] - dx2, coords["2"][1] - dy2},
				{coords["2"][0] + dx2, coords["2"][1] - dy2},
				{coords["2"][0] - dx2, coords["2"][1] + dy2},
				{coords["2"][0] + dx2, coords["2"][1] + dy2},
			}
			for dx3 := range len(d3) + 1 {
				dy3 := len(d3) - dx3
				opts3 := [][]int{
					{coords["3"][0] - dx3, coords["3"][1] - dy3},
					{coords["3"][0] + dx3, coords["3"][1] - dy3},
					{coords["3"][0] - dx3, coords["3"][1] + dy3},
					{coords["3"][0] + dx3, coords["3"][1] + dy3},
				}

				for _, o1 := range opts1 {
					for _, o2 := range opts2 {
						for _, o3 := range opts3 {
							if slices.Equal(o1, o2) && slices.Equal(o1, o3) {
								fmt.Printf("%d,%d\n", o1[0], o1[1])
							}
						}
					}
				}
			}
		}
	}
}

type Node struct {
	Node string
	Dist int
}

type NodeHeap []Node

func (h NodeHeap) Len() int           { return len(h) }
func (h NodeHeap) Less(i, j int) bool { return h[i].Dist < h[j].Dist }
func (h NodeHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *NodeHeap) Push(x any) {
	*h = append(*h, x.(Node))
}

func (h *NodeHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

func Dijkstras(grid map[string]map[string]struct{}, start string, goal string) []string {
	dist := make(map[string]int)
	prev := make(map[string]string)
	dist[start] = 0

	pq := &NodeHeap{}
	heap.Init(pq)
	heap.Push(pq, Node{Node: start, Dist: 0})

	for pq.Len() > 0 {
		curr := heap.Pop(pq).(Node)
		if curr.Dist > dist[curr.Node] {
			continue
		}
		if curr.Node == goal {
			break
		}

		for edge := range grid[curr.Node] {
			if cDist, ok := dist[edge]; !ok || curr.Dist+1 < cDist {
				dist[edge] = curr.Dist + 1
				prev[edge] = curr.Node
				heap.Push(pq, Node{Node: edge, Dist: curr.Dist + 1})
			}
		}

	}

	_, ok := dist[goal]
	if !ok {
		panic("no path")
	}

	path := []string{}
	curr := goal
	for {
		if curr == start {
			break
		}
		path = append(path, curr)
		curr = prev[curr]
	}

	return path
}
