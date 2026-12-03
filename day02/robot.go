package day02

import (
	"strings"

	"github.com/samber/lo"
)

type Robot struct {
	program []int
}

func BuildRobotWithProgram(program string) Robot {
	programAsInt := lo.Map(strings.Split(program, ""), func(step string, _ int) int {
		switch step {
			case "o": return 1
			case "y": return 2
			case "g": return 3
			case "b": return 4
			case "v": return 5
			default: return 0
		}
	})
	return Robot{programAsInt}
}

func (this Robot) TotalDistance() int {
	position := 0
	distance := 0
	for _, step := range this.program {
		distance += distanceToReach(position, step)
		position = step
	}

	return distance
}

func distanceToReach(from int, to int) int {
	if from < to {
		return to - from
	}

	return (6 - from) + to
}
