package day02

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSolveFirstPartWithProvidedExample(t *testing.T) {
	fileContent := simulateFileContent("obbvb")
	assert.Equal(t, 16, RobotTravelDistanceWith(fileContent))
}

func TestSolveFirstPartWithFile(t *testing.T) {
	assert.Equal(t, 3577, RobotTravelDistanceWith(readFileContent()))
}

func TestSolveSecondPartWithProvidedExample(t *testing.T) {
	fileContent := simulateFileContent("rybryb")
	assert.Equal(t, 32, RobotTravelDistanceUsingTheBestRearrangedProgram(fileContent))
}

func TestSolveSecondPartWithFile(t *testing.T) {
	t.Skip("WIP")
	assert.Equal(t, -1, RobotTravelDistanceUsingTheBestRearrangedProgram(readFileContent()))
}

func simulateFileContent(inputLine string) string {
	return inputLine + "\n"
}

func readFileContent() string {
	fileBytes, err := os.ReadFile("input.txt")
	if err != nil {
		panic("Cannot find input.txt file to solve with file")
	}
	return string(fileBytes)
}
