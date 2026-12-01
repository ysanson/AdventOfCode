package main

import (
	"cmp"
	"maps"
	"slices"

	"github.com/ysanson/AdventOfCode/pkg"
	"github.com/ysanson/AdventOfCode/pkg/execute"
)

func run(input string) (any, any) {
	occ := make(map[int]int)
	for _, id := range pkg.ParseIntList(input, "\n") {
		occ[id]++
	}
	// sort distinct ids by count (highest first); equal counts go by id (lowest first)
	ids := slices.SortedFunc(maps.Keys(occ), func(a, b int) int {
		return cmp.Or(cmp.Compare(occ[b], occ[a]), cmp.Compare(a, b))
	})
	return pkg.Multiply(ids[:3]...), pkg.Multiply(ids[len(ids)-3:]...)
}

func main() {
	execute.Run(run, Tests, Puzzle, true)
}
