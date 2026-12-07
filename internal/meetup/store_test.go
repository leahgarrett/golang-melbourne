package meetup

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadMissingFileReturnsEmpty(t *testing.T) {
	f, err := Load(filepath.Join(t.TempDir(), "nope.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Past) != 0 || len(f.Upcoming) != 0 {
		t.Fatalf("want empty file, got %+v", f)
	}
}

func TestSaveSortsWithoutTouchingInputAndRoundTrips(t *testing.T) {
	path := filepath.Join(t.TempDir(), "events.json")
	mel := time.FixedZone("AEST", 10*60*60)
	in := File{Group: "golang-mel", Past: []Event{
		{ID: "1", Title: "Old", Start: time.Date(2013, 4, 2, 18, 30, 0, 0, mel)},
		{ID: "2", Title: "New & <shiny>", Start: time.Date(2026, 4, 9, 18, 0, 0, 0, mel)},
	}}

	if err := Save(path, in); err != nil {
		t.Fatal(err)
	}
	if in.Past[0].ID != "1" {
		t.Error("Save reordered the caller's slice")
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(raw, []byte(`"New & <shiny>"`)) {
		t.Errorf("HTML characters were escaped:\n%s", raw)
	}
	if !bytes.Contains(raw, []byte(`"upcoming": []`)) {
		t.Errorf("empty upcoming should be [] not null:\n%s", raw)
	}
	if !bytes.HasSuffix(raw, []byte("}\n")) {
		t.Error("file should end with a newline")
	}

	out, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if out.Past[0].ID != "2" || out.Past[1].ID != "1" {
		t.Errorf("want newest first, got %s, %s", out.Past[0].ID, out.Past[1].ID)
	}
	if !out.Past[1].Start.Equal(in.Past[0].Start) {
		t.Errorf("start time changed: %v", out.Past[1].Start)
	}
}
