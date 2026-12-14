package day04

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
	return 1
}
