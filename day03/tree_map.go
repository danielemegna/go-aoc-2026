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
	if includeRotated {
		height := len(m)
		width := len(m[0])
		squaresCounter := 0

		// Iterate through all pairs of points that could be adjacent vertices of a square
		for y1 := 0; y1 < height; y1++ {
			for x1 := 0; x1 < width; x1++ {
				if !m.IsThereATree(x1, y1) {
					continue
				}

				for y2 := 0; y2 < height; y2++ {
					for x2 := 0; x2 < width; x2++ {
						if !m.IsThereATree(x2, y2) {
							continue
						}

						// Calculate vector from (x1,y1) to (x2,y2)
						dx := x2 - x1
						dy := y2 - y1

						// Skip zero vector (same point)
						if dx == 0 && dy == 0 {
							continue
						}

						// Calculate the other two points of the square:
						// p3 = (x2 - dy, y2 + dx), p4 = (x1 - dy, y1 + dx)
						p3_x := x2 - dy
						p3_y := y2 + dx
						p4_x := x1 - dy
						p4_y := y1 + dx

						// Check if the other two points are within bounds and are trees
						if p3_x >= 0 && p3_x < width && p3_y >= 0 && p3_y < height &&
							p4_x >= 0 && p4_x < width && p4_y >= 0 && p4_y < height &&
							m.IsThereATree(p3_x, p3_y) && m.IsThereATree(p4_x, p4_y) {
							squaresCounter++
						}
					}
				}
			}
		}

		// Each square is counted 4 times (once per edge), so divide by 4
		return squaresCounter / 4
	}

	height := len(m)
	width := len(m[0])

	squaresCounter := 0
	for y := 0; y < height-1; y++ {
		for x := 0; x < width-1; x++ {

			if !m.IsThereATree(x, y) {
				continue
			}

			for x2 := x + 1; x2 < width; x2++ {
				if !m.IsThereATree(x2, y) {
					continue
				}

				squareSize := x2 - x
				y2 := y + squareSize
				if y2 >= height {
					continue
				}

				if m.IsThereATree(x2, y2) && m.IsThereATree(x, y2) {
					squaresCounter++
				}
			}
		}

	}

	return squaresCounter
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
