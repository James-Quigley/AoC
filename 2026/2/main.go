package main

import (
	"log"
	"os"
	"slices"
	"sort"
	"strings"
)

func main() {
	testBytes, err := os.ReadFile("test.txt")
	if err != nil {
		panic(err)
	}
	testData := string(testBytes)

	inputBytes, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	inputData := string(inputBytes)

	log.Println("Part 1")
	part1(testData)
	part1(inputData)

	log.Println("Part 2")
	part2(testData)
	part2(inputData)

}

var colors = []string{"r", "o", "y", "g", "b", "v"}

func countStepsInProgram(waypoints []string) (steps int) {
	for _, waypoint := range waypoints {
		if waypoint == colors[steps%6] {
			steps += 6
		} else {
			steps += (slices.Index(colors, waypoint) - steps%6 + 6) % 6
		}
	}
	return steps
}

func part1(data string) {
	waypoints := strings.Split(data, "")
	steps := countStepsInProgram(waypoints)
	log.Println(steps)
}

func part2(data string) {
	waypoints := strings.Split(data, "")
	newColorSorting := append([]string{}, colors...)
	slices.Reverse(newColorSorting[1:])
	sort.Slice(waypoints, func(i, j int) bool {
		return slices.Index(newColorSorting, waypoints[i]) < slices.Index(newColorSorting, waypoints[j])
	})
	steps := countStepsInProgram(waypoints)
	log.Println(steps)
}
