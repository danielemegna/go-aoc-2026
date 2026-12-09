package day03

func CountTreeSquares(fileContent string) int {
	treeMap := BuildTreeMap(fileContent)
	return treeMap.TreeSquaresCount()
}

func CountTreeSquaresIncludingRotated(fileContent string) int {
	treeMap := BuildTreeMap(fileContent)
	return treeMap.TreeSquaresCountIncludingRotated()
}
