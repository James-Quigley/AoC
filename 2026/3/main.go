package main

import (
	"log"
	"os"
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

func part1(data string) {
	cleanData := strings.TrimSpace(data)
	lines := strings.Split(cleanData, "\n")
	grid := make([][]string, len(lines))
	for i, line := range lines {
		grid[i] = strings.Split(line, "")
	}
	count := 0
	for i := 0; i < len(grid)-1; i++ {
		for j := 0; j < len(grid)-1; j++ {
			maxSquareOffset := min(len(grid)-i-1, len(grid)-j-1)
			for offset := 1; offset <= maxSquareOffset; offset++ {
				if grid[i][j] == "#" && grid[i][j+offset] == "#" && grid[i+offset][j] == "#" && grid[i+offset][j+offset] == "#" {
					count++
				}
			}
		}
	}
	log.Println(count)
}

func part2(data string) {
	// TODO
}
