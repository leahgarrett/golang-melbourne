package main

import "testing"

func multiply(a, b int) int {
	return a * b
}

// This is a benchmark example
// Run with: go test -bench .
func BenchmarkMultiply(b *testing.B) {
	for i := 0; i < b.N; i++ {
		multiply(5, 10)
	}
}
