package site

import (
	"fmt"
	"testing"
	"time"

	"github.com/leahgarrett/golang-melbourne/internal/meetup"
)

func evening(date, clock string, rsvps int, place string) meetup.Event {
	start, err := time.Parse("2006-01-02 15:04 -0700", date+" "+clock+" +1100")
	if err != nil {
		panic(err)
	}
	e := meetup.Event{Start: start, End: start.Add(2 * time.Hour), RSVPs: rsvps}
	if place == "" {
		e.Online = true
	} else {
		e.Place = &meetup.Place{Name: place}
	}
	return e
}

func breakdown(t *testing.T, bs []Breakdown, id string) Breakdown {
	t.Helper()
	for _, b := range bs {
		if b.ID == id {
			return b
		}
	}
	t.Fatalf("no breakdown %q", id)
	return Breakdown{}
}

func TestWhenWeMeet(t *testing.T) {
	past := []meetup.Event{
		evening("2026-03-12", "18:00", 40, "Atlassian"), // Thu, week 2
		evening("2026-02-05", "18:00", 60, "Atlassian"), // Thu, week 1
		evening("2025-05-06", "18:30", 30, ""),          // Tue, week 1, online
		evening("2016-05-03", "18:30", 20, "99designs"), // Tue, week 1, old
		evening("2016-06-07", "18:30", 10, "99designs"), // Tue, week 1, old
	}
	hack := evening("2015-01-23", "18:00", 99, "Somewhere")
	hack.End = hack.Start.Add(40 * time.Hour)
	noCount := evening("2026-04-09", "18:00", 0, "Atlassian")
	past = append(past, hack, noCount)

	w := whenWeMeet(past)
	if w.Recent != "2024–2026" {
		t.Errorf("recent = %q, want 2024–2026", w.Recent)
	}
	if w.Count != 5 {
		t.Errorf("count = %d, want 5 (no hackathon, no event without RSVPs)", w.Count)
	}

	day := breakdown(t, w.Breakdowns, "day")
	if len(day.Rows) != 2 || day.Rows[0].Label != "Tuesday" || day.Rows[1].Label != "Thursday" {
		t.Fatalf("day rows = %+v, want Tuesday then Thursday", day.Rows)
	}
	tue, thu := day.Rows[0], day.Rows[1]
	if tue.All != (Stat{N: 3, Median: 20}) || tue.Recent != (Stat{N: 1, Median: 30}) {
		t.Errorf("Tuesday = %+v", tue)
	}
	if thu.All != (Stat{N: 2, Median: 50}) || thu.Recent != (Stat{N: 2, Median: 50}) {
		t.Errorf("Thursday = %+v", thu)
	}

	week := breakdown(t, w.Breakdowns, "week")
	if week.Rows[0].Label != "1st week" || week.Rows[0].All.N != 4 || week.Rows[1].Label != "2nd week" {
		t.Errorf("week rows = %+v", week.Rows)
	}

	clock := breakdown(t, w.Breakdowns, "time")
	if clock.Rows[0].Label != "6:00pm" || clock.Rows[1].Label != "6:30pm" {
		t.Errorf("time rows = %+v", clock.Rows)
	}

	venue := breakdown(t, w.Breakdowns, "venue")
	if venue.Rows[0].Label != "99designs" && venue.Rows[0].Label != "Atlassian" {
		t.Errorf("venue rows = %+v", venue.Rows)
	}
	var online bool
	for _, r := range venue.Rows {
		online = online || r.Label == "Online"
	}
	if !online {
		t.Errorf("venue rows have no Online row: %+v", venue.Rows)
	}

	month := breakdown(t, w.Breakdowns, "month")
	if month.Rows[0].Label != "February" {
		t.Errorf("month rows should run in calendar order from the first month seen: %+v", month.Rows)
	}
}

func TestMedian(t *testing.T) {
	for _, c := range []struct {
		in   []int
		want int
	}{{nil, 0}, {[]int{5}, 5}, {[]int{3, 1, 2}, 2}, {[]int{10, 20}, 15}, {[]int{1, 2}, 2}} {
		if got := median(c.in); got != c.want {
			t.Errorf("median(%v) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestVenuesFoldsTheRest(t *testing.T) {
	var past []meetup.Event
	for i := range topVenues + 2 {
		past = append(past, evening("2026-02-05", "18:00", 10+i, fmt.Sprintf("Venue %d", i)))
	}
	past = append(past, evening("2026-03-05", "18:00", 50, "Venue 0"))
	v := breakdown(t, whenWeMeet(past).Breakdowns, "venue")
	if len(v.Rows) != topVenues+1 {
		t.Fatalf("got %d rows, want %d", len(v.Rows), topVenues+1)
	}
	if v.Rows[0].Label != "Venue 0" || v.Rows[0].All.N != 2 {
		t.Errorf("first row = %+v, want the most used venue", v.Rows[0])
	}
	last := v.Rows[topVenues]
	if last.Label != "2 other venues" || last.All.N != 2 || last.All.Median != -1 {
		t.Errorf("last row = %+v", last)
	}
}

func TestWhenHeadlineAndText(t *testing.T) {
	var past []meetup.Event
	for _, d := range []string{"2026-02-05", "2026-03-05", "2026-04-02"} { // Thursdays
		past = append(past, evening(d, "18:00", 40, "Atlassian"))
	}
	for _, d := range []string{"2025-02-04", "2025-03-04", "2025-04-01"} { // Tuesdays
		past = append(past, evening(d, "18:00", 30, "Atlassian"))
	}
	w := whenWeMeet(past)
	want := "In 2024–2026, Thursday meetups drew a median of 40 RSVPs, and Tuesday meetups 30."
	if got := w.Headline(); got != want {
		t.Errorf("headline = %q, want %q", got, want)
	}
	old := evening("2016-05-06", "18:00", 5, "Atlassian") // a Friday, but not recent
	if got := whenWeMeet(append(past, old)).Headline(); got != want {
		t.Errorf("headline with an old Friday = %q, want %q", got, want)
	}
	if whenWeMeet(past[:3]).Headline() != "" {
		t.Error("headline with one day should be empty")
	}
	if (Stat{}).MedianText() != "–" || (Stat{N: 2, Median: -1}).MedianText() != "–" || (Stat{N: 3, Median: 7}).MedianText() != "7" {
		t.Error("MedianText wrong")
	}
	if !(Stat{N: 2}).Few() || (Stat{N: 3}).Few() || (Stat{}).Few() {
		t.Error("Few wrong")
	}
}
