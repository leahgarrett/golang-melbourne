package main

import "fmt"

func test() (x int) {
	defer func() {
		x++
	}()
	x = 5
	return x
}

func main() {
	fmt.Print(test())
}
