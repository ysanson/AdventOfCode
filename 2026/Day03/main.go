package main

import (
	"github.com/ysanson/AdventOfCode/pkg/execute"
	"github.com/ysanson/AdventOfCode/pkg/twod"
)

// squaresAround returns how many squares have a-b as one side
// (0, 1 or 2: one on each side of the edge).
func squaresAround(g twod.Grid, a, b twod.Vector) (count int) {
	r := (b - a) * 1i
	if g.Get(a+r) == '#' && g.Get(b+r) == '#' {
		count++
	}
	if g.Get(a-r) == '#' && g.Get(b-r) == '#' {
		count++
	}
	return
}

func run(input string) (any, any) {
	grid := twod.NewGridFromInput(input)
	trees := grid.Find('#')
	alignedSquares, allSquares := 0, 0
	for i, p := range trees {
		for _, q := range trees[i+1:] {
			if sq := squaresAround(grid, p, q); sq > 0 {
				allSquares += sq
				if p.X() == q.X() || p.Y() == q.Y() {
					alignedSquares += sq
				}
			}
		}
	}
	return alignedSquares / 4, allSquares / 4
}

func main() {
	execute.Run(run, Tests, Puzzle, true)
}
