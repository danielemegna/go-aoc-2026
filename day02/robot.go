package day02

import (
	"slices"

	"github.com/samber/lo"
)

type Robot struct {
	program []int
}

func BuildRobotWithProgram(program string) Robot {
	programAsInt := stringProgramToIntArray(program)
	return Robot{programAsInt}
}

func (this Robot) TotalDistance() int {
	position := 0
	distance := 0
	for _, programStep := range this.program {
		distance += distanceToReach(position, programStep)
		position = programStep
	}

	return distance
}

func (this Robot) BestRearrangedProgram() string {
	bestRearrangedProgram := []int{}
	bestNextStep := 0

	remaining := slices.Clone(this.program)
	for len(remaining) > 0 {
		bestStepIndex := slices.Index(remaining, bestNextStep)
		if bestStepIndex == -1 {
			bestNextStep = (bestNextStep + 5) % 6
			continue
		}

		bestRearrangedProgram = append(bestRearrangedProgram, bestNextStep)
		remaining = slices.Delete(remaining, bestStepIndex, bestStepIndex+1)
	}

	return intArrayProgramToString(bestRearrangedProgram)
}

func distanceToReach(from int, to int) int {
	if from < to {
		return to - from
	}

	return (6 - from) + to
}

func stringProgramToIntArray(program string) []int {
	return lo.Map([]rune(program), func(programStep rune, _ int) int {
		return colorToInt(programStep)
	})
}

func intArrayProgramToString(program []int) string {
	runes := lo.Map(program, func(programStep int, _ int) rune {
		return intToColor(programStep)
	})
	return string(runes)
}

func intToColor(i int) rune {
	return map[int]rune{
		0: 'r',
		1: 'o',
		2: 'y',
		3: 'g',
		4: 'b',
		5: 'v',
	}[i]
}

func colorToInt(r rune) int {
	return map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}[r]
}
