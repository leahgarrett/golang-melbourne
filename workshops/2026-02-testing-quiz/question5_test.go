package main

import (
	"errors"
	"testing"
)

func calculate(input string) (int, error) {
	if input == "bad input" {
		return 0, errors.New("invalid input")
	}
	return 42, nil
}

func TestQuestion5_Error(t *testing.T) {
	result, err := calculate("bad input")
	if err != nil {
		t.Error("calculation failed:", err)
		// Test continues after t.Error()
	}
	t.Logf("Result after error: %d", result)
}

func TestQuestion5_Fatal(t *testing.T) {
	result, err := calculate("bad input")
	if err != nil {
		t.Fatal("calculation failed:", err)
		// Test STOPS here with t.Fatal()
	}
	t.Logf("This will never print: %d", result)
}
