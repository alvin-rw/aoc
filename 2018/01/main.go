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
