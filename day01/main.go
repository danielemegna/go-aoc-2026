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
	ids := lo.Map(rows, func(row string, _ int) int {
		n, _ := strconv.Atoi(row)
		return n
	})

	idsCounting := lo.Entries(lo.CountValues(ids))
	slices.SortFunc(idsCounting, func(a, b lo.Entry[int, int]) int {
		return cmp.Compare(b.Value, a.Value)
	})

	threeMostCommonIds := lo.Map(idsCounting[:3], func(entry lo.Entry[int, int], _ int) int {
		return entry.Key
	})
	return lo.Product(threeMostCommonIds)
}

func ThreeLeastCommonIdsProduct(fileContent string) int {
	rows := rowsFrom(fileContent)
	ids := lo.Map(rows, func(row string, _ int) int {
		n, _ := strconv.Atoi(row)
		return n
	})

	idsCounting := lo.Entries(lo.CountValues(ids))
	slices.SortFunc(idsCounting, func(a, b lo.Entry[int, int]) int {
		return cmp.Compare(b.Value, a.Value)
	})

	threeLeastCommonIds := lo.Map(idsCounting[len(idsCounting)-3:], func(entry lo.Entry[int, int], _ int) int {
		return entry.Key
	})
	return lo.Product(threeLeastCommonIds)
}

func rowsFrom(input string) []string {
	var rows = strings.Split(input, "\n")
	rows = rows[:len(rows)-1]
	return rows
}
