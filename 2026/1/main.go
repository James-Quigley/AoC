package main

import (
	"log"
	"os"
	"sort"
	"strconv"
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

func countByIds(data string) []int {
	lines := strings.Split(data, "\n")
	m := make(map[string]int)
	for _, line := range lines {
		m[line]++
	}
	type kv struct {
		Key   string
		Value int
	}
	var ss []kv
	for k, v := range m {
		ss = append(ss, kv{k, v})
	}
	sort.Slice(ss, func(i, j int) bool {
		return ss[i].Value > ss[j].Value
	})

	var idsInFreqOrder []int
	for _, kv := range ss {
		k, _ := strconv.Atoi(kv.Key)
		idsInFreqOrder = append(idsInFreqOrder, k)
	}
	return idsInFreqOrder
}

func part1(data string) {
	product := 1
	ids := countByIds(data)
	for i := 0; i < 3; i++ {
		product *= ids[i]
	}
	log.Println(product)
}

func part2(data string) {
	product := 1
	ids := countByIds(data)
	for i := len(ids) - 3; i < len(ids); i++ {
		product *= ids[i]
	}
	log.Println(product)
}
