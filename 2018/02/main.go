package main

import (
	"fmt"
	"strings"

	"github.com/alvin-rw/aoc/internal/file"
)

func main() {
	boxes := getBoxList("./input.txt")
	checksum := calculateChecksum(boxes)

	fmt.Printf("checksum: %d\n", checksum)
}

func calculateChecksum(boxes [][]string) int {
	twos := 0
	threes := 0

	for _, box := range boxes {
		letters := make(map[string]int)
		for _, l := range box {
			letters[l]++
		}

		foundTwo := false
		foundThree := false
		for _, count := range letters {
			if count == 2 {
				foundTwo = true
			}

			if count == 3 {
				foundThree = true
			}
		}

		if foundTwo {
			twos++
		}
		if foundThree {
			threes++
		}
	}

	return twos * threes
}

func getBoxList(inputFilePath string) [][]string {
	lines := file.ReadFile(inputFilePath)

	boxes := [][]string{}

	for _, box := range lines {
		boxes = append(boxes, strings.Split(box, ""))
	}

	return boxes
}
