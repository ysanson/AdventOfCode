package main

import (
	"math"
	"strings"

	"github.com/ysanson/AdventOfCode/pkg"
	"github.com/ysanson/AdventOfCode/pkg/execute"
)

// chunkOf returns the iteration i that wrote the given position,
// where q = p - len(seed) is the position measured from the end of the seed.
// It is the largest i such that i*(i+1)/2 <= q  (step 3).
func chunkOf(q int) int {
	return (int(math.Sqrt(float64(8*q+1))) - 1) / 2
}

// sourceOf returns the earlier position that position p was copied from.
// Requires p >= seedLen  (steps 3–4).
func sourceOf(p, seedLen int) int {
	q := p - seedLen
	i := chunkOf(q)
	k := q - i*(i+1)/2 // offset inside the chunk
	return 2*i - k
}

// charAt returns the character at 0-based position p,
// tracing back through copies until p lands inside the seed  (step 5).
func charAt(seed string, p int) byte {
	for p >= len(seed) {
		p = sourceOf(p, len(seed))
	}
	return seed[p]
}

// password returns the length characters starting at 1-based position start.
func password(seed string, start, length int) string {
	buf := make([]byte, length)
	for j := range length {
		buf[j] = charAt(seed, start-1+j)
	}
	return string(buf)
}

func run(input string) (any, any) {
	params := strings.Split(input, "\n")
	_, seed, _ := strings.Cut(params[0], ": ")
	_, startStr, _ := strings.Cut(params[1], ": ")
	_, lenStr, _ := strings.Cut(params[2], ": ")
	start, length := pkg.MustAtoi(startStr), pkg.MustAtoi(lenStr)
	part1 := password(seed, start, length)
	part2 := password(seed, start+100000000000000, length)
	return part1, part2
}

func main() {
	execute.Run(run, Tests, Puzzle, true)
}
