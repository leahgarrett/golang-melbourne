package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/leahgarrett/golang-melbourne/internal/site"
)

// TestBuildRealSite builds the site from the repo's real data and checks that
// every page has a title and every link to another page or file in the site
// leads somewhere.
func TestBuildRealSite(t *testing.T) {
	d, err := site.Load(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if err := site.Build(d, out, time.Now()); err != nil {
		t.Fatal(err)
	}

	pages, _ := filepath.Glob(filepath.Join(out, "*.html"))
	for _, want := range []string{"index.html", "meetups.html", "polls.html"} {
		if _, err := os.Stat(filepath.Join(out, want)); err != nil {
			t.Errorf("missing %s", want)
		}
	}

	link := regexp.MustCompile(`(?:href|src)="([^"]*)"`)
	css, _ := os.ReadFile(filepath.Join(out, "site.css"))
	cssURL := regexp.MustCompile(`url\("([^"]*)"\)`)
	check := func(from, target string) {
		if target == "" || strings.HasPrefix(target, "#") || strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") {
			return
		}
		target, _, _ = strings.Cut(target, "#")
		if _, err := os.Stat(filepath.Join(out, target)); err != nil {
			t.Errorf("%s links to %s, which wasn't built", from, target)
		}
	}
	for _, p := range pages {
		html, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(html), "<title>") {
			t.Errorf("%s has no <title>", filepath.Base(p))
		}
		for _, m := range link.FindAllStringSubmatch(string(html), -1) {
			check(filepath.Base(p), m[1])
		}
	}
	for _, m := range cssURL.FindAllStringSubmatch(string(css), -1) {
		check("site.css", m[1])
	}
}

// TestPollsPageSteppers checks the polls page's year-by-year charts as the
// real data builds them: three of them, the latest year drawn without
// JavaScript, the year buttons hidden until the script shows them, and every
// year's numbers on its button and in the table for screen readers.
func TestPollsPageSteppers(t *testing.T) {
	d, err := site.Load(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if err := site.Build(d, out, time.Now()); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(out, "polls.html"))
	if err != nil {
		t.Fatal(err)
	}
	html := string(b)
	for _, want := range []string{
		`aria-labelledby="go-at-work"`, `aria-labelledby="content-level"`, `aria-labelledby="experience"`,
		`data-p="22,17,22,39"`, // 2016, Go at work
		`aria-pressed="true">2025</button>`,
		`<span class="stepper-year">2025</span>`,
		`class="visually-hidden stepper-live" aria-live="polite"`,
		`<th>2016</th><td>22%</td>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("polls.html is missing %s", want)
		}
	}
	if got := strings.Count(html, `class="stepper measure"`); got != 3 {
		t.Errorf("%d steppers, want 3", got)
	}
	if got := strings.Count(html, `role="group" aria-label="Show the poll from" hidden`); got != 3 {
		t.Errorf("%d year button groups hidden until the script runs, want 3", got)
	}
	// The groups set display: flex, which beats the browser's own [hidden] rule.
	css, _ := os.ReadFile(filepath.Join(out, "site.css"))
	if !strings.Contains(string(css), ".stepper-controls[hidden] { display: none; }") {
		t.Error("site.css doesn't keep the hidden year buttons hidden")
	}
}
