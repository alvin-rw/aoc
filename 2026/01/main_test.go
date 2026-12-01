package main

import "testing"

func TestFindThreeMostCommon(t *testing.T) {
	mostCommon, _ := findThreeMostAndLeastCommon("test.txt")

	want := 186276
	got := mostCommon[0] * mostCommon[1] * mostCommon[2]

	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestFindThreeLeastCommon(t *testing.T) {
	_, leastCommon := findThreeMostAndLeastCommon("test.txt")

	want := 193050
	got := leastCommon[0] * leastCommon[1] * leastCommon[2]

	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}
