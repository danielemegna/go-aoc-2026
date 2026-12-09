package day03

import (
	"github.com/stretchr/testify/assert"
	"os"
	"strings"
	"testing"
)

func TestSolveFirstPartWithProvidedExamples(t *testing.T) {
	assert.Equal(t, 2, CountTreeSquares(simulateFileContent([]string{
		".##..",
		".##.#",
		".....",
		"#.##.",
		"..##.",
	})))
	assert.Equal(t, 5, CountTreeSquares(simulateFileContent([]string{
		"#.#.#",
		".....",
		"#.#.#",
		".....",
		"#.#.#",
	})))
	assert.Equal(t, 30, CountTreeSquares(simulateFileContent([]string{
		"#####",
		"#####",
		"#####",
		"#####",
		"#####",
	})))
}

func TestSolveFirstPartWithFile(t *testing.T) {
	assert.Equal(t, 322, CountTreeSquares(readFileContent()))
}

func TestSolveSecondPartWithProvidedExamples(t *testing.T) {
	assert.Equal(t, 5, CountTreeSquaresIncludingRotated(simulateFileContent([]string{
		"#.###",
		".##.#",
		"##.##",
		".#.#.",
		".##.#",
	})))
	t.Skip("WIP")
	assert.Equal(t, 6, CountTreeSquaresIncludingRotated(simulateFileContent([]string{
		"..#....",
		"....#..",
		".#....#",
		"...#...",
		"#....#.",
		"..#....",
		"....#..",
	})))
	assert.Equal(t, 196, CountTreeSquaresIncludingRotated(simulateFileContent([]string{
		"#######",
		"#######",
		"#######",
		"#######",
		"#######",
		"#######",
		"#######",
	})))
}

func TestSolveSecondPartWithFile(t *testing.T) {
	t.Skip("WIP")
	assert.Equal(t, 322, CountTreeSquaresIncludingRotated(readFileContent()))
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
