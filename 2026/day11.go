package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Solve times:
// Part 1: 15:07
// Part 2: 1:38:23
// Total time: 1:53:29

func day11() {
	input := strings.Split(ReadInput("day11"), "\n")
	instructons := []Instruction{}
	for _, l := range input {
		var v1, v2 int
		var op1, op2 bool
		i, c, ok := strings.Cut(l, " if ")
		_, err := fmt.Sscanf(i, "acc = %d - acc", &v1)
		if err != nil {
			fmt.Sscanf(i, "acc = acc + %d", &v1)
			op1 = true
		}
		inst := Instruction{
			Value: v1,
			Op:    op1,
		}
		if ok {
			_, err := fmt.Sscanf(c, "acc < %d", &v2)
			if err != nil {
				fmt.Sscanf(c, "acc > %d", &v2)
				op2 = true
			}
			inst.Condition = &Condition{
				Value: v2,
				Op:    op2,
			}
		}
		instructons = append(instructons, inst)
	}

	acc := 2026
	for _, i := range instructons {
		acc = i.Apply(acc)
	}
	fmt.Printf("Part 1: %d\n", acc)

	slices.Reverse(instructons)
	accs := []Range{{Start: 2026, End: 2026}}
	for _, i := range instructons {
		accs = i.Reverse(accs)
	}
	total := 0
	for _, r := range accs {
		total += r.Len()
	}
	fmt.Printf("Part 2: %d\n", total)
}

type Instruction struct {
	Value     int
	Op        bool
	Condition *Condition
}

func (i Instruction) Apply(val int) int {
	if i.Condition != nil {
		if !i.Condition.Check(val) {
			return val
		}
	}
	if i.Op {
		return val + i.Value
	}
	return i.Value - val
}

func (i Instruction) Reverse(targets []Range) []Range {
	ret := []Range{}
	for _, r := range targets {
		var nvs, nve int
		if i.Op {
			nvs = r.Start - i.Value
			nve = r.End - i.Value
		} else {
			nvs = i.Value - r.Start
			nve = i.Value - r.End
		}
		nr := Range{
			Start: min(nvs, nve),
			End:   max(nvs, nve),
		}

		if i.Condition != nil {
			var ranges []Range
			if nr.Contains(i.Condition.Value) {
				if nr.Start < i.Condition.Value {
					ranges = append(ranges, Range{Start: nr.Start, End: i.Condition.Value - 1})
				}
				ranges = append(ranges, Range{Start: i.Condition.Value, End: i.Condition.Value})
				if nr.End > i.Condition.Value {
					ranges = append(ranges, Range{Start: i.Condition.Value + 1, End: nr.End})
				}
			} else {
				ranges = append(ranges, nr)
			}

			for _, tr := range ranges {
				if i.Condition.Check(tr.Start) {
					ret = append(ret, tr)
				}
			}

			ranges = []Range{}
			if r.Contains(i.Condition.Value) {
				if r.Start < i.Condition.Value {
					ranges = append(ranges, Range{Start: r.Start, End: i.Condition.Value - 1})
				}
				ranges = append(ranges, Range{Start: i.Condition.Value, End: i.Condition.Value})
				if r.End > i.Condition.Value {
					ranges = append(ranges, Range{Start: i.Condition.Value + 1, End: r.End})
				}
			} else {
				ranges = append(ranges, r)
			}

			for _, tr := range ranges {
				if !i.Condition.Check(tr.Start) {
					ret = append(ret, tr)
				}
			}
		} else {
			ret = append(ret, nr)
		}
	}
	return Compact(ret)
}

type Condition struct {
	Value int
	Op    bool
}

func (c Condition) Check(val int) bool {
	if c.Op {
		return val > c.Value
	}
	return val < c.Value
}

type Range struct {
	Start int
	End   int
}

func (r Range) Contains(v int) bool {
	return v >= r.Start && v <= r.End
}

func (r Range) Len() int {
	return r.End - r.Start + 1
}

func Compact(vals []Range) []Range {
	slices.SortFunc(vals, func(a Range, b Range) int { return cmp.Compare(a.Start, b.Start) })
	ret := []Range{vals[0]}
	for i := 1; i < len(vals); i++ {
		if vals[i-1].End == vals[i].Start-1 {
			ret[len(ret)-1].End = vals[i].End
		} else {
			ret = append(ret, vals[i])
		}
	}
	return ret
}
