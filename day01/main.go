package day01

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/samber/lo"
)

func ThreeMostCommonIdsProduct(fileContent string) int {
	rows := rowsFrom(fileContent)
	ids := toIntSlice(rows)
	sortedIds := sortByOccurrence(ids)
	threeMostCommonIds := sortedIds[:3]
	return lo.Product(threeMostCommonIds)
}

func ThreeLeastCommonIdsProduct(fileContent string) int {
	rows := rowsFrom(fileContent)
	ids := toIntSlice(rows)
	sortedIds := sortByOccurrence(ids)
	threeLeastCommonIds := sortedIds[len(sortedIds)-3:]
	return lo.Product(threeLeastCommonIds)
}

func sortByOccurrence(slice []int) []int {
	countedValues := lo.Entries(lo.CountValues(slice))
	slices.SortFunc(countedValues, func(a, b lo.Entry[int, int]) int {
		return cmp.Compare(b.Value, a.Value)
	})
	return lo.Map(countedValues, func(entry lo.Entry[int, int], _ int) int {
		return entry.Key
	})
}

func toIntSlice(rows []string) []int {
	return lo.Map(rows, func(row string, _ int) int {
		n, _ := strconv.Atoi(row)
		return n
	})
}

func rowsFrom(input string) []string {
	var rows = strings.Split(input, "\n")
	rows = rows[:len(rows)-1]
	return rows
}
