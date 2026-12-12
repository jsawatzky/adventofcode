package main

import (
	"container/heap"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
)

// Solve times:
// Part 1: 28:23
// Part 2: 37:28
// Total time: 1:05:52

func P(x, y int) Pair {
	return Pair{
		X: x,
		Y: y,
	}
}

func Dist(p1 Pair, p2 Pair) float64 {
	return math.Sqrt(math.Pow(float64(Abs(p1.X-p2.X)), 2) + math.Pow(float64(Abs(p1.Y-p2.Y)), 2))
}

func day10() {
	input := strings.Split(ReadInput("day10"), "\n")
	regions := []*Region{}
	s := 0
	for i, l := range input {
		if l == "" {
			regions = append(regions, NewRegion(input[s:i]))
			s = i + 1
		}
	}
	regions = append(regions, NewRegion(input[s:]))

	totals := make([]int, len(regions))
	for i, region := range regions {
		total := 0
		for j, r := range region.Robots {
			tmp, _ := AStar(region.Paths, r, region.Shelters[j])
			total += tmp
		}
		totals[i] = total
	}

	part1 := 1
	for _, t := range totals {
		part1 *= t
	}

	fmt.Printf("Part 1: %d\n", part1)

	part2 := 1
	for _, region := range regions {
		tmp := region.AStar()
		part2 *= tmp
	}

	fmt.Printf("Part 2: %d\n", part2)
}

type Region struct {
	Paths    map[Pair]struct{}
	Robots   []Pair
	Shelters []Pair
}

func NewRegion(input []string) *Region {
	ret := &Region{
		Paths: make(map[Pair]struct{}),
	}
	for i, r := range input {
		for j, c := range r {
			switch c {
			case '.':
				ret.Paths[P(i, j)] = struct{}{}
			case 'S':
				ret.Shelters = append(ret.Shelters, P(i, j))
				ret.Paths[P(i, j)] = struct{}{}
			case '@':
				ret.Robots = append(ret.Robots, P(i, j))
				ret.Paths[P(i, j)] = struct{}{}
			}
		}
	}
	return ret
}

func AStar(nodes map[Pair]struct{}, start, goal Pair) (int, bool) {
	open := &ScoredPointHeap{}
	heap.Init(open)
	heap.Push(open, ScoredPoint{P: start, Score: Dist(start, goal)})

	minScore := make(map[Pair]int)
	minScore[start] = 0

	for open.Len() > 0 {
		cur := heap.Pop(open).(ScoredPoint)
		if cur.P == goal {
			return minScore[goal], true
		}
		for _, n := range []Pair{P(cur.P.X-1, cur.P.Y), P(cur.P.X+1, cur.P.Y), P(cur.P.X, cur.P.Y-1), P(cur.P.X, cur.P.Y+1)} {
			if _, ok := nodes[n]; !ok {
				continue
			}
			tmp := minScore[cur.P] + 1
			nScore, ok := minScore[n]
			if !ok {
				nScore = math.MaxInt
			}
			if tmp < nScore {
				minScore[n] = tmp
				heap.Push(open, ScoredPoint{P: n, Score: float64(tmp) + Dist(cur.P, n)})
			}
		}
	}
	return 0, false
}

func (r *Region) AStar() int {
	open := &StateHeap{}
	heap.Init(open)
	heap.Push(open, State{Robots: r.Robots, Score: r.Score(r.Robots)})

	minScore := make(map[string]int)
	minScore[MustEncode(r.Robots)] = 0

	for open.Len() > 0 {
		cur := heap.Pop(open).(State)
		if slices.Equal(cur.Robots, r.Shelters) {
			return minScore[MustEncode(r.Shelters)]
		}
		for _, n := range []Pair{P(-1, 0), P(1, 0), P(0, -1), P(0, 1)} {
			newState := make([]Pair, len(cur.Robots))
			for i, robot := range cur.Robots {
				np := P(robot.X+n.X, robot.Y+n.Y)
				if _, ok := r.Paths[np]; ok {
					newState[i] = np
				} else {
					newState[i] = robot
				}
			}
			tmp := minScore[MustEncode(cur.Robots)] + 1
			nScore, ok := minScore[MustEncode(newState)]
			if !ok {
				nScore = math.MaxInt
			}
			if tmp < nScore {
				minScore[MustEncode(newState)] = tmp
				heap.Push(open, State{Robots: newState, Score: float64(tmp) + r.Score(newState)})
			}
		}
	}
	panic("no path")
}

func (r *Region) Score(robots []Pair) float64 {
	var score float64
	for i, robot := range robots {
		score += Dist(robot, r.Shelters[i])
	}
	return score / float64(len(robots))
}

type ScoredPoint struct {
	P     Pair
	Score float64
}

type ScoredPointHeap []ScoredPoint

func (h ScoredPointHeap) Len() int           { return len(h) }
func (h ScoredPointHeap) Less(i, j int) bool { return h[i].Score < h[j].Score }
func (h ScoredPointHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *ScoredPointHeap) Push(x any) {
	*h = append(*h, x.(ScoredPoint))
}

func (h *ScoredPointHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

type State struct {
	Robots []Pair
	Score  float64
}

type StateHeap []State

func (h StateHeap) Len() int           { return len(h) }
func (h StateHeap) Less(i, j int) bool { return h[i].Score < h[j].Score }
func (h StateHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *StateHeap) Push(x any) {
	*h = append(*h, x.(State))
}

func (h *StateHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

func MustEncode[T any](v T) string {
	e, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(e)
}
