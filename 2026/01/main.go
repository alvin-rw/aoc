package main

import (
	"fmt"
	"math"
	"strconv"

	"github.com/alvin-rw/aoc/internal/file"
)

func main() {
	mostCommon, leastCommon := findThreeMostAndLeastCommon("input.txt")

	fmt.Println(mostCommon[0] * mostCommon[1] * mostCommon[2])
	fmt.Println(leastCommon[0] * leastCommon[1] * leastCommon[2])
}

func findThreeMostAndLeastCommon(inputFilePath string) ([3]int, [3]int) {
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

	mostCommon := [3]int{}
	topCounts := [3]int{math.MinInt, math.MinInt, math.MinInt}

	leastCommon := [3]int{}
	bottomCounts := [3]int{math.MaxInt, math.MaxInt, math.MaxInt}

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

			if bottomCounts[i] > v {
				if i == 0 {
					bottomCounts[i] = v
					leastCommon[i] = k
				} else {
					bottomCounts[i-1] = bottomCounts[i]
					leastCommon[i-1] = leastCommon[i]
					bottomCounts[i] = v
					leastCommon[i] = k
				}
			}
		}
	}

	return mostCommon, leastCommon
}
