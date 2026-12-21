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

func ColorFrom(r rune) Color {
	switch r {
		case 'r' : return Red
		case 'o' : return Orange
		case 'y' : return Yellow
		case 'g' : return Green
		case 'b' : return Blue
		case 'v' : return Violet
		default: return Unknown
	}
}

func CalculateRequiredInstructionsToPrint(source Barcode) int {
	b := source.PadUnknown()
	if len(b) == 0 {
		return 1
	}

	baseStamp := []Color{b[0]}
	stamp := slices.Clone(baseStamp)

	for i := 1; i < len(b); i++ {
		if b[i] == Unknown {
			continue
		}

		stampIndex := i % len(stamp)
		if(stamp[stampIndex] == Unknown) {
			stamp[stampIndex] = b[i]
			continue;
		}

		if b[i] == stamp[stampIndex] {
			continue
		}

		baseStamp = append(baseStamp, Unknown)
		stamp = slices.Clone(baseStamp)
		i = 1
	}

	return len(stamp)
}

func (b Barcode) PadUnknown() Barcode {
	start := b.firstKnownColorIndex()
	if start == -1 {
		return Barcode{}
	}

	end := b.lastKnownColorIndex()
	return b[start : end+1]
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
