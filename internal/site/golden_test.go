package site

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/leahgarrett/golang-melbourne/internal/meetup"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata")

// golden compares got with testdata/name. Run `go test ./internal/site -update`
// after a deliberate change to a chart, then check the new file by eye.
func golden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("%s changed; if that's intended, run go test ./internal/site -update and check the file.\ngot:\n%s", name, got)
	}
}

var mel = time.FixedZone("AEST", 10*60*60)

func testEvents() (past []meetup.Event, next *meetup.Event) {
	past = []meetup.Event{
		{ID: "3", Title: "Online & on time", Start: time.Date(2021, 6, 10, 18, 0, 0, 0, mel), Online: true, URL: "https://example.com/3", RSVPs: 20},
		{ID: "1", Title: "First <meetup>", Start: time.Date(2020, 1, 15, 18, 0, 0, 0, mel), URL: "https://example.com/1", RSVPs: 40},
		{ID: "2", Title: "Second", Start: time.Date(2020, 7, 1, 18, 0, 0, 0, mel), URL: "https://example.com/2", RSVPs: 0},
	}
	next = &meetup.Event{ID: "4", Title: "Next", Start: time.Date(2021, 12, 9, 18, 0, 0, 0, mel), URL: "https://example.com/4", RSVPs: 10}
	return past, next
}

func TestRibbon(t *testing.T) {
	past, next := testEvents()
	golden(t, "ribbon.svg", string(Ribbon(past, next)))
}

func TestRibbonWithoutNext(t *testing.T) {
	past, _ := testEvents()
	golden(t, "ribbon-no-next.svg", string(Ribbon(past, nil)))
	if Ribbon(nil, nil) != "" {
		t.Error("Ribbon(nil, nil) should be empty")
	}
}

func TestRibbonOnlyNext(t *testing.T) {
	_, next := testEvents()
	if got := string(Ribbon(nil, next)); !strings.Contains(got, "The next meetup, December 2021.") {
		t.Errorf("Ribbon(nil, next) = %s", got)
	}
}

func TestRibbonLinksOnlyHTTPS(t *testing.T) {
	past := []meetup.Event{{ID: "1", Title: "x", Start: time.Date(2020, 1, 15, 18, 0, 0, 0, mel), URL: "javascript:alert(1)", RSVPs: 1}}
	if got := string(Ribbon(past, nil)); strings.Contains(got, "href") {
		t.Errorf("non-https URL was linked: %s", got)
	}
}
