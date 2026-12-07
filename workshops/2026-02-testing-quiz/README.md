# Golang Testing Quiz - Runnable Examples

Each question has a corresponding Go test file that can be run to demonstrate the concepts.

## Running the Tests

**Question 1** - What will t.Errorf print?
```bash
go test -v question1_test.go
```

**Question 2** - Command to run benchmarks
```bash
go test -bench . question2_test.go
```

**Question 3** - Which test case will fail?
```bash
go test -v question3_test.go
```

**Question 4** - When does t.Cleanup run?
```bash
go test -v question4_test.go
```

**Question 5** - Which makes the test stop immediately?
```bash
go test -v question5_test.go
```

Each file is a standalone answer, so run them one at a time as shown above (running `go test ./...` here fails because the files share helper names).
