package main

import (
	"testing"

	"github.com/alvin-rw/aoc/internal/file"
)

func Test(t *testing.T) {
	inputs := file.ReadFile("./test.txt")
	if sum := count(inputs); sum != 4 {
		t.Errorf("got %d, want %d\n", sum, 4)
	}

	if dupe := countUntilDuplicates(inputs); dupe != 10 {
		t.Errorf("got %d, want %d\n", dupe, 10)
	}
}
