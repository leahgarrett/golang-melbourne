# Golang Testing Quiz - Kahoot Format

---

## Question 1
**What will t.Errorf print?**
```go
got := add(2, 3)
want := 6
t.Errorf("got %d, want %d", got, want)
```

A) got 5, want 6  
B) got 6, want 6  
C) got 2, want 3  
D) Error: test failed  

**Answer: A**


---

## Question 2
**Command to run benchmarks?**

A) go test -bench  
B) go test -bench .  
C) go benchmark  
D) go test --bench  

**Answer: B**

---

## Question 3
**Which test case will fail?**
```go
tests := []struct {
    a, b, want int
}{
    {2, 3, 5},
    {5, 5, 10},
    {10, 2, 20},
}
for _, tt := range tests {
    if add(tt.a, tt.b) != tt.want {
        t.Error("failed")
    }
}
```

A) First  
B) Second  
C) Third  
D) None  

**Answer: C**

---

## Question 4
**When does t.Cleanup run?**
```go
func TestDB(t *testing.T) {
    db := setupDB()
    t.Cleanup(func() { db.Close() })
    // run tests
}
```

A) Before test  
B) After test  
C) On failure only  
D) Manually called  

**Answer: B**

---

## Question 5
**Which makes the test stop immediately?**
```go
func TestCalc(t *testing.T) {
    result := calculate("bad input")
    // Which method here stops the test?
}
```

A) t.Error()  
B) t.Fatal()  
C) t.Skip()  
D) t.Log()  

**Answer: B**

---

## Speaker Notes

**Q1:** add(2, 3) returns 5, so it prints "got 5, want 6". Understanding formatting is key for debugging.

**Q2:** `go test -bench .` runs all benchmarks (the dot matches all)

**Q3:** Check each: 2+3=5 ✓, 5+5=10 ✓, 10+2=12 but expects 20 ✗. Third case fails!

**Q4:** t.Cleanup() registers functions to run after the test completes. Like defer, but works across helper functions too.

**Q5:** t.Fatal() stops test execution immediately, while t.Error() logs and continues. Use Fatal when continuing would be meaningless.

---
