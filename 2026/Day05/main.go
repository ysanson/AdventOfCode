package main

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/ysanson/AdventOfCode/pkg"
	"github.com/ysanson/AdventOfCode/pkg/execute"
)

const limit = 10000

// Op transforms a value, or fails if the operation is not applicable.
type Op func(v int) (int, error)

var (
	errNegative = errors.New("cannot append to a negative number")
	errDivZero  = errors.New("cannot divide by 0")
	errOneDigit = errors.New("only one digit, cannot remove it")
)

var (
	tokenRe   = regexp.MustCompile(`\[([^\]]*)\]`)
	appendRe  = regexp.MustCompile(`^(-?\d+)$`)
	mulRe     = regexp.MustCompile(`^\*(-?\d+)$`)
	divRe     = regexp.MustCompile(`^/(-?\d+)$`)
	replaceRe = regexp.MustCompile(`^(-?\d+)\s*->\s*(-?\d+)$`)
)

func parseOp(s string) (Op, error) {
	switch s {
	case "oct":
		return func(v int) (int, error) { return octal(v), nil }, nil
	case "bksp":
		return func(v int) (int, error) {
			if v < 10 {
				return 0, errOneDigit
			}
			return v / 10, nil
		}, nil
	}

	if m := appendRe.FindStringSubmatch(s); m != nil {
		n := pkg.MustAtoi(m[1])
		return func(v int) (int, error) {
			if v < 0 {
				return 0, errNegative
			}
			return v*10 + n, nil
		}, nil
	}
	if m := mulRe.FindStringSubmatch(s); m != nil {
		n := pkg.MustAtoi(m[1])
		return func(v int) (int, error) { return v * n, nil }, nil
	}
	if m := divRe.FindStringSubmatch(s); m != nil {
		n := pkg.MustAtoi(m[1])
		return func(v int) (int, error) {
			if n == 0 {
				return 0, errDivZero
			}
			return v / n, nil
		}, nil
	}
	if m := replaceRe.FindStringSubmatch(s); m != nil {
		fromN, toN := pkg.MustAtoi(m[1]), pkg.MustAtoi(m[2])
		if 0 <= fromN && fromN <= 9 && 0 <= toN && toN <= 9 {
			return func(v int) (int, error) { return replaceDigit(v, fromN, toN), nil }, nil
		}
		// General case (multi-digit or negative patterns): string replacement.
		from, to := strconv.Itoa(fromN), strconv.Itoa(toN)
		return func(v int) (int, error) {
			return strconv.Atoi(strings.ReplaceAll(strconv.Itoa(v), from, to))
		}, nil
	}
	return nil, fmt.Errorf("unknown token %q", s)
}

// octal returns the base-8 digits of v read as a base-10 number (e.g. 9 -> 11).
func octal(v int) int {
	if v < 0 {
		return -octal(-v)
	}
	res, pow := 0, 1
	for ; v > 0; v /= 8 {
		res += v % 8 * pow
		pow *= 10
	}
	return res
}

// replaceDigit replaces every decimal digit `from` of v by `to`.
// Same result as replacing in the string form and parsing back.
func replaceDigit(v, from, to int) int {
	if v < 0 {
		return -replaceDigit(-v, from, to)
	}
	if v == 0 {
		if from == 0 {
			return to
		}
		return 0
	}
	res, pow := 0, 1
	for ; v > 0; v /= 10 {
		d := v % 10
		if d == from {
			d = to
		}
		res += d * pow
		pow *= 10
	}
	return res
}

func Parse(input string) ([]Op, error) {
	var ops []Op
	for _, m := range tokenRe.FindAllStringSubmatch(input, -1) {
		op, err := parseOp(m[1])
		if err != nil {
			return nil, err
		}
		ops = append(ops, op)
	}
	return ops, nil
}

// applySequence applies ops in order starting from 0.
// It fails on any error or non-positive intermediate value, and stops early at limit.
func applySequence(ops ...Op) (int, bool) {
	v := 0
	for _, op := range ops {
		var err error
		if v, err = op(v); err != nil || v <= 0 {
			return 0, false
		}
		if v >= limit {
			break
		}
	}
	return v, true
}

// part1 sums the unique values produced by every sequence of 1 to 3 ops (with reuse).
func part1(ops []Op) int {
	unique := make(map[int]struct{})
	add := func(seq ...Op) {
		if v, ok := applySequence(seq...); ok {
			unique[v] = struct{}{}
		}
	}
	for _, i := range ops {
		add(i)
		for _, j := range ops {
			add(i, j)
			for _, k := range ops {
				add(i, j, k)
			}
		}
	}
	sum := 0
	for v := range unique {
		sum += v
	}
	return sum
}

// part2 sums every value reachable from 0 with any number of ops, staying below limit.
// Iterative DFS: an error or overflow leaves the value unchanged, so it is skipped.
func part2(ops []Op) int {
	visited := make([]bool, limit)
	visited[0] = true
	stack := []int{0}
	sum := 0

	for len(stack) > 0 {
		v := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		sum += v

		for _, op := range ops {
			next, err := op(v)
			if err != nil || next < 0 || next >= limit || visited[next] {
				continue
			}
			visited[next] = true
			stack = append(stack, next)
		}
	}
	return sum
}

func run(input string) (any, any) {
	ops, err := Parse(input)
	if err != nil {
		fmt.Println(err)
		return 0, 0
	}
	return part1(ops), part2(ops)
}

func main() {
	execute.Run(run, Tests, Puzzle, true)
}
