# December 2025 quiz

Six "what does this print?" questions, with explanations.

**Thanks to Max**, who suggested the map ordering, non-comparable struct and defer-with-named-return questions, **and to Omri**, who reviewed the questions and suggested a timer question (below).

Each question's code is in its own folder: `go run ./2025-12/q2` from `workshops/quizzes`. Question 4 deliberately does not compile.


## Question 1: Warm-up

```go
package main
import "fmt"

func main() {
    x := 10
    y := 20
    fmt.Print(x + y)
}
// Answer: 30
```

**Explanation:**  
This is a straightforward warm-up question to get everyone comfortable with the format. The code declares two integer variables, `x` and `y`, using Go's short variable declaration operator (`:=`). The `fmt.Print` function then outputs the sum of these two values. Since 10 + 20 equals 30, that's what gets printed to the console. This question tests basic understanding of variable declaration and arithmetic operations in Go, serving as a warm-up before tackling more complex questions.

---

## Question 2: Map Ordering

```go
package main
import "fmt"

func main() {
    m := map[int]int{1: 1, 2: 2, 3: 3}
    for k := range m {
        fmt.Print(k)
    }
}
// Answer: Random order (not guaranteed to be 123)
```

**Explanation:**  
This question highlights an important characteristic of Go maps: they do not maintain insertion order, and iteration order is intentionally randomized. While you might expect to see `123` printed, the actual output could be any permutation like `321`, `213`, or `132`. Go deliberately randomizes map iteration order to prevent developers from relying on any particular ordering, as maps are implemented as hash tables where key ordering is not guaranteed. This was introduced in Go 1.0 to catch bugs early where code incorrectly assumes map iteration order. If you need predictable ordering, you should use a slice of keys that you sort explicitly, or use a different data structure altogether.

---

## Question 3: Slice Behavior

```go
package main
import "fmt"

func main() {
    s := []int{1, 2, 3}
    t := s
    t[0] = 99
    fmt.Print(s[0])
}
// Answer: 99 (slices share backing array)
```

**Explanation:**  
This question demonstrates that slices in Go are reference types that point to an underlying array. When you assign slice `s` to slice `t` using `t := s`, you're not creating a copy of the data. Both `s` and `t` are now slice headers pointing to the same underlying array. Therefore, when you modify `t[0] = 99`, you're actually modifying the first element of the shared backing array, which means `s[0]` also becomes 99. This is a common source of bugs in Go programs. If you want an independent copy of a slice, you must use the `copy` function to explicitly duplicate the data into a new backing array.

---

## Question 4: Non-Compiling Struct

```go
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
// Answer: Won't compile (slices aren't comparable)
```

**Explanation:**  
This is a trick question that tests understanding of Go's comparability rules. The code won't compile because struct `T` contains a slice field (`x []int`), and slices are not comparable in Go using the `==` operator. The Go compiler will produce an error like "invalid operation: a == b (struct containing []int cannot be compared)". In Go, you can only compare structs with `==` if all their fields are comparable types. Comparable types include basic types (int, string, bool), pointers, arrays (if their elements are comparable), and other structs meeting the same criteria. Slices, maps, and functions are not comparable. If you need to compare slices for equality, you must write custom comparison logic or use the `slices.Equal` or `reflect.DeepEqual` functions from the standard library.

---

## Question 5: Defer with Named Return

```go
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
// Answer: 6
```

**Explanation:**  
This question reveals the subtle interaction between `defer` statements and named return values in Go. The function `test()` declares a named return value `x`. When you use a named return, the return value is initialized at the start of the function and can be modified throughout its execution. The key insight is that deferred functions execute *after* the return statement assigns the value but *before* the function actually returns to the caller. 

So the sequence is:  
  (1) `x = 5` is executed,   
  (2) `return x` assigns 5 to the return value,   
  (3) the deferred function runs and increments `x` to 6,   
  (4) the function returns 6 to the caller.  

This behavior is particularly useful for cleanup operations that need to modify return values, such as capturing panic information or updating error return values.

---

## Question 6: Goroutine Closure

```go
package main
import (
    "fmt"
    "time"
)

func main() {
    for i := 0; i < 3; i++ {
        go func() {
            fmt.Print(i)
        }()
    }
    time.Sleep(time.Second)
}
// Answer: 333 (or similar - all goroutines see final value of i)
```

> **Note for Go 1.22 and later (including this repo):** each loop iteration now gets its own `i`, so this prints `0`, `1` and `2` in some order (we got `201`), not `333`. `333` is what Go 1.21 and earlier printed.

**Explanation:**  
This is a classic goroutine closure bug that catches many Go developers. The anonymous function passed to each goroutine closes over the loop variable `i`, meaning it captures a reference to `i` rather than its value at each iteration. By the time the goroutines actually execute (which happens concurrently), the loop has typically already completed and `i` has reached its final value of 3. Therefore, all three goroutines print 3, resulting in output like `333`. The output might vary slightly (`33`, `333`, or even `3333` if goroutines run multiple times) due to the concurrent nature of execution, but you'll never see `012` as you might expect. 

To fix this, you need to capture the loop variable's value explicitly, either by passing it as an argument to the goroutine (`go func(val int) { fmt.Print(val) }(i)`) or by creating a new variable inside the loop (`j := i; go func() { fmt.Print(j) }()`). This is such a common mistake that Go 1.22 changed the semantics of loop variables to create a new variable for each iteration, but understanding the original behavior is still important for working with older code.

Output is racey; you might occasionally see other numbers if goroutines schedule before i increments. `time.Sleep` is a crude sync; use other techniques such as `sync.WaitGroup` in real code.

---

## Bonus: Omri's timer question

Is there a problem with this loop body, run many times?

```go
select {
case <-time.After(s.Duration):
case <-s.Signals:
}
```

<details><summary>Answer</summary>

Before Go 1.23, yes: each `time.After` timer stayed in memory until it fired, even if `s.Signals` won, so a busy loop leaked memory. The fix was `timer := time.NewTimer(d)` and `timer.Stop()` when the other case wins. Since Go 1.23, unreferenced timers are garbage collected, so this is no longer a leak. Background: [A randomly-timed memory leak](https://applegamer22.github.io/posts/go/a_randomly-timed_memory_leak/).

</details>
