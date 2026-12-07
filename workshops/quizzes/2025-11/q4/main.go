package main

import "fmt"

var x = 10

func main() {
	x := 5
	{
		x := x + 1
		fmt.Print(x)
	}
	fmt.Print(x)
}
