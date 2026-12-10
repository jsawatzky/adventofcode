package main

import (
	"fmt"
	"strings"
)

// Solve times:
// Part 1: 30:50
// Part 2: 1:10:00
// Total time: 1:40:50

func day09() {
	input := NewMainboard(strings.Split(ReadInput("day09"), "\n"))
	input.Deduce1()
	fmt.Printf("Part 1: %d\n", input.Cost())
	input.Colour()
	input.Deduce2()
	input.Deduce1() // Do the final linkup of the last 2 regions
	fmt.Printf("Part 2: %d\n", input.Cost())
	// input.Print()
}

type Mainboard struct {
	grid      [][]byte
	regions   [][]int
	curRegion int
}

func NewMainboard(input []string) *Mainboard {
	m := &Mainboard{
		grid:      make([][]byte, len(input)),
		regions:   make([][]int, len(input)),
		curRegion: 1,
	}
	for i, l := range input {
		if l == "" {
			continue
		}
		m.grid[i] = []byte(l)
		m.regions[i] = make([]int, len(l))
	}
	m.regions[0][0] = m.curRegion
	return m
}

func (m *Mainboard) Deduce1() {
	deduced := true
	for deduced {
		deduced = false
		for i, r := range m.grid {
			for j, c := range r {
				if c != '.' {
					continue
				}
				nesw := []byte("bbbb")
				if i > 0 {
					switch m.grid[i-1][j] {
					case '|', 'F', '7':
						nesw[0] = 'c'
					case '.':
						nesw[0] = 'o'
					}
				}
				if j < len(r)-1 {
					switch m.grid[i][j+1] {
					case '-', 'J', '7':
						nesw[1] = 'c'
					case '.':
						nesw[1] = 'o'
					}
				}
				if i < len(m.grid)-1 {
					switch m.grid[i+1][j] {
					case '|', 'L', 'J':
						nesw[2] = 'c'
					case '.':
						nesw[2] = 'o'
					}
				}
				if j > 0 {
					switch m.grid[i][j-1] {
					case '-', 'F', 'L':
						nesw[3] = 'c'
					case '.':
						nesw[3] = 'o'
					}
				}
				switch string(nesw) {
				case "obob", "cbob", "obcb", "cbcb", "cocb", "cbco", "coco":
					m.grid[i][j] = '|'
				case "bobo", "bcbo", "bobc", "bcbc", "ocbc", "bcoc", "ococ":
					m.grid[i][j] = '-'
				case "boob", "bcob", "bocb", "bccb", "occb", "bcco", "occo":
					m.grid[i][j] = 'F'
				case "bboo", "bbco", "bboc", "bbcc", "obcc", "bocc", "oocc":
					m.grid[i][j] = '7'
				case "oobb", "cobb", "ocbb", "ccbb", "ccob", "ccbo", "ccoo":
					m.grid[i][j] = 'L'
				case "obbo", "cbbo", "obbc", "cbbc", "cobc", "cboc", "cooc":
					m.grid[i][j] = 'J'
				default:
					continue
				}
				deduced = true
			}
		}
	}
}

func (m *Mainboard) Colour() {
	for i, r := range m.grid {
		for j, c := range r {
			if m.regions[i][j] != 0 {
				continue
			}
			var r1, r2 int
			switch c {
			case '.', '#':
				continue
			case '-':
				r1, r2 = m.regions[i][j-1], m.regions[i][j+1]
			case '|':
				r1, r2 = m.regions[i-1][j], m.regions[i+1][j]
			case 'F':
				r1, r2 = m.regions[i][j+1], m.regions[i+1][j]
			case '7':
				r1, r2 = m.regions[i+1][j], m.regions[i][j-1]
			case 'L':
				r1, r2 = m.regions[i-1][j], m.regions[i][j+1]
			case 'J':
				r1, r2 = m.regions[i-1][j], m.regions[i][j-1]
			}
			m.regions[i][j] = m.CalcRegion(r1, r2)
		}
	}
}

func (m *Mainboard) JoinRegions(r1, r2 int) int {
	newRegion := min(r1, r2)
	for i, r := range m.regions {
		for j, c := range r {
			if c == r1 || c == r2 {
				m.regions[i][j] = newRegion
			}
		}
	}
	return newRegion
}

func (m *Mainboard) CalcRegion(r1, r2 int) int {
	if r1 != 0 || r2 != 0 {
		if r1 != 0 && r2 != 0 {
			return m.JoinRegions(r1, r2)

		} else {
			return max(r1, r2)
		}
	} else {
		m.curRegion++
		return m.curRegion
	}
}

func (m *Mainboard) Deduce2() {
	deduced := true
	for deduced {
		deduced = false
		for i, r := range m.grid {
			for j, c := range r {
				if c != '.' {
					continue
				}
				region := m.regions[i][j]
				nesw := []byte("bbbb")
				regions := make([]int, 4)
				if i > 0 {
					or := m.regions[i-1][j]
					regions[0] = or
					switch m.grid[i-1][j] {
					case '|', 'F', '7':
						nesw[0] = 'c'
						if or != 0 {
							region = or
						}
					case '.':
						if or == 0 || region == 0 || or != region {
							nesw[0] = 'o'
						}
					}

				}
				if j < len(r)-1 {
					or := m.regions[i][j+1]
					regions[1] = or
					switch m.grid[i][j+1] {
					case '-', 'J', '7':
						nesw[1] = 'c'
						if or != 0 {
							region = or
						}
					case '.':
						if or == 0 || region == 0 || or != region {
							nesw[1] = 'o'
						}
					}
				}
				if i < len(m.grid)-1 {
					or := m.regions[i+1][j]
					regions[2] = or
					switch m.grid[i+1][j] {
					case '|', 'L', 'J':
						nesw[2] = 'c'
						if or != 0 {
							region = or
						}
					case '.':
						if or == 0 || region == 0 || or != region {
							nesw[2] = 'o'
						}
					}
				}
				if j > 0 {
					or := m.regions[i][j-1]
					regions[3] = or
					switch m.grid[i][j-1] {
					case '-', 'F', 'L':
						nesw[3] = 'c'
						if or != 0 {
							region = or
						}
					case '.':
						if or == 0 || region == 0 || or != region {
							nesw[3] = 'o'
						}
					}
				}
				switch string(nesw) {
				case "obob", "cbob", "obcb", "cbcb", "cocb", "cbco", "coco":
					m.grid[i][j] = '|'
					region = m.CalcRegion(regions[0], regions[2])
				case "bobo", "bcbo", "bobc", "bcbc", "ocbc", "bcoc", "ococ":
					m.grid[i][j] = '-'
					region = m.CalcRegion(regions[1], regions[3])
				case "boob", "bcob", "bocb", "bccb", "occb", "bcco", "occo":
					m.grid[i][j] = 'F'
					region = m.CalcRegion(regions[1], regions[2])
				case "bboo", "bbco", "bboc", "bbcc", "obcc", "bocc", "oocc":
					m.grid[i][j] = '7'
					region = m.CalcRegion(regions[2], regions[3])
				case "oobb", "cobb", "ocbb", "ccbb", "ccob", "ccbo", "ccoo":
					m.grid[i][j] = 'L'
					region = m.CalcRegion(regions[0], regions[1])
				case "obbo", "cbbo", "obbc", "cbbc", "cobc", "cboc", "cooc":
					m.grid[i][j] = 'J'
					region = m.CalcRegion(regions[0], regions[3])
				case "bbbb", "obbb", "cbbb", "bobb", "bcbb", "bbob", "bbcb", "bbbo", "bbbc",
					"cccc", "occc", "bccc", "cocc", "cbcc", "ccoc", "ccbc", "ccco", "cccb":
					return
				default:
					if m.regions[i][j] != region {
						m.regions[i][j] = region
						deduced = true
					}
					continue
				}
				m.regions[i][j] = region
				deduced = true
			}
		}
	}
}

func (m *Mainboard) Cost() int {
	ret := 0
	for i, r := range m.grid {
		for j, c := range r {
			factor := 1 + i + j*1000
			switch c {
			case '|':
				ret += 2 * factor
			case '-':
				ret += 3 * factor
			case 'F':
				ret += 5 * factor
			case '7':
				ret += 7 * factor
			case 'L':
				ret += 11 * factor
			case 'J':
				ret += 13 * factor
			}
		}
	}
	return ret
}

func (m *Mainboard) Print() {
	fmt.Println("Board:")
	for _, r := range m.grid {
		fmt.Println(string(r))
	}
	fmt.Println()
	fmt.Println("Areas:")
	for _, r := range m.regions {
		for _, c := range r {
			if c == 0 {
				fmt.Print(".")
			} else {
				fmt.Print(string('a' + c - 1))
			}
		}
		fmt.Println()
	}
	fmt.Println()
}
