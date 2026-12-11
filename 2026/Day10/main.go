package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	pq "github.com/emirpasic/gods/queues/priorityqueue"
	"github.com/ysanson/AdventOfCode/pkg/execute"
	"github.com/ysanson/AdventOfCode/pkg/twod"
)

type state []twod.Vector

func normalize(s state) state {
	slices.SortFunc(s, func(a, b twod.Vector) int {
		if c := cmp.Compare(a.X(), b.X()); c != 0 {
			return c
		}
		return cmp.Compare(a.Y(), b.Y())
	})
	return slices.Compact(s)
}

func key(s state) string {
	var sb strings.Builder
	for _, v := range s {
		fmt.Fprintf(&sb, "%d,%d;", v.X(), v.Y())
	}
	return sb.String()
}

func step(s state, dir twod.Vector, open twod.Map) state {
	next := make(state, 0, len(s))
	for _, p := range s {
		if _, ok := open[p+dir]; ok {
			p += dir
		}
		next = append(next, p)
	}
	return normalize(next)
}

// distToShelters returns, for every open cell, the distance to the nearest
// shelter. Cells that cannot reach any shelter are absent.
func distToShelters(open, shelters twod.Map) map[twod.Vector]int {
	dist := make(map[twod.Vector]int, len(open))
	queue := make([]twod.Vector, 0, len(open))
	for s := range shelters {
		dist[s] = 0
		queue = append(queue, s)
	}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, dir := range twod.FourDirections {
			n := p + dir
			if _, ok := open[n]; !ok {
				continue
			}
			if _, seen := dist[n]; seen {
				continue
			}
			dist[n] = dist[p] + 1
			queue = append(queue, n)
		}
	}
	return dist
}

type node struct {
	s    state
	g, f int
}

// solve runs A* over the joint robot state. The heuristic is the largest
// distance from any robot to its nearest shelter: one move changes each
// robot's distance by at most 1, so it is admissible and consistent.
func solve(open, shelters twod.Map, robots []twod.Vector) int {
	dist := distToShelters(open, shelters)
	h := func(s state) int {
		m := 0
		for _, p := range s {
			m = max(m, dist[p])
		}
		return m
	}

	start := normalize(slices.Clone(robots))
	best := map[string]int{key(start): 0}
	q := pq.NewWith(func(a, b any) int {
		x, y := a.(node), b.(node)
		if c := cmp.Compare(x.f, y.f); c != 0 {
			return c
		}
		return cmp.Compare(y.g, x.g) // prefer deeper nodes on ties
	})
	q.Enqueue(node{start, 0, h(start)})

	for !q.Empty() {
		v, _ := q.Dequeue()
		cur := v.(node)
		if cur.g > best[key(cur.s)] {
			continue // stale entry
		}
		if allIn(cur.s, shelters) {
			return cur.g
		}
		for _, dir := range twod.FourDirections {
			n := step(cur.s, dir, open)
			if len(n) < len(cur.s) {
				continue // two robots merged: they can never fill separate shelters
			}
			k, g := key(n), cur.g+1
			if old, ok := best[k]; ok && old <= g {
				continue
			}
			best[k] = g
			q.Enqueue(node{n, g, g + h(n)})
		}
	}
	return -1 // no solution
}

// allIn reports whether every robot is on a shelter. Robots are distinct and
// as many as the shelters, so that means every shelter is filled.
func allIn(s state, shelters twod.Map) bool {
	for _, p := range s {
		if _, ok := shelters[p]; !ok {
			return false
		}
	}
	return true
}

func run(input string) (any, any) {
	inputs := strings.Split(input, "\n\n")
	maps := make([]twod.Map, len(inputs))
	for i, in := range inputs {
		maps[i] = twod.NewMapFromInput(strings.Trim(in, " \n"))
	}
	// Maps are independent: solve each one in its own goroutine and collect
	// the results over a channel. Products don't depend on arrival order.
	results := make(chan result, len(maps))
	for _, m := range maps {
		go func() { results <- solveMap(m) }()
	}

	part1, part2 := 1, 1
	for range maps {
		r := <-results
		part1 *= r.part1
		part2 *= r.part2
	}
	return part1, part2
}

type result struct {
	part1, part2 int
}

func solveMap(m twod.Map) result {
	open := m.Filter('.', '@', 'S')
	robots, shelters := m.Find('@'), m.Find('S')
	distances := 0
	for _, r := range robots {
		start := twod.NewPoint(r, 0)
		for _, s := range shelters {
			if _, dist, found := start.ShortestPathToPos(s, open); found {
				distances += int(dist - 1)
			}
		}
	}
	return result{
		part1: distances,
		part2: solve(open, m.Filter('S'), robots),
	}
}

func main() {
	execute.Run(run, Tests, Puzzle, true)
}
