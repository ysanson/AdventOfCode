package twod

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"sort"
	"strings"
)

type Map map[Vector]any

// NewMapFromInput set every character from the input string into a Map object
// based on its coordinate. Every vector in the map is positive, which means that
// the bottom left of the input will be at the origin of the Map.
func NewMapFromInput(input string) Map {
	m := make(Map, len(input))
	lines := strings.Split(input, "\n")
	for j, line := range lines {
		for i, char := range line {
			m[NewVector(i, len(lines)-1-j)] = char
		}
	}
	return m
}

func (m Map) Equal(m2 Map) bool {
	matches := 0
	for k, v1 := range m {
		v2, exist := m2[k]
		if exist && v2 == v1 {
			matches++
		}
	}
	return matches == len(m)
}

func (m Map) Clone() Map {
	clone := make(Map)
	maps.Copy(clone, m)
	return clone
}

func (m Map) Merge(m2 Map) Map {
	clone := m.Clone()
	maps.Copy(clone, m2)
	return clone
}

func (m Map) Filter(matches ...any) Map {
	clone := make(Map)
	for k, v := range m {
		if hasMatch(v, matches) {
			clone[k] = v
		}
	}
	return clone
}

func (m Map) FilterOut(matches ...any) Map {
	clone := make(Map)
	for k, v := range m {
		if !hasMatch(v, matches) {
			clone[k] = v
		}
	}
	return clone
}

func (m Map) RotateLeft() Map {
	clone := make(Map)
	for k, v := range m {
		clone[k.Rotate(math.Pi/2)] = v
	}
	return clone
}

func (m Map) RotateRight() Map {
	clone := make(Map)
	for k, v := range m {
		clone[k.Rotate(-math.Pi/2)] = v
	}
	return clone
}

func (m Map) Translate(move Vector) Map {
	clone := make(Map)
	for k, v := range m {
		clone[k+move] = v
	}
	return clone
}

func (m Map) InvertY() Map {
	clone := make(Map)
	for k, v := range m {
		clone[NewVector(k.X(), -k.Y())] = v
	}
	return clone
}

func (m Map) SetPositive() Map {
	return m.Translate(-m.FindBottomLeft())
}

func (m Map) ToSlice() []Vector {
	slice := []Vector(nil)
	for k := range m {
		slice = append(slice, k)
	}
	return slice
}

// SortByDist will sort the sliced map by distance from the given position (lowest to max).
// If two points have the same distance the order will be based on radian angle (lowest to max).
func (m Map) SortByDist(from Vector) []Vector {
	return sortByDist(m.ToSlice(), from)
}

func sortByDist(points []Vector, from Vector) []Vector {
	sort.Slice(points, func(i, j int) bool {
		if points[i].DistFrom(from) < points[j].DistFrom(from) {
			return true
		}
		if points[i].DistFrom(from) > points[j].DistFrom(from) {
			return false
		}
		return points[i].AngleFrom(from) < points[j].AngleFrom(from)
	})
	return points
}

func (m Map) SortValuesByDist(from Vector) []any {
	sortedValues := []any(nil)
	for _, k := range m.SortByDist(from) {
		sortedValues = append(sortedValues, m[k])
	}
	return sortedValues
}

func (m Map) Find(matches ...any) []Vector {
	founds := []Vector(nil)
	for k, v := range m {
		if hasMatch(v, matches) {
			founds = append(founds, k)
		}
	}
	return sortByDist(founds, 0)
}

// FindPattern looks for a pattern in a map and return a list of pattern start points.
func (m Map) FindPattern(pattern Map, matchValue bool) []Vector {
	firstPoint := pattern.FindBottomFirstColumn()
	if firstPoint != 0 {
		pattern = pattern.Translate(-firstPoint)
	}
	for i := range 8 {
		matches := m.findExactPattern(pattern, matchValue)
		if len(matches) != 0 {
			return matches
		}

		m = m.RotateRight() // try every rotation
		if i%4 == 3 {
			m = m.InvertY() // try every inversion
		}
	}
	return nil
}

func (m Map) findExactPattern(pattern Map, matchValue bool) []Vector {
	matches := []Vector(nil)
looking:
	for k := range m {
		for k2, value2 := range pattern {
			value, exist := m[k+k2]
			if !exist || (matchValue && value != value2) {
				continue looking
			}
		}
		matches = append(matches, k)
	}
	return matches
}

// FindBottomFirstColumn returns a point that is the most bottom left point of the map.
// This point exists in the actual map.
func (m Map) FindBottomFirstColumn() Vector {
	p := Vector(0)
	set := false
	for k := range m {
		switch {
		case !set:
			set = true
			p = k
		case k.X() < p.X() ||
			k.X() == p.X() && k.Y() < p.Y():
			p = k
		}
	}
	return p
}

// bounds returns the extreme coordinates of the map, all 0 for an empty map.
func (m Map) bounds() (minX, minY, maxX, maxY int) {
	set := false
	for k := range m {
		x, y := k.X(), k.Y()
		if !set {
			set = true
			minX, minY, maxX, maxY = x, y, x, y
			continue
		}
		minX, maxX = min(minX, x), max(maxX, x)
		minY, maxY = min(minY, y), max(maxY, y)
	}
	return
}

// FindTopLeft returns a point that represent the top left corner of a squared map only composed of the match values.
// This point might not exist on the actual map.
func (m Map) FindTopLeft() Vector {
	minX, _, _, maxY := m.bounds()
	return NewVector(minX, maxY)
}

// FindTopRight returns a point that represent the top right corner of a squared map only composed of the match values.
// This point might not exist on the actual map.
func (m Map) FindTopRight() Vector {
	_, _, maxX, maxY := m.bounds()
	return NewVector(maxX, maxY)
}

// FindBottomLeft returns a point that represent the bottom left corner of a squared map only composed of the match values.
// This point might not exist on the actual map.
func (m Map) FindBottomLeft() Vector {
	minX, minY, _, _ := m.bounds()
	return NewVector(minX, minY)
}

// FindBottomRight returns a point that represent the bottom right corner of a squared map only composed of the match values.
// This point might not exist on the actual map.
func (m Map) FindBottomRight() Vector {
	_, minY, maxX, _ := m.bounds()
	return NewVector(maxX, minY)
}

// Width returns width of the map.
func (m Map) Width() int {
	minX, _, maxX, _ := m.bounds()
	return maxX - minX + 1
}

// Height returns height of the map.
func (m Map) Height() int {
	_, minY, _, maxY := m.bounds()
	return maxY - minY + 1
}

func (m Map) String() string {
	topLeft := m.FindTopLeft()
	botRight := m.FindBottomRight()

	// start with headers
	var s strings.Builder
	s.WriteString(lineHeaderString(topLeft.X(), botRight.X()))

	// display map
	grad := 0
	for j := topLeft.Y(); j >= botRight.Y(); j-- {
		if grad%5 == 0 {
			fmt.Fprintf(&s, "%d\t ┤", j)
		} else {
			s.WriteString("\t │")
		}
		for i := topLeft.X(); i <= botRight.X(); i++ {
			v, exist := m[NewVector(i, j)]
			if exist {
				s.WriteString(printValue(v))
			} else {
				s.WriteString(" ")
			}
		}
		s.WriteString("\n")
		grad++
	}
	return s.String()
}

func (m Map) FindNeighbors(fromPos Vector) map[string]Vector {
	neighbors := make(map[string]Vector, 4)
	if _, ok := m[fromPos+UP]; ok {
		neighbors["up"] = fromPos + UP
	}
	if _, ok := m[fromPos+DOWN]; ok {
		neighbors["down"] = fromPos + DOWN
	}
	if _, ok := m[fromPos+LEFT]; ok {
		neighbors["left"] = fromPos + LEFT
	}
	if _, ok := m[fromPos+RIGHT]; ok {
		neighbors["right"] = fromPos + RIGHT
	}
	return neighbors
}

func printValue(v any) string {
	ascii, isASCII := v.(int32)
	if isASCII {
		return fmt.Sprintf("%c", ascii)
	}
	return fmt.Sprint(v)
}

func lineHeaderString(leftX, rightX int) string {
	var header1 strings.Builder
	header1.WriteString("\t  ")
	var header2 strings.Builder
	header2.WriteString("\t ┌")
	grad := 0
	for i := leftX; i <= rightX; i++ {
		if grad%5 == 0 {
			n := fmt.Sprint(i)
			i += len(n) - 1
			grad += len(n) - 1
			header1.WriteString(n)
			header2.WriteRune('┴')
			header2.WriteString(strings.Repeat("─", len(n)-1))
		} else {
			header1.WriteRune(' ')
			header2.WriteRune('─')
		}
		grad++
	}
	return header1.String() + "\n" + header2.String() + "\n"
}

func hasMatch(v any, matches []any) bool {
	if len(matches) == 0 {
		return true
	}
	return slices.Contains(matches, v)
}

func (m Map) IsColumnSame(startPoint Vector) bool {
	for y := 0; y < m.Height(); y++ {
		newPos := NewVector(startPoint.X(), y)
		if m[newPos] != m[startPoint] {
			return false
		}
	}
	return true
}

func (m Map) IsLineSame(startPoint Vector) bool {
	for x := 0; x < m.Width(); x++ {
		newPos := NewVector(x, startPoint.Y())
		if m[newPos] != m[startPoint] {
			return false
		}
	}
	return true
}

func (m Map) DuplicateLine(y int) Map {
	clone := make(Map)
	for k, v := range m {
		if k.Y() >= y {
			clone[NewVector(k.X(), y+1)] = v
		} else {
			clone[k] = v
		}
	}

	return clone
}

func (m Map) DuplicateColumn(x int) Map {
	clone := make(Map)
	for k, v := range m {
		if k.X() >= x {
			clone[NewVector(x+1, k.Y())] = v
		} else {
			clone[k] = v
		}
	}

	return clone
}

func (m Map) Print() {
	for i := m.Height() - 1; i > 0; i-- {
		for j := 0; j < m.Width(); j++ {
			fmt.Print(m[NewVector(j, i)])
		}
		fmt.Println()
	}
}

func (m Map) UpdatePosition(pos Vector, replacement any) {
	m[pos] = replacement
}

// TODO: render map
