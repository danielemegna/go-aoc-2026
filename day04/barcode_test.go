package day04

import (
	"github.com/stretchr/testify/assert"
	"strconv"
	"testing"
)

func TestSingleInstructionRequiredToPrintWithoutUnknown(t *testing.T) {
	testCases := []Barcode{
		{Red},
		{Violet, Violet},
		{Orange, Orange, Orange},
		{Blue, Blue, Blue, Blue, Blue, Blue},
	}

	for index, testCase := range testCases {
		t.Run("Test case #"+strconv.Itoa(index+1), func(t *testing.T) {
			assert.Equal(t, 1, CalculateRequiredInstructionsToPrint(testCase))
		})
	}
}

func TestThreeInstructionRequiredToPrintWithoutUnknown(t *testing.T) {
	testCases := []Barcode{
		{Red, Green, Blue},
		{Red, Green, Blue, Red, Green, Blue},
		{Orange, Red, Violet, Orange, Red},
	}

	for index, testCase := range testCases {
		t.Run("Test case #"+strconv.Itoa(index+1), func(t *testing.T) {
			assert.Equal(t, 3, CalculateRequiredInstructionsToPrint(testCase))
		})
	}
}
