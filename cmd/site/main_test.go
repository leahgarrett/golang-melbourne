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
