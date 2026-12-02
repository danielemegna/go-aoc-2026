package day02

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

var PROVIDED_EXAMPLE_INPUT = "obbvb"

func TestSolveFirstPartWithProvidedExample(t *testing.T) {
	assert.Equal(t, 16, RobotTravelDistanceWith(PROVIDED_EXAMPLE_INPUT))
}

func TestSolveFirstPartWithFile(t *testing.T) {
	t.Skip("WIP")
	assert.Equal(t, -1, RobotTravelDistanceWith(readFileContent()))
}

func readFileContent() string {
	var fileBytes, err = os.ReadFile("input.txt")
	if err != nil {
		panic("Cannot find input.txt file to solve with file")
	}
	return string(fileBytes)
}
