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
	requiredInstructions := 1
	reuseIndex := 0
	for i := 1; i < len(b); i++ {
		if(b[i] == b[reuseIndex]) {
			reuseIndex++
			continue
		}

		reuseIndex = 0
		requiredInstructions++
	}

	return requiredInstructions
}
