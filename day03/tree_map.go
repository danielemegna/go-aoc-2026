package day03

import (
	"strings"
)

type TreeMap [][]bool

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
