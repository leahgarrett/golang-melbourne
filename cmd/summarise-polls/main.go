// Command summarise-polls turns survey exports into data/polls/<id>.json.
//
//	go run ./cmd/summarise-polls -csv ~/path/to/exports
//
// It runs on an organiser's machine. The CSV exports hold names and contact
// details, so they never go in this repo; only the summaries do. It writes
// nothing unless every survey summarises cleanly.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/leahgarrett/golang-melbourne/internal/polls"
)

func main() {
	config := flag.String("config", "data/polls/questions.yaml", "which questions to publish")
	csvDir := flag.String("csv", "", "folder holding the survey CSV exports (required)")
	out := flag.String("out", "data/polls", "folder to write <survey id>.json into")
	flag.Parse()

	if *csvDir == "" {
		fmt.Fprintln(os.Stderr, "summarise-polls: -csv is required")
		os.Exit(2)
	}
	if err := run(*config, *csvDir, *out); err != nil {
		fmt.Fprintln(os.Stderr, "summarise-polls:", err)
		os.Exit(1)
	}
}

func run(configPath, csvDir, outDir string) error {
	cfg, err := polls.Load(configPath)
	if err != nil {
		return err
	}

	rowsBySurvey := map[string][]map[string]string{}
	for _, s := range cfg.Surveys {
		rows, err := polls.ReadCSV(filepath.Join(csvDir, s.File), s.Headers())
		if err != nil {
			return err
		}
		rowsBySurvey[s.ID] = rows
	}
	// Companies count across all surveys, so read every survey first.
	qualifying, skipped := cfg.QualifyingCompanies(rowsBySurvey)
	for _, name := range skipped {
		// Printed only on this machine. Add the company to questions.yaml to publish it.
		fmt.Fprintf(os.Stderr, "not published (named twice or more, but not listed in questions.yaml): %s\n", name)
	}

	results := make([]polls.Result, 0, len(cfg.Surveys))
	for _, s := range cfg.Surveys {
		r, err := polls.Summarise(cfg, s, rowsBySurvey[s.ID], qualifying)
		if err != nil {
			return err
		}
		results = append(results, r)
	}

	// A fresh checkout or a custom -out folder may not exist yet.
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	for _, r := range results {
		if err := writeJSON(filepath.Join(outDir, r.ID+".json"), r); err != nil {
			return err
		}
		fmt.Printf("wrote %s.json\n", r.ID)
	}
	return nil
}

func writeJSON(path string, v any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}
