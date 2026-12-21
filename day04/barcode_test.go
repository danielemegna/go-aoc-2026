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

func TestSingleInstructionRequiredToPrintWithUnknown(t *testing.T) {
	testCases := []Barcode{
		{Red, Unknown},
		{Violet, Unknown, Violet},
		{Blue, Unknown, Blue, Unknown, Blue, Blue},
	}

	for index, testCase := range testCases {
		t.Run("Test case #"+strconv.Itoa(index+1), func(t *testing.T) {
			assert.Equal(t, 1, CalculateRequiredInstructionsToPrint(testCase))
		})
	}
}

func TestTwoInstructionRequiredToPrintWithUnknown(t *testing.T) {
	testCases := []Barcode{
		{Orange, Unknown, Unknown, Violet},
	}

	for index, testCase := range testCases {
		t.Run("Test case #"+strconv.Itoa(index+1), func(t *testing.T) {
			assert.Equal(t, 2, CalculateRequiredInstructionsToPrint(testCase))
		})
	}
}

func TestSomeInstructionRequiredToPrintWithUnknown(t *testing.T) {
	testCases := []struct {
		barcode  Barcode
		expected int
	}{
		{barcode: Barcode{Unknown, Red, Violet}, expected: 2},
		{barcode: Barcode{Blue, Green, Unknown, Violet}, expected: 4}, // TODO fix this
		{barcode: Barcode{Unknown, Unknown, Blue, Green, Unknown, Violet, Unknown, Unknown}, expected: 4}, // TODO fix this
		{barcode: Barcode{Orange, Unknown, Unknown, Violet, Unknown, Unknown, Unknown, Yellow}, expected: 5},
		{barcode: Barcode{Unknown, Unknown, Red, Unknown, Unknown, Unknown, Unknown, Unknown}, expected: 1},
		{barcode: Barcode{Unknown, Unknown, Unknown}, expected: 1},
	}

	for index, testCase := range testCases {
		t.Run("Test case #"+strconv.Itoa(index+1), func(t *testing.T) {
			assert.Equal(t, testCase.expected, CalculateRequiredInstructionsToPrint(testCase.barcode))
		})
	}
}

func TestSpecialCaseThatNeverFind(t *testing.T) {
	barcode := Barcode{Green, Unknown, Orange, Unknown, Blue, Green, Red}
	assert.Equal(t, 5, CalculateRequiredInstructionsToPrint(barcode))
}
