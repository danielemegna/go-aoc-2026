package day02

import (
	"strings"
)

func RobotTravelDistanceWith(fileContent string) int {
	robotProgram := cleanFileContent(fileContent)
	robot := BuildRobotWithProgram(robotProgram)
	return robot.TotalDistance()
}

func RobotTravelDistanceUsingTheBestRearrangedProgram(fileContent string) int {
	robotProgram := cleanFileContent(fileContent)
	robot := BuildRobotWithProgram(robotProgram)
	bestRearrangedProgram := robot.BestRearrangedProgram()
	robotWithBestRearrangedProgram := BuildRobotWithProgram(bestRearrangedProgram)
	return robotWithBestRearrangedProgram.TotalDistance()
}

func cleanFileContent(fileContent string) string {
	return strings.TrimSpace(fileContent)
}
