package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/alvin-rw/aoc/internal/file"
)

func main() {
	boxes := getBoxList("./input.txt")
	checksum := calculateChecksum(boxes)

	fmt.Printf("checksum: %d\n", checksum)

	commonLetters := findCommonLettersBetweenCommonBoxes(boxes)
	fmt.Printf("common letters between two common boxes: %s\n", commonLetters)
}

func findCommonLettersBetweenCommonBoxes(boxes [][]string) string {
	for i, firstBox := range boxes {
	secondBoxLoop:
		for j := i + 1; j < len(boxes); j++ {
			secondBox := boxes[j]

			differentCharFound := false
			differentCharLocation := 0
			for k, firstLetter := range firstBox {
				if firstLetter != secondBox[k] {
					if !differentCharFound {
						differentCharFound = true
						differentCharLocation = k
					} else {
						continue secondBoxLoop
					}
				}
			}

			if differentCharFound {
				commonLettersSlice := slices.Delete(firstBox, differentCharLocation, differentCharLocation+1)
				return strings.Join(commonLettersSlice, "")
			}
		}
	}

	return ""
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
