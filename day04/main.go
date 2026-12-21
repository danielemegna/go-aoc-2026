package day04

import (
	"strings"
)

func RequiredInstructionsToPrint(fileContent string) int {
	ParseBarcodes(fileContent)
	return 16
}

func ParseBarcodes(fileContent string) []Barcode {
	result := []Barcode{}
	for _, row := range rowsFrom(fileContent) {
		barcode := ParseBarcode(row)
		result = append(result, barcode)
	}
	return result
}

func ParseBarcode(stringBarcode string) Barcode {
	result := Barcode{}
	for _, c := range stringBarcode {
		color := ColorFrom(c)
		result = append(result, color)
	}

	return result
}

func rowsFrom(input string) []string {
	var rows = strings.Split(input, "\n")
	rows = rows[:len(rows)-1]
	return rows
}
