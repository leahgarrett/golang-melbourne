package main

import "fmt"

func main() {
	s := []int{1, 2, 3}
	t := s
	t[0] = 99
	fmt.Print(s[0])
}
