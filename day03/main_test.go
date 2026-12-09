package day03

import (
	"github.com/stretchr/testify/assert"
	"os"
	"strings"
	"testing"
)

var TWO_SQUARES_EXAMPLE_INPUT_LINES = []string{
	".##..",
	".##.#",
	".....",
	"#.##.",
	"..##.",
}

var FIVE_SQUARES_EXAMPLE_INPUT_LINES = []string{
	"#.#.#",
	".....",
	"#.#.#",
	".....",
	"#.#.#",
}

var THIRTY_SQUARES_EXAMPLE_INPUT_LINES = []string{
	"#####",
	"#####",
	"#####",
	"#####",
	"#####",
}

func TestSolveFirstPartWithProvidedExamples(t *testing.T) {
	assert.Equal(t, 2, CountTreeSquares(simulateFileContent(TWO_SQUARES_EXAMPLE_INPUT_LINES)))
	t.Skip("WIP")
	assert.Equal(t, 5, CountTreeSquares(simulateFileContent(FIVE_SQUARES_EXAMPLE_INPUT_LINES)))
	assert.Equal(t, 30, CountTreeSquares(simulateFileContent(THIRTY_SQUARES_EXAMPLE_INPUT_LINES)))
}

func TestSolveFirstPartWithFile(t *testing.T) {
	t.Skip("WIP")
	assert.Equal(t, -1, CountTreeSquares(readFileContent()))
}

func simulateFileContent(inputLines []string) string {
	return strings.Join(inputLines, "\n") + "\n"
}

func readFileContent() string {
	var fileBytes, err = os.ReadFile("input.txt")
	if err != nil {
		panic("Cannot find input.txt file to solve with file")
	}
	return string(fileBytes)
}
