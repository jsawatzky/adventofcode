package main

import (
	"container/heap"
	"fmt"
	"iter"
	"math"
	"strings"
)

// Solve times:
// Part 1: ~3-4 hours
// Part 2: N/A
// Total time: ~3-4 hours

func day12() {
	input := strings.Split(ReadInput("day12"), "\n")
	workshop := NewWorkshop(input, 8)
	c, _ := workshop.AStar('T', "WE", 0)
	fmt.Printf("Part 1: %d\n", c)
	fmt.Println("Part 2: Merry Christmas")
}

type MundaneRoom map[Pair]struct{}

type RecursiveRoom [][]byte

type CostCacheKey struct {
	Room      byte
	Direction string
	Depth     int
}

type Workshop struct {
	RecursiveLayouts map[byte]RecursiveRoom
	MundaneLayouts   map[byte]MundaneRoom

	MaxDepth int
	RoomSize int

	cache map[CostCacheKey]int
}

func NewWorkshop(input []string, maxDepth int) *Workshop {
	w := &Workshop{
		RecursiveLayouts: make(map[byte]RecursiveRoom),
		MundaneLayouts:   make(map[byte]MundaneRoom),
		MaxDepth:         maxDepth,
		cache:            make(map[CostCacheKey]int),
	}
	for i := 0; i < len(input); i++ {
		var room byte
		fmt.Sscanf(input[i], "Room \"%c\":", &room)
		i += 2
		w.RecursiveLayouts[room] = RecursiveRoom{}
		for j := 0; j < len(input[i]); j++ {
			w.RecursiveLayouts[room] = append(w.RecursiveLayouts[room], []byte(input[i+j]))
		}
		i += len(input[i]) + 1
		w.MundaneLayouts[room] = make(MundaneRoom)
		for j := 0; j < len(input[i]); j++ {
			for k, c := range input[i+j] {
				if c == '.' {
					w.MundaneLayouts[room][P(j, k)] = struct{}{}
				}
			}
		}
		w.RoomSize = len(input[i])
		i += len(input[i]) + 1
	}
	return w
}

func (w *Workshop) Cost(room byte, direction string, depth int) (ret int) {
	key := CostCacheKey{
		Room:      room,
		Direction: direction,
		Depth:     depth,
	}
	if c, ok := w.cache[key]; ok {
		return c
	}
	defer func() {
		w.cache[key] = ret
	}()

	if depth == w.MaxDepth {
		start, goal := w.StartGoal(direction)
		c, ok := AStar(w.MundaneLayouts[room], start, goal)
		if !ok {
			return -1
		} else {
			return c
		}
	} else {
		c, ok := w.AStar(room, direction, depth+1)
		if !ok {
			return -1
		} else {
			return c
		}
	}
}

func (w *Workshop) AStar(room byte, direction string, depth int) (int, bool) {
	startP, goalP := w.StartGoal(direction)
	start := Doorway{
		Room: startP,
		Side: string(direction[0]),
	}
	goalP = w.RoomFrom(goalP, string(direction[1]))
	goal := Doorway{
		Room: goalP,
		Side: Opposite(string(direction[1])),
	}

	open := &ScoredDoorwayHeap{}
	heap.Init(open)
	heap.Push(open, ScoredDoorway{Door: start, Score: Dist(startP, goalP)})

	minScore := make(map[Doorway]int)
	minScore[start] = 0

	for open.Len() > 0 {
		cur := heap.Pop(open).(ScoredDoorway)
		if cur.Door == goal {
			return minScore[goal] - 1, true
		}
		if cur.Door.Room.X < 0 || cur.Door.Room.X >= w.RoomSize || cur.Door.Room.Y < 0 || cur.Door.Room.Y >= w.RoomSize {
			continue
		}
		subRoom := w.RecursiveLayouts[room][cur.Door.Room.X][cur.Door.Room.Y]
		for d := range Directions(cur.Door.Side) {
			nextRoom := w.RoomFrom(cur.Door.Room, d)
			tmpC := w.Cost(subRoom, cur.Door.Side+d, depth)
			if tmpC < 0 {
				continue
			}
			tmp := minScore[cur.Door] + tmpC + 1
			n := Doorway{Room: nextRoom, Side: Opposite(d)}
			nScore, ok := minScore[n]
			if !ok {
				nScore = math.MaxInt
			}
			if tmp < nScore {
				minScore[n] = tmp
				heap.Push(open, ScoredDoorway{Door: n, Score: float64(tmp) + Dist(cur.Door.Room, goalP)})
			}
		}
	}
	return 0, false
}

func (w *Workshop) StartGoal(direction string) (Pair, Pair) {
	var start, goal Pair
	switch direction[0] {
	case 'N':
		start = P(0, w.RoomSize/2)
	case 'E':
		start = P(w.RoomSize/2, w.RoomSize-1)
	case 'S':
		start = P(w.RoomSize-1, w.RoomSize/2)
	case 'W':
		start = P(w.RoomSize/2, 0)
	}
	switch direction[1] {
	case 'N':
		goal = P(0, w.RoomSize/2)
	case 'E':
		goal = P(w.RoomSize/2, w.RoomSize-1)
	case 'S':
		goal = P(w.RoomSize-1, w.RoomSize/2)
	case 'W':
		goal = P(w.RoomSize/2, 0)
	}
	return start, goal
}

func (w *Workshop) RoomFrom(room Pair, direction string) Pair {
	var ret Pair
	switch direction {
	case "N":
		ret = P(room.X-1, room.Y)
	case "E":
		ret = P(room.X, room.Y+1)
	case "S":
		ret = P(room.X+1, room.Y)
	case "W":
		ret = P(room.X, room.Y-1)
	default:
		panic("invalid direction")
	}
	return ret
}

func Directions(from string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, d := range []string{"N", "E", "S", "W"} {
			if d == from {
				continue
			}
			if !yield(d) {
				break
			}
		}
	}
}

func Opposite(d string) string {
	switch d {
	case "N":
		return "S"
	case "E":
		return "W"
	case "S":
		return "N"
	case "W":
		return "E"
	}
	panic("invalid direction")
}

type Doorway struct {
	Room Pair
	Side string
}

type ScoredDoorway struct {
	Door  Doorway
	Score float64
}

type ScoredDoorwayHeap []ScoredDoorway

func (h ScoredDoorwayHeap) Len() int           { return len(h) }
func (h ScoredDoorwayHeap) Less(i, j int) bool { return h[i].Score < h[j].Score }
func (h ScoredDoorwayHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *ScoredDoorwayHeap) Push(x any) {
	*h = append(*h, x.(ScoredDoorway))
}

func (h *ScoredDoorwayHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}
