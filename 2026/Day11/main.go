package main

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/ysanson/AdventOfCode/pkg"
	"github.com/ysanson/AdventOfCode/pkg/execute"
)

type Condition struct {
	operand byte //can be '>' or '<'
	number  int
}

type Command struct {
	isAccFirst bool
	accSign    int
	operand    byte
	number     int
	cond       *Condition
}

// holds reports whether the condition is true for x.
func (c *Condition) holds(x int) bool {
	switch c.operand {
	case '<':
		return x < c.number
	case '>':
		return x > c.number
	}
	panic(fmt.Sprintf("Unsupported operand for if: %c", c.operand))
}

// affine normalises the command's operation to y = s*x + c, with s = ±1.
func (cmd Command) affine() (s, c int) {
	switch cmd.operand {
	case '+':
		return cmd.accSign, cmd.number
	case '-':
		if cmd.isAccFirst {
			return cmd.accSign, -cmd.number
		}
		return -cmd.accSign, cmd.number
	}
	panic(fmt.Sprintf("Unsupported operation: %c", cmd.operand))
}

func (cmd Command) apply(x int) int {
	if cmd.cond != nil && !cmd.cond.holds(x) {
		return x
	}
	s, c := cmd.affine()
	return s*x + c
}

// Interval is an inclusive range of integers [lo, hi].
type Interval struct{ lo, hi int }

// split cuts iv into the part where the condition is true and the part where it is false.
func (c *Condition) split(iv Interval) (yes, no []Interval) {
	var t, f Interval
	switch c.operand {
	case '<':
		t = Interval{iv.lo, min(iv.hi, c.number-1)}
		f = Interval{max(iv.lo, c.number), iv.hi}
	case '>':
		t = Interval{max(iv.lo, c.number+1), iv.hi}
		f = Interval{iv.lo, min(iv.hi, c.number)}
	default:
		panic(fmt.Sprintf("Unsupported operand for if: %c", c.operand))
	}
	if t.lo <= t.hi {
		yes = append(yes, t)
	}
	if f.lo <= f.hi {
		no = append(no, f)
	}
	return
}

// solve returns every interval of x values such that cmd.apply(x) lands in iv.
func (cmd Command) solve(iv Interval) []Interval {
	// Inverse of y = s*x + c is x = s*(y - c), since s*s == 1.
	// With s == -1 the interval gets flipped, so swap the bounds.
	s, c := cmd.affine()
	inv := Interval{s * (iv.lo - c), s * (iv.hi - c)}
	if inv.lo > inv.hi {
		inv.lo, inv.hi = inv.hi, inv.lo
	}
	if cmd.cond == nil {
		return []Interval{inv}
	}
	_, untouched := cmd.cond.split(iv) // line didn't fire: x == y and cond false
	fired, _ := cmd.cond.split(inv)    // line fired: cond true on x
	return append(untouched, fired...)
}

// merge sorts intervals and joins overlapping or adjacent ones.
func merge(ivs []Interval) []Interval {
	slices.SortFunc(ivs, func(a, b Interval) int { return cmp.Compare(a.lo, b.lo) })
	var out []Interval
	for _, iv := range ivs {
		if n := len(out); n > 0 && iv.lo <= out[n-1].hi+1 {
			out[n-1].hi = max(out[n-1].hi, iv.hi)
		} else {
			out = append(out, iv)
		}
	}
	return out
}

func parseCondition(in []string) (cond Condition) {
	cond.operand = in[0][0]
	cond.number = pkg.MustAtoi(in[1])
	return
}

func parseCommand(cmd string) (comm Command) {
	fields := strings.Fields(cmd)
	for i, token := range fields {
		if strings.Contains(token, "acc") { // acc case
			comm.isAccFirst = i == 0
			if strings.HasPrefix(token, "-") {
				comm.accSign = -1
			} else {
				comm.accSign = 1
			}
		}
		if token == "+" || token == "-" {
			comm.operand = token[0]
		}
		if num, err := strconv.Atoi(token); err == nil {
			comm.number = num
		}
		if token == "if" {
			comm.cond = new(parseCondition(fields[i+2:]))
			return
		}
	}
	return
}

func run(input string) (any, any) {
	var cmds []Command
	for line := range strings.Lines(input) {
		_, cmd, _ := strings.Cut(line, " = ")
		cmds = append(cmds, parseCommand(cmd))
	}

	// Part 1: run forwards from 2026.
	acc := 2026
	for _, cmd := range cmds {
		acc = cmd.apply(acc)
	}

	// Part 2: walk backwards from 2026, collecting every possible input.
	// The candidates are kept as merged intervals, because their count explodes.
	candidates := []Interval{{2026, 2026}}
	for i := len(cmds) - 1; i >= 0; i-- {
		var prev []Interval
		for _, iv := range candidates {
			prev = append(prev, cmds[i].solve(iv)...)
		}
		candidates = merge(prev)
	}
	count := 0
	for _, iv := range candidates {
		count += iv.hi - iv.lo + 1
	}
	return acc, count
}

func main() {
	execute.Run(run, Tests, Puzzle, true)
}
