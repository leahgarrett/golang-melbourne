package main

import "fmt"

func main() {
	type T struct {
		x []int
	}
	a := T{}
	b := T{}
	fmt.Print(a == b)
}
