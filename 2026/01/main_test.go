package main

import "testing"

func TestFindThreeMostCommon(t *testing.T) {
	mostCommon := findThreeMostCommon("test.txt")

	want := 186276
	got := mostCommon[0] * mostCommon[1] * mostCommon[2]

	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}
