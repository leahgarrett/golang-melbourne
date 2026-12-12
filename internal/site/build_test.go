package site

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/leahgarrett/golang-melbourne/internal/meetup"
)

func TestSettleMovesStartedMeetupsToPast(t *testing.T) {
	past, next := testEvents() // next starts 2021-12-09 18:00
	d := &Data{Events: meetup.File{Past: past, Upcoming: []meetup.Event{*next}}}

	d.settle(next.Start.Add(2 * time.Hour)) // still on
	if len(d.Events.Upcoming) != 1 {
		t.Fatalf("a meetup 2 hours in should still be next")
	}
	d.settle(next.Start.Add(startedGrace))
	if len(d.Events.Upcoming) != 0 || len(d.Events.Past) != 4 || d.Events.Past[0].ID != next.ID {
		t.Fatalf("after it ends it should be the newest past meetup: %+v", d.Events)
	}
	if h := homePage(d); h.Next != nil || h.Count != 4 {
		t.Errorf("home page still shows a next meetup: %+v", h)
	}
}

func TestMeetupsPageGroupsByYear(t *testing.T) {
	past, _ := testEvents()
	d := &Data{Events: meetup.File{Past: past}, Talks: []TalkYear{{Year: 2021}}}
	d.settle(time.Now()) // sorts newest first, as Load does
	var got []string
	for _, y := range meetupsPage(d).Years {
		got = append(got, strings.Repeat("x", len(y.Events)))
		if y.HasTalks != (y.Year == 2021) {
			t.Errorf("%d: HasTalks = %v", y.Year, y.HasTalks)
		}
	}
	if strings.Join(got, ",") != "x,xx" {
		t.Errorf("events per year (newest first) = %v, want [x xx]", got)
	}
}

func TestBuildWithNoData(t *testing.T) {
	out := t.TempDir()
	if err := Build(&Data{}, out, time.Now()); err != nil {
		t.Fatal(err)
	}
	home, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(home), "hasn't been announced yet") || strings.Contains(string(home), "0 meetups") {
		t.Errorf("empty home page is wrong:\n%s", home)
	}
}

func TestMeetupsPageShowsWhenWeMeet(t *testing.T) {
	var d Data
	for _, day := range []string{"2026-02-05", "2026-03-05", "2026-04-02"} {
		d.Events.Past = append(d.Events.Past, evening(day, "18:00", 40, "Atlassian"))
	}
	out := t.TempDir()
	if err := Build(&d, out, time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(filepath.Join(out, "meetups.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`<h2 id="when">When we meet</h2>`,
		`<caption>Day of the week</caption>`,
		`<th scope="row">Thursday</th><td class="num">3</td><td class="num">40</td>`,
		`<summary>More: start time, month and venue</summary>`,
		`<caption>Venue</caption>`,
	} {
		if !strings.Contains(string(page), want) {
			t.Errorf("meetups.html is missing %q", want)
		}
	}
}

func TestTalksIndexPage(t *testing.T) {
	d := Data{Talks: []TalkYear{
		{Year: 2026, Markdown: []byte("# 2026 talks\n\n- **Building a coding agent** by A\n- **Testing with fuzz** by B\n")},
		{Year: 2024, Markdown: []byte("# 2024 talks\n\n- **Intro to Testing** by C\n")},
	}}
	out := t.TempDir()
	if err := Build(&d, out, time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(filepath.Join(out, "talks.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`<h1 class="measure">Talks since 2024</h1>`,
		`AI and LLMs: 50% of talks in 2025–2026, up from 0% in 2021–2024.`,
		`<th scope="row">Testing</th>`,
		`<a href="talks-2026.html">2026</a> <span>2 talks</span>`,
		`<a href="talks.html" aria-current="page">Talks</a>`,
	} {
		if !strings.Contains(string(page), want) {
			t.Errorf("talks.html is missing %q", want)
		}
	}
}
