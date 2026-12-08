package main

import (
	"fmt"
	"strings"

	"github.com/aclements/go-z3/z3"
)

// Solve times:
// Part 1: 29:07
// Part 2: 3:58:11
// Total time: 4:27:18

func day07() {
	input := strings.Split(ReadInput("day07"), "\n")
	inst := ParseDirections(input)
	x, y, _ := inst["SHOVEL"].Locate(inst)
	fmt.Printf("Part 1: %d,%d\n", x, y)
	x, y, ok := inst["X"].Locate(inst)
	if ok {
		fmt.Printf("Part 2: %d,%d\n", x, y)
	}
	ctx, xSolver, ySolver := BuildSolver(input)
	fmt.Printf("Part 2: %s,%s\n", xSolver.Model().Eval(ctx.RealConst("X"), true).String(), ySolver.Model().Eval(ctx.RealConst("X"), true))
}

func ParseDirections(input []string) map[string]MapDirection {
	ret := make(map[string]MapDirection)
	for _, in := range input {
		var l1, l2, l3 string
		var x, y int
		_, err := fmt.Sscanf(in, "%s is at %d,%d", &l1, &x, &y)
		if err == nil {
			ret[l1] = ExactDirection{
				X: x,
				Y: y,
			}
			continue
		}
		_, err = fmt.Sscanf(in, "%s is %d,%d from %s", &l1, &x, &y, &l2)
		if err == nil {
			ret[l1] = RelativeDirection{
				From: l2,
				X:    x,
				Y:    y,
			}
			continue
		}
		_, err = fmt.Sscanf(in, "%s is between %s and %s", &l1, &l2, &l3)
		if err == nil {
			ret[l1] = BetweenDirection{
				A: l2,
				B: l3,
			}
			continue
		}
		panic(fmt.Errorf("invalid direction: %s", in))
	}
	return ret
}

func BuildSolver(input []string) (*z3.Context, *z3.Solver, *z3.Solver) {
	cfg := z3.NewContextConfig()
	cfg.SetUint("timeout", 5000)
	ctx := z3.NewContext(cfg)
	xSolver := z3.NewSolver(ctx)
	ySolver := z3.NewSolver(ctx)
	literal := func(val int) z3.Real {
		return ctx.FromInt(int64(val), ctx.RealSort()).(z3.Real)
	}
	for _, in := range input {
		var l1, l2, l3 string
		var x, y int
		_, err := fmt.Sscanf(in, "%s is at %d,%d", &l1, &x, &y)
		if err == nil {
			l1v := ctx.RealConst(l1)
			xSolver.Assert(l1v.Eq(literal(x)))
			ySolver.Assert(l1v.Eq(literal(y)))
			continue
		}
		_, err = fmt.Sscanf(in, "%s is %d,%d from %s", &l1, &x, &y, &l2)
		if err == nil {
			l1v := ctx.RealConst(l1)
			l2v := ctx.RealConst(l2)
			xSolver.Assert(l1v.Sub(l2v).Eq(literal(x)))
			ySolver.Assert(l1v.Sub(l2v).Eq(literal(y)))
			continue
		}
		_, err = fmt.Sscanf(in, "%s is between %s and %s", &l1, &l2, &l3)
		if err == nil {
			l1v := ctx.RealConst(l1)
			l2v := ctx.RealConst(l2)
			l3v := ctx.RealConst(l3)
			xSolver.Assert(l2v.Add(l3v).Sub(l1v.Mul(literal(2))).Eq(literal(0)))
			ySolver.Assert(l2v.Add(l3v).Sub(l1v.Mul(literal(2))).Eq(literal(0)))
			continue
		}
		panic(fmt.Errorf("invalid direction: %s", in))
	}
	ok, err := xSolver.Check()
	if !ok {
		panic(err)
	}

	ok, err = ySolver.Check()
	if !ok {
		panic(err)
	}
	return ctx, xSolver, ySolver
}

type MapDirection interface {
	Locate(inst map[string]MapDirection) (int, int, bool)
}

type ExactDirection struct {
	X, Y int
}

func (d ExactDirection) Locate(inst map[string]MapDirection) (int, int, bool) {
	return d.X, d.Y, true
}

type RelativeDirection struct {
	From string
	X, Y int
}

func (d RelativeDirection) Locate(inst map[string]MapDirection) (int, int, bool) {
	if d1, ok := inst[d.From]; ok {
		x, y, ok := d1.Locate(inst)
		if !ok {
			return 0, 0, false
		}
		return x + d.X, y + d.Y, true
	}
	return 0, 0, false
}

type BetweenDirection struct {
	A, B string
}

func (d BetweenDirection) Locate(inst map[string]MapDirection) (int, int, bool) {
	d1, ok1 := inst[d.A]
	d2, ok2 := inst[d.B]
	if !ok1 || !ok2 {
		return 0, 0, false
	}
	ax, ay, ok1 := d1.Locate(inst)
	bx, by, ok2 := d2.Locate(inst)
	if !ok1 || !ok2 {
		return 0, 0, false
	}
	return (ax + bx) / 2, (ay + by) / 2, true
}
