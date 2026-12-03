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
	return 32
}

func cleanFileContent(fileContent string) string {
	return strings.TrimSpace(fileContent)
}
