package day03

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestBuildTreeMapReturnsATwoDimensionalSliceOfBooleans(t *testing.T) {
	fileContent := simulateFileContent([]string{
		".##..",
		".#..#",
		".....",
		".....",
		"..##.",
	})

	treeMap := BuildTreeMap(fileContent)

	assert.Equal(t, 5, len(treeMap))
	assert.Equal(t, 5, len(treeMap[0]))
	assert.False(t, treeMap[0][0])
	assert.True(t, treeMap[0][1])
	assert.True(t, treeMap[0][2])
	assert.False(t, treeMap[4][0])
	assert.True(t, treeMap[4][3])
	assert.False(t, treeMap[4][4])
}

func TestCountTreeSquaresInMap_NoSquares(t *testing.T) {
	treeMap := BuildTreeMap(simulateFileContent([]string{
		".....",
		".#...",
		"....#",
		".....",
		".#...",
	}))

	assert.Equal(t, 0, treeMap.TreeSquaresCount())
}

func TestCountTreeSquaresInMap_SingleSquare(t *testing.T) {
	treeMap := BuildTreeMap(simulateFileContent([]string{
		"#.###",
		".##.#",
		"##.##",
		".#.#.",
		".##.#",
	}))

	assert.Equal(t, 1, treeMap.TreeSquaresCount())
}

func TestCountTreeSquaresInMap_TwoSquares(t *testing.T) {
	treeMap := BuildTreeMap(simulateFileContent([]string{
		".##..",
		".##.#",
		".....",
		"#.##.",
		"..##.",
	}))
	assert.Equal(t, 2, treeMap.TreeSquaresCount())

	treeMap = BuildTreeMap(simulateFileContent([]string{
		"#...#",
		".....",
		"..#.#",
		".....",
		"#.#.#",
	}))
	assert.Equal(t, 2, treeMap.TreeSquaresCount())
}

func TestCountTreeSquaresInMap_FiveSquares(t *testing.T) {
	treeMap := BuildTreeMap(simulateFileContent([]string{
		"#.#.#",
		".....",
		"#.#.#",
		".....",
		"#.#.#",
	}))
	assert.Equal(t, 5, treeMap.TreeSquaresCount())
}

func TestCountTreeSquaresInMap_ThirtySquares(t *testing.T) {
	treeMap := BuildTreeMap(simulateFileContent([]string{
		"#####",
		"#####",
		"#####",
		"#####",
		"#####",
	}))
	assert.Equal(t, 30, treeMap.TreeSquaresCount())
}
