package polls

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// testConfig is a small questions file covering every feature.
const testConfig = `
questions:
  - id: go-at-work
    text: Are you using Go at work?
    options: ["Yes, currently", "No"]
    rules:
      - { match: '^no :\($', answer: "No" }
  - id: activities
    text: What would you like to see?
    multi: true
    options:
      - Technical talks
      - Lightning talks (short, 5-minute presentations)
    other: Something else
companies:
  - { name: ANZ, match: ['^anzx?$'] }
surveys:
  - id: 2018-07
    title: July 2018 poll
    file: poll.csv
    columns:
      - { question: go-at-work, header: "Are you using Go at work?" }
      - { question: activities, header: "Activities" }
      - { question: companies, header: "Company" }
`

// testCSV includes a name and a free-text column, which must never be read.
const testCSV = "Timestamp,Name,Are you using Go at work?,Activities,Company,Any comments?\n" +
	"1/1/2018,SECRET-NAME-1,\"Yes, currently\",\"Technical talks, Lightning talks (short, 5-minute presentations)\",ANZ,SECRET-COMMENT\n" +
	"1/1/2018,SECRET-NAME-2,No :(,\"Technical talks, Pizza\",anzx,\n" +
	"1/1/2018,SECRET-NAME-3,\"Yes, currently\",,Tiny Startup,\n"

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func loadTest(t *testing.T, config string) *Config {
	t.Helper()
	cfg, err := Load(writeFile(t, t.TempDir(), "questions.yaml", config))
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestLoadRejectsMistakes(t *testing.T) {
	cases := map[string]string{
		"rule to a missing option": strings.Replace(testConfig, `answer: "No" }`, `answer: "Nope" }`, 1),
		"unknown question":         strings.Replace(testConfig, "question: activities", "question: hobbies", 1),
		"bad style":                strings.Replace(testConfig, "file: poll.csv", "file: poll.csv\n    style: counts", 1),
		"misspelt key":             strings.Replace(testConfig, "file: poll.csv", "file: poll.csv\n    stlye: words", 1),
		"rule with no answer":      strings.Replace(testConfig, `answer: "No" }`, `answer: "" }`, 1),
		"bad survey id":            strings.Replace(testConfig, "id: 2018-07", "id: ../x", 1),
		"empty header":             strings.Replace(testConfig, `header: "Activities"`, `header: ""`, 1),
		"empty survey file":        strings.Replace(testConfig, "file: poll.csv", `file: ""`, 1),
		"question with no options": strings.Replace(testConfig, "options:\n      - Technical talks\n      - Lightning talks (short, 5-minute presentations)", "options: []", 1),
		"other is an option":       strings.Replace(testConfig, "other: Something else", "other: Technical talks", 1),
	}
	for name, config := range cases {
		path := writeFile(t, t.TempDir(), "questions.yaml", config)
		if _, err := Load(path); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestReadCSVReadsOnlyPublishedColumns(t *testing.T) {
	cfg := loadTest(t, testConfig)
	rows, err := ReadCSV(writeFile(t, t.TempDir(), "poll.csv", testCSV), cfg.Surveys[0].Headers())
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		for h, v := range row {
			if h == "Name" || h == "Any comments?" || strings.Contains(v, "SECRET") {
				t.Fatalf("read a private column: %q = %q", h, v)
			}
		}
	}
}

func TestReadCSVReportsMissingColumn(t *testing.T) {
	_, err := ReadCSV(writeFile(t, t.TempDir(), "poll.csv", testCSV), []string{"Are you using Rust at work?"})
	if err == nil || !strings.Contains(err.Error(), "no column") {
		t.Fatalf("err = %v, want a missing column error", err)
	}
}

func TestReadCSVRefusesDuplicateRequestedHeader(t *testing.T) {
	_, err := ReadCSV(writeFile(t, t.TempDir(), "poll.csv", "Q,Q\na,b\n"), []string{"Q"})
	if err == nil || !strings.Contains(err.Error(), `column "Q" appears more than once`) {
		t.Fatalf("err = %v, want a duplicate column error", err)
	}
}

func TestReadCSVIgnoresDuplicateUnrequestedHeader(t *testing.T) {
	rows, err := ReadCSV(writeFile(t, t.TempDir(), "poll.csv", "Q,X,X\na,b,c\n"), []string{"Q"})
	if err != nil || rows[0]["Q"] != "a" {
		t.Fatalf("rows = %v, err = %v", rows, err)
	}
}

func TestReadCSVMatchesHeaderAfterByteOrderMark(t *testing.T) {
	path := writeFile(t, t.TempDir(), "poll.csv", "\xef\xbb\xbfQ,R\na,b\n")
	rows, err := ReadCSV(path, []string{"Q"})
	if err != nil || rows[0]["Q"] != "a" {
		t.Fatalf("rows = %v, err = %v", rows, err)
	}
}
