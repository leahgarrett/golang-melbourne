package main

import "testing"

func add(a, b int) int {
	return a + b
}

func TestQuestion1(t *testing.T) {
	got := add(2, 3)
	want := 6
	t.Errorf("got %d, want %d", got, want)
}
