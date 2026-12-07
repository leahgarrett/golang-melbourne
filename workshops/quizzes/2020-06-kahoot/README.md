# June 2020 online quiz (Kahoot)
Run during our June 2020 online catch-up, using Kahoot. Questions were inspired by [Dave Cheney's Go quizzes](https://twitter.com/search?q=quiz%20(from%3Adavecheney)).
Question 1 was a warm-up. Each question below is in its own folder: `go run ./workshops/quizzes/2020-06-kahoot/q3` (from the repo root, inside `workshops/quizzes`: `go run ./2020-06-kahoot/q3`).

## Question 2
```go
package main

func main() {
	for {
		defer func() {
			for {
			}
		}()
	}
}
```
<details><summary>Answer</summary>

It never finishes. The outer `for {}` loops forever, piling up deferred calls that never get to run. Stop it with Ctrl-C.

</details>

## Question 3
```go
package main

func main() {
	a := 2 ^ 15
	b := 4 ^ 15
	if a > b {
		println("a")
	} else {
		println("b")
	}
}
```
<details><summary>Answer</summary>

`a`. In Go `^` is bitwise XOR, not "to the power of": `2 ^ 15` is 13 and `4 ^ 15` is 11.

</details>

## Question 4
```go
package main

import (
	"fmt"
)

func main() {
	const (
		a = 0.1
		b = 0.2
		c = 0.3
	)
	fmt.Println(a+b == c)
}
```
<details><summary>Answer</summary>

`true`. `a`, `b` and `c` are untyped constants, which Go works out exactly, so 0.1 + 0.2 really is 0.3. With `float64` variables it would print `false`.

</details>

## Question 5
```go
package main

import (
	"fmt"
)

func main() {
	x := []int{1, 2, 3}
	for i := range x {
		x = append(x, i)
	}
	fmt.Println(x)
}
```
<details><summary>Answer</summary>

`[1 2 3 0 1 2]`. `range x` reads the slice once at the start, so the loop runs three times even though `x` keeps growing.

</details>

## What we learned running it
- Drop the timers: 20 seconds is not enough to read code.
- Start with a warm-up round so people can get used to the quiz tool.
- Make the code easy to see (bigger font, or show it in a separate window).
