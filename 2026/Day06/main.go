package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/ysanson/AdventOfCode/pkg"
	"github.com/ysanson/AdventOfCode/pkg/execute"
)

// Part 2: three anchor nodes have fixed positions, from which targetNode is located.
var anchors = [3]struct {
	node int
	pos  point
}{
	{1, point{47, 30}},
	{2, point{29, 59}},
	{3, point{56, 35}},
}

const targetNode = 2026

type point struct{ row, col int }

func (p point) sub(q point) point { return point{p.row - q.row, p.col - q.col} }

// cross is the 2D cross product of p and q, i.e. the determinant of [p q].
func cross(p, q point) int { return p.row*q.col - p.col*q.row }

// graph is an undirected adjacency list.
type graph map[int][]int

func parse(input string) graph {
	g := make(graph)
	for line := range strings.Lines(input) {
		src, dests, _ := strings.Cut(strings.TrimSpace(line), "-")
		a := pkg.MustAtoi(src)
		for d := range strings.SplitSeq(dests, ",") {
			b := pkg.MustAtoi(d)
			g[a] = append(g[a], b)
			g[b] = append(g[b], a)
		}
	}
	return g
}

// distancesFrom returns the BFS distance from start to every node.
func (g graph) distancesFrom(start int) map[int]int {
	dist := map[int]int{start: 0}
	queue := []int{start}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, nb := range g[cur] {
			if _, seen := dist[nb]; !seen {
				dist[nb] = dist[cur] + 1
				queue = append(queue, nb)
			}
		}
	}
	return dist
}

// grid gives every node local (row, col) coordinates in the n×n grid, from its
// distances to two corners sharing a side: origin at (0, 0) and side at (0, n-1).
// Which corners get picked is random (map order), so local coordinates may be
// rotated or mirrored between runs; nothing below depends on that.
type grid struct {
	n                    int
	fromOrigin, fromSide map[int]int
}

func newGrid(g graph) grid {
	n := int(math.Sqrt(float64(len(g))))

	var corners []int
	for node, neighbours := range g {
		if len(neighbours) == 2 {
			corners = append(corners, node)
		}
	}
	if len(corners) != 4 {
		panic(fmt.Sprintf("expected 4 corners, found %d", len(corners)))
	}

	fromOrigin := g.distancesFrom(corners[0])
	for _, c := range corners[1:] {
		// Corners on the same side are n-1 apart; the opposite one is 2(n-1).
		if fromOrigin[c] == n-1 {
			return grid{n, fromOrigin, g.distancesFrom(c)}
		}
	}
	panic("no corner shares a side with the origin")
}

// coords solves dist(origin) = row + col and dist(side) = row + (n-1-col).
func (gr grid) coords(node int) point {
	a, b := gr.fromOrigin[node], gr.fromSide[node]
	col := (a - b + gr.n - 1) / 2
	return point{a - col, col}
}

func (gr grid) center() int {
	mid := point{gr.n / 2, gr.n / 2}
	for node := range gr.fromOrigin {
		if gr.coords(node) == mid {
			return node
		}
	}
	panic("no center found")
}

// locate returns where target ends up, given the local and fixed positions of
// three anchors. In local coordinates, target-A is written as
// alpha*(B-A) + beta*(C-A) (Cramer's rule); the same alpha and beta are then
// applied to the fixed positions. This holds for any rotation, mirror or shift.
func locate(local, fixed [3]point, target point) point {
	u, v, t := local[1].sub(local[0]), local[2].sub(local[0]), target.sub(local[0])
	det := cross(u, v)
	if det == 0 {
		panic("anchors are collinear: cannot locate the target")
	}
	// alpha = alphaNum/det and beta = betaNum/det are usually fractions, so keep
	// the numerators and divide only once at the end to stay in integers.
	alphaNum, betaNum := cross(t, v), cross(u, t)

	U, V := fixed[1].sub(fixed[0]), fixed[2].sub(fixed[0])
	rowNum := alphaNum*U.row + betaNum*V.row
	colNum := alphaNum*U.col + betaNum*V.col
	if rowNum%det != 0 || colNum%det != 0 {
		panic("target does not land on integer coordinates")
	}
	return point{fixed[0].row + rowNum/det, fixed[0].col + colNum/det}
}

func run(input string) (any, any) {
	g := parse(input)
	gr := newGrid(g)
	part1 := gr.center()

	// The anchors and target only exist in the real puzzle input.
	if _, ok := g[targetNode]; !ok {
		return part1, 0
	}
	var local, fixed [3]point
	for i, a := range anchors {
		if _, ok := g[a.node]; !ok {
			return part1, 0
		}
		local[i], fixed[i] = gr.coords(a.node), a.pos
	}
	p := locate(local, fixed, gr.coords(targetNode))
	return part1, fmt.Sprintf("%d,%d", p.row, p.col)
}

func main() {
	execute.Run(run, Tests, Puzzle, true)
}
