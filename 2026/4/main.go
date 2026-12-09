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

func CanSubstrRepeatToMakeLine(line, substr string) bool {
	for len(line) >= len(substr) {
		if line[:len(substr)] != substr {
			return false
		}
		line = line[len(substr):]
	}
	if line == "" {
		return true
	}
	return substr[0:len(line)] == line
}

func GetShortestPrintLen(line string) int {
	for i := 1; i <= len(line); i++ {
		if CanSubstrRepeatToMakeLine(line, line[:i]) {
			return i
		}
	}
	return len(line)
}

var colors = []string{"r", "o", "y", "g", "b", "v"}

func GetAllPossibleCombos(line string) []string {
	if !strings.Contains(line, "?") {
		return []string{line}
	}
	results := make([]string, 0)
	for _, color := range colors {
		results = append(results, GetAllPossibleCombos(strings.Replace(line, "?", color, 1))...)
	}
	return results
}

func part1(data string) {
	sum := 0
	lines := strings.Split(strings.TrimSpace(data), "\n")
	for _, line := range lines {
		/**
		combos := GetAllPossibleCombos(line)
		shortest := 9999999
		for _, combo := range combos {
			length := GetShortestPrintLen(combo)
			if length < shortest {
				shortest = length
			}
		}
		sum += shortest
		**/

		sum += GetShortestPrintLenV2(line)
	}
	log.Println(sum)
}

func CanSubstrRepeatToMakeLineV2(line string, subStrLen int) bool {
	if subStrLen == len(line) {
		return true
	}
	for i := 0; i < subStrLen; i++ {
		isWildcard := line[i] == '?'
		c := line[i]
		for j := i; j < len(line); j += subStrLen {
			if line[j] == '?' {
				continue
			}
			if !isWildcard && line[j] != '?' && line[j] != line[i] {
				return false
			} else if !isWildcard {
				continue
			}
			if isWildcard && c == '?' {
				c = line[j]
				continue
			}
			if line[j] != c {
				return false
			}
		}
	}
	return true
}

func GetShortestPrintLenV2(line string) int {
	for i := 1; i <= len(line); i++ {
		if CanSubstrRepeatToMakeLineV2(line, i) {
			return i
		}
	}
	return -1
}

func part2(data string) {
	barcode := strings.ReplaceAll(data, "\n", "")
	log.Println(GetShortestPrintLenV2(barcode))
}
