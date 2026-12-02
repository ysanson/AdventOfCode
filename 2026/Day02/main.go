package main

import (
	"github.com/ysanson/AdventOfCode/pkg/execute"
)

const ORDER = "roygbv"

var idx [256]int

func init() {
	for i := range len(ORDER) {
		idx[ORDER[i]] = i
	}
}

func dist(c, t byte) int {
	return (idx[t]-idx[c]+5)%6 + 1 
}

func run(input string) (any, any) {
	var counts [6]int
	part1, pos := 0, byte('r')
	for i := 0; i < len(input); i++ {
		ch := input[i]
		part1 += dist(pos, ch)
		pos = ch
		counts[idx[ch]]++
	}

	part2, prev := 0, byte('r')
	for _, c := range []byte("rvbgyo") {
		if k := counts[idx[c]]; k > 0 {
			part2 += dist(prev, c) + (k-1)*len(ORDER)
			prev = c
		}
	}
	return part1, part2
}

func main() {
	execute.Run(run, Tests, Puzzle, true)
}
