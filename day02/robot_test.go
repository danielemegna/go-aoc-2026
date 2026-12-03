package day02

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDistanceWithEmptyProgram(t *testing.T) {
	robot := BuildRobotWithProgram("")
	assert.Equal(t, 0, robot.TotalDistance())
}

func TestDistanceWithShortPrograms(t *testing.T) {
	robot := BuildRobotWithProgram("o")
	assert.Equal(t, 1, robot.TotalDistance())
	robot = BuildRobotWithProgram("y")
	assert.Equal(t, 2, robot.TotalDistance())
	robot = BuildRobotWithProgram("b")
	assert.Equal(t, 4, robot.TotalDistance())
	robot = BuildRobotWithProgram("v")
	assert.Equal(t, 5, robot.TotalDistance())
	robot = BuildRobotWithProgram("r")
	assert.Equal(t, 6, robot.TotalDistance())
}

func TestDistanceWithTwoStepSimplePrograms(t *testing.T) {
	robot := BuildRobotWithProgram("ob")
	assert.Equal(t, 1+3, robot.TotalDistance())
	robot = BuildRobotWithProgram("yg")
	assert.Equal(t, 2+1, robot.TotalDistance())
	robot = BuildRobotWithProgram("yv")
	assert.Equal(t, 2+3, robot.TotalDistance())
}

func TestDistanceWithProvidedExamplesPrograms(t *testing.T) {
	robot := BuildRobotWithProgram("obbvb")
	assert.Equal(t, 16, robot.TotalDistance())
	robot = BuildRobotWithProgram("roygbv")
	assert.Equal(t, 11, robot.TotalDistance())
	robot = BuildRobotWithProgram("vbgyor")
	assert.Equal(t, 30, robot.TotalDistance())
	robot = BuildRobotWithProgram("vvvvvv")
	assert.Equal(t, 35, robot.TotalDistance())
}

func TestBestRearrangedProgram(t *testing.T) {
	actual := BuildRobotWithProgram("rybryb").BestRearrangedProgram()
	assert.Equal(t, "rrbbyy", actual)
	assert.Equal(t, 32, BuildRobotWithProgram(actual).TotalDistance())

	actual = BuildRobotWithProgram("vrvbvg").BestRearrangedProgram()
	assert.Equal(t, "rvvvbg", actual)
	assert.Equal(t, 33, BuildRobotWithProgram(actual).TotalDistance())

	actual = BuildRobotWithProgram("groovyyoyo").BestRearrangedProgram()
	assert.Equal(t, "rvgyyyoooo", actual)
	assert.Equal(t, 55, BuildRobotWithProgram(actual).TotalDistance())

	actual = BuildRobotWithProgram("roygbvroygbvroygbv").BestRearrangedProgram()
	assert.Equal(t, "rrrvvvbbbgggyyyooo", actual)
	assert.Equal(t, 103, BuildRobotWithProgram(actual).TotalDistance())
}
