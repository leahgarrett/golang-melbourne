package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// write creates a test file, failing the test if it can't.
func write(t *testing.T, path string, content []byte) {
	t.Helper()
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRunWritesSummariesWithoutPrivateData(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, "questions.yaml")
	write(t, config, []byte(`
questions:
  - id: go-at-work
    text: Are you using Go at work?
    options: ["Yes", "No"]
surveys:
  - id: 2016-02
    title: February 2016 poll
    file: export.csv
    columns:
      - { question: go-at-work, header: "Are you using Go at work?" }
`))
	write(t, filepath.Join(dir, "export.csv"), []byte(
		"Name,Email,Are you using Go at work?\n"+
			"SECRET-NAME,secret@example.com,Yes\n"+
			"SECRET-NAME-2,secret2@example.com,No\n"))
	out := t.TempDir()

	if err := run(config, dir, out); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(filepath.Join(out, "2016-02.json"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, bad := range []string{"SECRET", "@", "count"} {
		if strings.Contains(s, bad) {
			t.Errorf("output contains %q:\n%s", bad, s)
		}
	}
	if !strings.Contains(s, `"percent": 50`) {
		t.Errorf("want 50%% each:\n%s", s)
	}
}

func TestRunWritesNothingIfAnySurveyFails(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, "questions.yaml")
	write(t, config, []byte(`
questions:
  - id: go-at-work
    text: Are you using Go at work?
    options: ["Yes", "No"]
surveys:
  - id: good
    title: Good
    file: good.csv
    columns:
      - { question: go-at-work, header: "Are you using Go at work?" }
  - id: bad
    title: Bad
    file: bad.csv
    columns:
      - { question: go-at-work, header: "Are you using Go at work?" }
`))
	write(t, filepath.Join(dir, "good.csv"), []byte("Are you using Go at work?\nYes\n"))
	write(t, filepath.Join(dir, "bad.csv"), []byte("Are you using Go at work?\nMaybe\n"))
	out := t.TempDir()

	if err := run(config, dir, out); err == nil {
		t.Fatal("want an error for the unknown answer")
	}
	if files, _ := os.ReadDir(out); len(files) != 0 {
		t.Errorf("wrote %d files, want none", len(files))
	}
}
