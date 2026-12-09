package day03

import (
	"strings"
)

type TreeMap [][]bool

func (m TreeMap) TreeSquaresCount() int {
	return m.treeSquaresCount(false)
}

func (m TreeMap) TreeSquaresCountIncludingRotated() int {
	return m.treeSquaresCount(true)
}

func (m TreeMap) treeSquaresCount(includeRotated bool) int {
	height := len(m)
	width := len(m[0])

	treeXs, treeYs := []int{}, []int{}
	for y, row := range m {
		for x, tree := range row {
			if tree {
				treeXs = append(treeXs, x)
				treeYs = append(treeYs, y)
			}
		}
	}

	// Treat every ordered pair of trees as a directed edge of a square.
	// Rotating the edge vector (dx, dy) by 90° gives (-dy, dx), so the
	// remaining corners are (x2-dy, y2+dx) and (x1-dy, y1+dx).
	// Count each square only once, through a single canonical edge:
	// exactly one of its four directed edges points eastward and not
	// northward (dx > 0 and dy >= 0, with y growing downwards).
	count := 0
	for i := range treeXs {
		for j := range treeXs {
			dx, dy := treeXs[j]-treeXs[i], treeYs[j]-treeYs[i]
			if dx <= 0 || dy < 0 {
				continue
			}

			// After the filter above, a grid-aligned square is counted
			// through its horizontal top edge (dy == 0); dy > 0 edges
			// belong to rotated squares.
			if !includeRotated && dy != 0 {
				continue
			}

			x3, y3 := treeXs[j]-dy, treeYs[j]+dx
			x4, y4 := treeXs[i]-dy, treeYs[i]+dx
			if x3 < 0 || x3 >= width || y3 < 0 || y3 >= height ||
				x4 < 0 || x4 >= width || y4 < 0 || y4 >= height {
				continue
			}
			if m.IsThereATree(x3, y3) && m.IsThereATree(x4, y4) {
				count++
			}
		}
	}

	return count
}

func (t TreeMap) IsThereATree(x int, y int) bool { return t[y][x] }

func BuildTreeMap(input string) TreeMap {
	rows := rowsFrom(input)

	treeMap := TreeMap{}
	for _, row := range rows {
		treeRow := []bool{}
		for _, r := range []rune(row) {
			treeRow = append(treeRow, r == '#')
		}
		treeMap = append(treeMap, treeRow)
	}

	return treeMap
}

func rowsFrom(input string) []string {
	var rows = strings.Split(input, "\n")
	rows = rows[:len(rows)-1]
	return rows
}
