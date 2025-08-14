package main

import (
	"testing"

	"github.com/alvin-rw/aoc/internal/file"
)

func Test(t *testing.T) {
	inputs := file.ReadFile("./test.txt")
	if sum := count(inputs); sum != 2 {
		t.Errorf("got %d, want %d", sum, 2)
	}
}
