package main

import "testing"

func add(a, b int) int {
	return a + b
}

func TestQuestion3(t *testing.T) {
	tests := []struct {
		a, b, want int
	}{
		{2, 3, 5},
		{5, 5, 10},
		{10, 2, 20},
	}
	for _, tt := range tests {
		if add(tt.a, tt.b) != tt.want {
			t.Error("failed")
		}
	}
}
