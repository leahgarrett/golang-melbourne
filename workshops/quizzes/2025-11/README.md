# November 2025 quiz
Five questions. Question 1 was about the Gophers Slack; the rest ask **what does this code print?**
Run one with `go run ./2025-11/q2` from `workshops/quizzes`.

## Question 2
```go
package main

import "fmt"

func main() {
	for i := range 3 {
		defer fmt.Print(i)
	}
}
```
<details><summary>Answer</summary>

`210`. Deferred calls run last-in, first-out, and `fmt.Print(i)` captures the value of `i` at the moment `defer` runs.

</details>

## Question 3
```go
package main

func main() {
	x := 10
	y := &x
	*y = *y + 20
	println(y)
}
```
<details><summary>Answer</summary>

A memory address such as `0xc000012345`. `println(y)` prints the pointer itself; `println(*y)` would print `30`.

</details>

## Question 4
```go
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
```
<details><summary>Answer</summary>

`65`. Each `:=` declares a new `x` that shadows the outer one: the inner block prints 6, then `main`'s `x` is still 5.

</details>

## Question 5
```go
package main

import (
	"fmt"
	"time"
)

func main() {
	for i := 0; i < 3; i++ {
		go fmt.Print(i)
	}
	time.Sleep(time.Second)
}
```
<details><summary>Answer</summary>

`0`, `1` and `2` in an unpredictable order, e.g. `210`. The arguments to `go fmt.Print(i)` are evaluated straight away, but the goroutines run in any order. `time.Sleep` is a crude way to wait; use `sync.WaitGroup` in real code.

</details>
