package day02

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestRobotWithEmptyProgram(t *testing.T) {
	robot := BuildRobotWithProgram("")
	assert.Equal(t, 0, robot.TotalDistance());
}

func TestRobotWithShortPrograms(t *testing.T) {
	robot := BuildRobotWithProgram("o")
	assert.Equal(t, 1, robot.TotalDistance());
	robot = BuildRobotWithProgram("y")
	assert.Equal(t, 2, robot.TotalDistance());
	robot = BuildRobotWithProgram("b")
	assert.Equal(t, 4, robot.TotalDistance());
	robot = BuildRobotWithProgram("v")
	assert.Equal(t, 5, robot.TotalDistance());
	robot = BuildRobotWithProgram("r")
	assert.Equal(t, 6, robot.TotalDistance());
}

func TestRobotWithTwoStepSimplePrograms(t *testing.T) {
	robot := BuildRobotWithProgram("ob")
	assert.Equal(t, 1 + 3, robot.TotalDistance());
	robot = BuildRobotWithProgram("yg")
	assert.Equal(t, 2 + 1, robot.TotalDistance());
	robot = BuildRobotWithProgram("yv")
	assert.Equal(t, 2 + 3, robot.TotalDistance());
}

func TestRobotWithProvidedExamplesPrograms(t *testing.T) {
	robot := BuildRobotWithProgram("obbvb")
	assert.Equal(t, 16, robot.TotalDistance());
	robot = BuildRobotWithProgram("roygbv")
	assert.Equal(t, 11, robot.TotalDistance());
	robot = BuildRobotWithProgram("vbgyor")
	assert.Equal(t, 30, robot.TotalDistance());
	robot = BuildRobotWithProgram("vvvvvv")
	assert.Equal(t, 35, robot.TotalDistance());
}
