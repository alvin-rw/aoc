package main

import (
	"fmt"
	"strconv"

	"github.com/alvin-rw/aoc/internal/file"
)

func main() {
	mostCommon := findThreeMostCommon("input.txt")

	fmt.Println(mostCommon[0] * mostCommon[1] * mostCommon[2])
}

func findThreeMostCommon(inputFilePath string) [3]int {
	fileContent := file.ReadFile(inputFilePath)

	frequencyMap := map[int]int{}
	ids := []int{}

	for _, line := range fileContent {
		id, _ := strconv.Atoi(line)
		ids = append(ids, id)
	}

	for _, id := range ids {
		frequencyMap[id]++
	}

	mostCommon := getThreeHighest(frequencyMap)

	return mostCommon
}

func getThreeHighest(frequencyMap map[int]int) [3]int {
	mostCommon := [3]int{}
	topCounts := [3]int{}

	for k, v := range frequencyMap {
		for i := range len(topCounts) {
			if topCounts[i] < v {
				if i == 0 {
					topCounts[i] = v
					mostCommon[i] = k
				} else {
					topCounts[i-1] = topCounts[i]
					mostCommon[i-1] = mostCommon[i]
					topCounts[i] = v
					mostCommon[i] = k
				}
			}
		}
	}

	return mostCommon
}
