package site

import (
	"strings"
	"testing"
)

func TestTalksLink(t *testing.T) {
	tests := map[string]string{
		"../CONTRIBUTING.md":         RepoURL + "/blob/main/CONTRIBUTING.md",
		"README.md#adding-a-talk":    RepoURL + "/blob/main/talks/README.md#adding-a-talk",
		"https://example.com/slides": "https://example.com/slides",
		"#12-february":               "#12-february",
	}
	for in, want := range tests {
		if got := talksLink(in); got != want {
			t.Errorf("talksLink(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRenderTalksDropsRawHTML(t *testing.T) {
	got, err := renderTalks([]byte("# 2026 talks\n\n<script>alert(1)</script>\n\n[guide](../CONTRIBUTING.md)\n"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(got)
	if strings.Contains(s, "<script>") {
		t.Errorf("raw HTML was kept: %s", s)
	}
	if !strings.Contains(s, `<h1>2026 talks</h1>`) || !strings.Contains(s, RepoURL+"/blob/main/CONTRIBUTING.md") {
		t.Errorf("unexpected HTML: %s", s)
	}
}

func TestRenderTalksLinksAndImages(t *testing.T) {
	got, err := renderTalks([]byte("[x](javascript:alert(1)) ![d](img/d.png)"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(got)
	if strings.Contains(strings.ToLower(s), "javascript:") {
		t.Errorf("script link survived: %s", s)
	}
	if !strings.Contains(s, `src="`+RepoURL+`/raw/main/talks/img/d.png"`) {
		t.Errorf("image not pointed at GitHub: %s", s)
	}
}
