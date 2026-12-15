package day04

import "slices"

type Barcode []Color

type Color int

const (
	Red Color = iota
	Orange
	Yellow
	Green
	Blue
	Violet
	Unknown
)

func CalculateRequiredInstructionsToPrint(b Barcode) int {
	requiredInstructions := 1
	reuseIndex := 0
	for i := 1; i < len(b); i++ {
		currentColor := b[i]
		reusedColor := b[reuseIndex]
		if currentColor == reusedColor || currentColor == Unknown || reusedColor == Unknown {
			reuseIndex++
			continue
		}

		reuseIndex = 0
		requiredInstructions++
	}

	return requiredInstructions
}

func (b Barcode) firstKnownColorIndex() int {
	for i, color := range b {
		if color != Unknown {
			return i
		}
	}

	return -1
}

func (b Barcode) lastKnownColorIndex() int {
	for i, color := range slices.Backward(b) {
		if color != Unknown {
			return i
		}
	}

	return -1
}
