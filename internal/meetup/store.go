package meetup

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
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

	// Write to a temporary file in the same directory, then rename it over
	// the real one. Rename is atomic, so readers see the old file or the new
	// one, never half of one. (The temp file must be in the same directory so
	// the rename stays on one filesystem.)
	tmp, err := os.CreateTemp(filepath.Dir(path), ".events-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // harmless after a successful rename; cleans up on failure
	if _, err := tmp.Write(buf.Bytes()); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	// CreateTemp makes the file private (0600); match what WriteFile gave us.
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
