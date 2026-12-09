package day03

import (
	"github.com/stretchr/testify/assert"
	"strconv"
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

func TestCountTreeSquaresIncludingRotatedInMap_SingleSquare(t *testing.T) {
	testCases := [][]string{
		{
			"#...#",
			".....",
			".....",
			".....",
			"#...#",
		}, {
			"..#..",
			".....",
			"#...#",
			".....",
			"..#..",
		}, {
			".#...",
			"....#",
			".....",
			"#....",
			"...#.",
		}, {
			"....#..",
			".......",
			"#......",
			".......",
			"......#",
			".......",
			"..#....",
		},
	}

	for index, testCase := range testCases {
		t.Run("Test case #"+strconv.Itoa(index+1), func(t *testing.T) {
			treeMap := BuildTreeMap(simulateFileContent(testCase))
			assert.Equal(t, 1, treeMap.TreeSquaresCountIncludingRotated())
		})
	}
}

func TestCountTreeSquaresIncludingRotatedInMap_SixSquares(t *testing.T) {
	t.Skip("WIP")
	testCases := [][]string{
		{
			"#..#..#",
			".......",
			".......",
			"#..#..#",
			".......",
			".......",
			"#..#..#",
		}, {
			"..#....",
			"....#..",
			".#....#",
			"...#...",
			"#....#.",
			"..#....",
			"....#..",
		},
	}

	for index, testCase := range testCases {
		t.Run("Test case #"+strconv.Itoa(index+1), func(t *testing.T) {
			treeMap := BuildTreeMap(simulateFileContent(testCase))
			assert.Equal(t, 6, treeMap.TreeSquaresCountIncludingRotated())
		})
	}
}

func TestCountTreeSquaresIncludingRotatedInMap_FiveSquares(t *testing.T) {
	t.Skip("WIP")
	treeMap := BuildTreeMap(simulateFileContent([]string{
		"#.###",
		".##.#",
		"##.##",
		".#.#.",
		".##.#",
	}))
	assert.Equal(t, 5, treeMap.TreeSquaresCountIncludingRotated())
}

func TestCountTreeSquaresIncludingRotatedInMap_LotOfSquares(t *testing.T) {
	t.Skip("WIP")
	treeMap := BuildTreeMap(simulateFileContent([]string{
		"#######",
		"#######",
		"#######",
		"#######",
		"#######",
		"#######",
		"#######",
	}))
	assert.Equal(t, 196, treeMap.TreeSquaresCountIncludingRotated())
}
