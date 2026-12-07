package meetup

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
)

// Load reads an events file. A missing file is not an error: it returns an
// empty File so the first sync can start from nothing.
func Load(path string) (File, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return File{}, nil
	}
	if err != nil {
		return File{}, err
	}
	var f File
	if err := json.Unmarshal(raw, &f); err != nil {
		return File{}, fmt.Errorf("%s: %w", path, err)
	}
	return f, nil
}

// Save writes f to path: past events newest first, upcoming soonest first,
// two-space indent, HTML characters unescaped, so diffs stay small and readable.
// It does not modify f's slices.
func Save(path string, f File) error {
	f.Past = slices.Clone(f.Past)
	f.Upcoming = slices.Clone(f.Upcoming)
	if f.Past == nil {
		f.Past = []Event{}
	}
	if f.Upcoming == nil {
		f.Upcoming = []Event{}
	}
	slices.SortFunc(f.Past, func(a, b Event) int { return b.Start.Compare(a.Start) })
	slices.SortFunc(f.Upcoming, func(a, b Event) int { return a.Start.Compare(b.Start) })

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(f); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}
