package main

import (
	"strings"

	"github.com/ysanson/AdventOfCode/pkg/execute"
)

// smallestPeriod returns the shortest p such that s is a prefix of
// some pattern of length p repeated. '?' matches anything.
func smallestPeriod(s string) int {
	for p := 1; p <= len(s); p++ {
		if hasPeriod(s, p) {
			return p
		}
	}
	return len(s)
}


func hasPeriod(s string, p int) bool {
	pattern := make([]byte, p) // 0 = still unknown
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '?' {
			continue
		}
		slot := &pattern[i%p]
		if *slot == 0 {
			*slot = c
		} else if *slot != c {
			return false
		}
	}
	return true
}

func run(input string) (any, any) {
	part1 := 0
	for b := range strings.Lines(input) {
		part1 += smallestPeriod(strings.TrimSuffix(b, "\n"))
	}

	return part1, smallestPeriod(strings.ReplaceAll(input, "\n", ""))
}

func main() {
	execute.Run(run, Tests, Puzzle, true)
}
