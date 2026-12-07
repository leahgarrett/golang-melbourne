package main

func main() {
	x := 10
	y := &x
	*y = *y + 20
	println(y)
}
