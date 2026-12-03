package day02

import (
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
