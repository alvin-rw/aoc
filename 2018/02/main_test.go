package main

import (
	"testing"
)

func Test(t *testing.T) {
	boxes := getBoxList("test.txt")
	if checksum := calculateChecksum(boxes); checksum != 12 {
		t.Errorf("got %d, want %d\n", checksum, 12)
	}

	boxesPartTwo := getBoxList("test2.txt")
	if commonLetters := findCommonLettersBetweenCommonBoxes(boxesPartTwo); commonLetters != "fgij" {
		t.Errorf("got %s, want %s\n", commonLetters, "fgij")
	}
}
