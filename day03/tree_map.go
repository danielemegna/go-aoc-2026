package day03

import (
	"strings"
)

type TreeMap [][]bool

func (m TreeMap) TreeSquaresCount() int {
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

func (m TreeMap) TreeSquaresCountIncludingRotated() int {
	return 1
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
