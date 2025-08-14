package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/alvin-rw/aoc/internal/file"
)

func main() {
	inputs := file.ReadFile("./input.txt")
	sum := count(inputs)
	fmt.Printf("resulting frequency: %d\n", sum)

	duplicateFrequency := countUntilDuplicates(inputs)
	fmt.Printf("first duplicated frequency: %d\n", duplicateFrequency)
}

func countUntilDuplicates(inputs []string) int {
	reachedFrequency := make(map[int]struct{})

	sum := 0

	for {
		for _, s := range inputs {
			if pos, ok := strings.CutPrefix(s, "+"); ok {
				n, _ := strconv.Atoi(pos)
				sum += n
			} else if neg, ok := strings.CutPrefix(s, "-"); ok {
				n, _ := strconv.Atoi(neg)
				sum -= n
			}

			if _, ok := reachedFrequency[sum]; ok {
				return sum
			} else {
				reachedFrequency[sum] = struct{}{}
			}
		}
	}
}

func count(inputs []string) int {
	sum := 0

	for _, s := range inputs {
		if pos, ok := strings.CutPrefix(s, "+"); ok {
			n, _ := strconv.Atoi(pos)

			sum += n
		} else if neg, ok := strings.CutPrefix(s, "-"); ok {
			n, _ := strconv.Atoi(neg)

			sum -= n
		}
	}

	return sum
}
