package main

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/ysanson/AdventOfCode/pkg"
	"github.com/ysanson/AdventOfCode/pkg/execute"
)

type Node struct {
	Name    string
	X, Y    int
	origins []string
}

// NodeDesc is a map containing node name -> lines idx.
type NodeDesc map[string][]int

var lineRe = regexp.MustCompile(`^(\w+) is (?:(?:at )?([+-]?\d+),([+-]?\d+)(?: from (\w+))?|between (\w+) and (\w+))$`)

func Resolve(name string, index NodeDesc, lines []string) (Node, bool) {
	cache := make(map[string]Node)
	visiting := make(map[string]bool)
	var inner func(name string) (Node, bool)
	inner = func(name string) (Node, bool) {
		if p, ok := cache[name]; ok {
			return p, ok
		}
		if visiting[name] {
			return Node{}, false
		}
		visiting[name] = true
		defer delete(visiting, name)
		for _, i := range index[name] {
			m := lineRe.FindStringSubmatch(lines[i])
			var n Node
			switch {
			case m[5] != "": //case Node is between
				a, okA := inner(m[5])
				b, okB := inner(m[6])
				if !okA || !okB {
					continue
				}

				n = Node{Name: name, origins: []string{m[5], m[6]}}
				n.X = (a.X + b.X) / 2
				n.Y = (a.Y + b.Y) / 2
			case m[4] != "": // Linked to another node
				o, ok := inner(m[4])
				if !ok {
					continue
				}
				dx, _ := strconv.Atoi(m[2])
				dy, _ := strconv.Atoi(m[3])
				n = Node{Name: name, X: o.X + dx, Y: o.Y + dy, origins: []string{m[4]}}
			default: // End node
				n = Node{Name: name, X: pkg.MustAtoi(m[2]), Y: pkg.MustAtoi(m[3]), origins: []string{}}
			}

			cache[name] = n
			return n, true
		}
		return Node{}, false
	}
	return inner(name)
}

// SolveLinear treats every line as a linear equation on node coordinates and
// solves the whole system at once (x and y share coefficients, so they are
// solved together with two right-hand-side columns):
//
//	absolute: n = v
//	offset:   n - o = d
//	between:  2n - a - b = 0
//
// It returns false if target never appears or is not uniquely determined.
func SolveLinear(target string, lines []string) (Node, bool) {
	ids := make(map[string]int)
	id := func(name string) int {
		if i, ok := ids[name]; ok {
			return i
		}
		ids[name] = len(ids)
		return len(ids) - 1
	}

	type equation struct {
		coef   map[int]float64
		rx, ry float64
	}
	eqs := make([]equation, 0, len(lines))
	for _, line := range lines {
		m := lineRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		e := equation{coef: make(map[int]float64)}
		switch {
		case m[5] != "": // between
			e.coef[id(m[1])] += 2
			e.coef[id(m[5])]--
			e.coef[id(m[6])]--
		case m[4] != "": // offset from origin
			e.coef[id(m[1])]++
			e.coef[id(m[4])]--
			e.rx, e.ry = float64(pkg.MustAtoi(m[2])), float64(pkg.MustAtoi(m[3]))
		default: // absolute
			e.coef[id(m[1])]++
			e.rx, e.ry = float64(pkg.MustAtoi(m[2])), float64(pkg.MustAtoi(m[3]))
		}
		eqs = append(eqs, e)
	}

	t, ok := ids[target]
	if !ok {
		return Node{}, false
	}

	// Augmented matrix: n variable columns + 2 RHS columns (x, y).
	n := len(ids)
	a := make([][]float64, len(eqs))
	for i, e := range eqs {
		row := make([]float64, n+2)
		for c, v := range e.coef {
			row[c] = v
		}
		row[n], row[n+1] = e.rx, e.ry
		a[i] = row
	}

	// Gauss-Jordan elimination with partial pivoting.
	const eps = 1e-9
	pivotRow := make([]int, n)
	r := 0
	for c := range n {
		pivotRow[c] = -1
		if r == len(a) {
			continue
		}
		best := r
		for i := r + 1; i < len(a); i++ {
			if math.Abs(a[i][c]) > math.Abs(a[best][c]) {
				best = i
			}
		}
		if math.Abs(a[best][c]) < eps {
			continue // free variable
		}
		a[r], a[best] = a[best], a[r]
		p := a[r][c]
		for j := range a[r] {
			a[r][j] /= p
		}
		for i := range a {
			if i == r || a[i][c] == 0 {
				continue
			}
			f := a[i][c]
			for j := range a[i] {
				a[i][j] -= f * a[r][j]
			}
		}
		pivotRow[c] = r
		r++
	}

	pr := pivotRow[t]
	if pr < 0 {
		return Node{}, false
	}
	for j := range n {
		if j != t && math.Abs(a[pr][j]) > eps {
			return Node{}, false // still depends on a free variable
		}
	}
	return Node{Name: target, X: int(math.Round(a[pr][n])), Y: int(math.Round(a[pr][n+1]))}, true
}

func run(input string) (any, any) {
	lines := strings.Split(input, "\n")
	indexes := make(NodeDesc, len(lines))
	for i, line := range lines {
		name, _, _ := strings.Cut(line, " is ")
		indexes[name] = append(indexes[name], i)
	}

	shovel, found := Resolve("SHOVEL", indexes, lines)
	if !found {
		panic("Could not resolve the shovel coordinates")
	}
	part1 := fmt.Sprintf("%d,%d", shovel.X, shovel.Y)

	if !regexp.MustCompile(`\bX\b`).MatchString(input) {
		return part1, "" // e.g. Test1 has no X
	}
	x, found := SolveLinear("X", lines)
	if !found {
		panic("X is not uniquely determined by the input.")
	}

	return part1, fmt.Sprintf("%d,%d", x.X, x.Y)
}

func main() {
	execute.Run(run, Tests, Puzzle, true)
}
