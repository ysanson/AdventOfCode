package main

import (
	"bytes"
	"math/bits"
	"slices"

	"github.com/ysanson/AdventOfCode/pkg/execute"
	"github.com/ysanson/AdventOfCode/pkg/twod"
)

const (
	N = 1 << iota
	E
	S
	W
)

// Each direction: its step in the grid (UP is +y in twod.Grid), its bit, and
// the bit pointing back.
var dirs = []struct {
	dx, dy   int
	bit, opp uint8
}{
	{0, 1, N, S},  // twod.UP
	{1, 0, E, W},  // twod.RIGHT
	{0, -1, S, N}, // twod.DOWN
	{-1, 0, W, E}, // twod.LEFT
}

var (
	shapes = []byte{'|', '-', 'F', '7', 'L', 'J'}
	cost   = []int{2, 3, 5, 7, 11, 13}
	conn   = []uint8{N | S, E | W, S | E, S | W, N | E, N | W}
)

// neighbor returns the index of the cell next to i in direction d, or false
// if that is off the grid or a '#'.
func neighbor(grid twod.Grid, i, d int) (int, bool) {
	x, y := i%grid.W+dirs[d].dx, i/grid.W+dirs[d].dy
	if x < 0 || x >= grid.W || y < 0 || y >= grid.H {
		return 0, false
	}
	n := y*grid.W + x
	return n, grid.Cells[n] != '#'
}

// fits reports whether shape s at cell i agrees with what the neighbour in
// direction d can still be.
func fits(grid twod.Grid, masks []uint8, i, s, d int) bool {
	want := conn[s]&dirs[d].bit != 0 // do I point at the neighbour?
	n, ok := neighbor(grid, i, d)
	if !ok {
		return !want // wall or edge: fine only if I don't point at it
	}
	nMask := masks[n]
	for t := range 6 {
		if nMask&(1<<t) == 0 {
			continue // neighbour can't be shape t anymore
		}
		pointsBack := conn[t]&dirs[d].opp != 0
		if pointsBack == want {
			return true // found one neighbour shape that agrees
		}
	}
	return false
}

// propagate removes every shape that can't fit with its neighbours. It only
// checks the cells in queue, and when a cell loses a shape its neighbours are
// queued to be checked again. It edits masks in place and returns false if
// some trace tile has no shape left, meaning this board can't be completed.
func propagate(grid twod.Grid, masks []uint8, queue []int) bool {
	queued := make([]bool, len(masks))
	for _, i := range queue {
		queued[i] = true
	}
	for len(queue) > 0 {
		i := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		queued[i] = false

		before := masks[i]
		for s := range 6 {
			if masks[i]&(1<<s) == 0 {
				continue // already ruled out
			}
			for d := range dirs {
				if !fits(grid, masks, i, s, d) {
					masks[i] &^= 1 << s // rule it out
					break               // one bad direction is enough
				}
			}
		}
		if masks[i] == 0 {
			return false // a trace tile with no possible shape
		}
		if masks[i] != before {
			for d := range dirs {
				if n, ok := neighbor(grid, i, d); ok && !queued[n] {
					queued[n] = true
					queue = append(queue, n)
				}
			}
		}
	}
	return true
}

// solve finds the single loop through every trace tile. It returns the solved
// masks, or nil if there is no way to finish this board.
func solve(grid twod.Grid, masks []uint8, queue []int, traces int) []uint8 {
	if !propagate(grid, masks, queue) || closesTooEarly(grid, masks, traces) {
		return nil // dead end
	}
	// Find the undecided cell with the fewest options left.
	cell, fewest := -1, 7
	for i, m := range masks {
		if n := bits.OnesCount8(m); n > 1 && n < fewest {
			cell, fewest = i, n
		}
	}
	if cell < 0 {
		return masks // every cell is solved, and it's one big loop
	}
	for s := range 6 {
		if masks[cell]&(1<<s) == 0 {
			continue
		}
		try := slices.Clone(masks)
		try[cell] = 1 << s
		// The cell itself and its neighbours need checking again.
		next := []int{cell}
		for d := range dirs {
			if n, ok := neighbor(grid, cell, d); ok {
				next = append(next, n)
			}
		}
		if result := solve(grid, try, next, traces); result != nil {
			return result
		}
	}
	return nil
}

// closesTooEarly follows chains of solved tiles. It returns true if one of
// them closes into a loop that doesn't cover all the trace tiles.
func closesTooEarly(grid twod.Grid, masks []uint8, traces int) bool {
	seen := make([]bool, len(masks))
	for start := range masks {
		if seen[start] || bits.OnesCount8(masks[start]) != 1 {
			continue
		}
		// Leave the start through the first direction its shape connects to.
		d := dirIndex(conn[bits.TrailingZeros8(masks[start])])
		cur, length := start, 0
		for {
			seen[cur] = true
			length++
			next, ok := neighbor(grid, cur, d)
			if !ok {
				break // can't happen after propagate, but don't crash
			}
			if next == start {
				return length < traces // closed: fine only if it's everything
			}
			if seen[next] || bits.OnesCount8(masks[next]) != 1 {
				break // reached an unsolved tile: the chain is still open
			}
			// Leave next through the connection we didn't come in by.
			d = dirIndex(conn[bits.TrailingZeros8(masks[next])] &^ dirs[d].opp)
			cur = next
		}
	}
	return false
}

// dirIndex returns the index in dirs of the lowest direction bit set in b.
func dirIndex(b uint8) int {
	for d := range dirs {
		if b&dirs[d].bit != 0 {
			return d
		}
	}
	return -1
}

// printTime adds up the print time of every solved tile.
func printTime(grid twod.Grid, masks []uint8) int {
	total := 0
	for i, m := range masks {
		if bits.OnesCount8(m) != 1 {
			continue
		}
		x, y := i%grid.W, i/grid.W
		rowFromTop := grid.H - 1 - y // twod.Grid has y = 0 at the bottom
		total += cost[bits.TrailingZeros8(m)] * (1 + rowFromTop + 1000*x)
	}
	return total
}

func run(input string) (any, any) {
	grid := twod.NewGridFromInput(input)
	masks := make([]uint8, len(grid.Cells))
	var all []int
	traces := 0
	for i, c := range grid.Cells {
		switch c {
		case '#':
			masks[i] = 0
			continue
		case '.':
			masks[i] = 0b111111
		default:
			masks[i] = 1 << bytes.IndexByte(shapes, c)
		}
		all = append(all, i)
		traces++
	}
	if !propagate(grid, masks, all) {
		panic("the board has no valid shapes")
	}
	part1 := printTime(grid, masks)

	solved := solve(grid, slices.Clone(masks), nil, traces)
	if solved == nil {
		panic("no single loop covers the board")
	}
	return part1, printTime(grid, solved)
}

func main() {
	execute.Run(run, Tests, Puzzle, true)
}
