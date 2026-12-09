package day03

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestBuildTreeMapReturnsATwoDimensionalSliceOfBooleans(t *testing.T) {
	fileContent := simulateFileContent(TWO_SQUARES_EXAMPLE_INPUT_LINES)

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
