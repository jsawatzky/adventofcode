package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Solve times:
// Part 1: 17:06
// Part 2: 1:27:31
// Total time: 1:44:38

func day05() {
	input := strings.Split(ReadInput("day05"), " ")
	nums := make(map[int]struct{})
	for _, a := range input {
		for _, b := range input {
			for _, c := range input {
				x := PressButton(c, PressButton(b, PressButton(a, 0)))
				nums[x] = struct{}{}
			}
		}
	}
	sum := 0
	for x := range nums {
		sum += x
	}
	fmt.Printf("Part 1: %d\n", sum)

	m := NewMicrowave(input)
	// sum = 0
	// nums = map[int]struct{}{}
	// for i := range 10000 {
	// 	if m.Reachable(i, []int{}) {
	// 		sum += i
	// 		nums[i] = struct{}{}
	// 	}
	// }
	m.Permutate(0)
	fmt.Printf("Part 2: %d\n", m.SumSeen())
}

func PressButton(b string, x int) int {
	b = strings.Trim(b, "[]")
	if b == "oct" {
		x, _ = strconv.Atoi(strconv.FormatInt(int64(x), 8))
	} else if b == "bksp" {
		x /= 10
	} else if b[0] == '*' {
		y, _ := strconv.Atoi(b[1:])
		x *= y
	} else if b[0] == '/' {
		y, _ := strconv.Atoi(b[1:])
		x /= y
	} else if y, z, ok := strings.Cut(b, "->"); ok {
		x, _ = strconv.Atoi(strings.ReplaceAll(strconv.Itoa(x), y, z))
	} else {
		y, _ := strconv.Atoi(b)
		x = x*10 + y
	}
	return x
}

type Microwave struct {
	buttons []string

	Oct    bool
	Bksp   bool
	Digits []int
	Mults  []int
	Divs   []int
	Repls  map[string]string

	cache map[int]bool
	seen  map[int]struct{}
}

func NewMicrowave(buttons []string) *Microwave {
	m := Microwave{
		buttons: buttons,
		Repls:   make(map[string]string),
		cache:   make(map[int]bool),
		seen:    make(map[int]struct{}),
	}
	for _, b := range buttons {
		b = strings.Trim(b, "[]")
		if b == "oct" {
			m.Oct = true
		} else if b == "bksp" {
			m.Bksp = true
		} else if b[0] == '*' {
			y, _ := strconv.Atoi(b[1:])
			m.Mults = append(m.Mults, y)
		} else if b[0] == '/' {
			y, _ := strconv.Atoi(b[1:])
			m.Divs = append(m.Divs, y)
		} else if y, z, ok := strings.Cut(b, "->"); ok {
			m.Repls[y] = z
		} else {
			y, _ := strconv.Atoi(b)
			m.Digits = append(m.Digits, y)
			m.cache[y] = true
		}
	}
	return &m
}

func (m *Microwave) Permutate(x int) {
	if x >= 10000 {
		return
	}
	if _, ok := m.seen[x]; ok {
		return
	}
	m.seen[x] = struct{}{}
	for _, b := range m.buttons {
		m.Permutate(PressButton(b, x))
	}
}

func (m *Microwave) SumSeen() int {
	sum := 0
	for n := range m.seen {
		sum += n
	}
	return sum
}

// This does not work. Its thinks every number is reachable. I have no idea why
// I wasted an hour and a half on this. The dumb brute force solution works in no time
func (m *Microwave) Reachable(x int, seen []int) (ret bool) {
	if x < 0 || x >= 10000 {
		return false
	}
	if x == 0 {
		return true
	}
	if ret, ok := m.cache[x]; ok {
		return ret
	}
	if slices.Contains(seen, x) {
		return false
	}
	seen = append(slices.Clone(seen), x)
	defer func() {
		m.cache[x] = ret
	}()
	if slices.Contains(m.Digits, x%10) {
		if m.Reachable(x/10, seen) {
			return true
		}
	}
	for _, y := range m.Mults {
		if x%y == 0 && m.Reachable(x/y, seen) {
			return true
		}
	}
	for _, y := range m.Divs {
		for i := range y {
			if m.Reachable(x*y+i, seen) {
				return true
			}
		}
	}
	for y, z := range m.Repls {
		a, _ := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(x), z, y))
		if m.Reachable(a, seen) {
			return true
		}
	}
	if m.Oct {
		y, _ := strconv.ParseInt(strconv.Itoa(x), 8, 0)
		if m.Reachable(int(y), seen) {
			return true
		}
	}
	if m.Bksp {
		for i := range 10 {
			if m.Reachable(x*10+i, seen) {
				return true
			}
		}
	}
	return false
}
