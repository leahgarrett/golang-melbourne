package site

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/leahgarrett/golang-melbourne/internal/meetup"
)

// WhenWeMeet compares meetups by day, week of the month, start time, month
// and venue, using RSVPs as the measure of turnout (Meetup has no attendance).
type WhenWeMeet struct {
	Count      int    // evening meetups counted
	Recent     string // the recent years, e.g. "2024–2026"
	Breakdowns []Breakdown
}

// Breakdown is one way of grouping the meetups.
type Breakdown struct {
	ID, Title string
	Rows      []BreakRow
}

// BreakRow is one group, over all years and over the recent years alone.
// Comparing within recent years matters: the group moved from Tuesdays to
// Thursdays, so an all-years comparison mostly shows the change of era.
type BreakRow struct {
	Label       string
	All, Recent Stat
}

// Stat is how many meetups a group has and their median RSVPs.
type Stat struct{ N, Median int }

const (
	recentYears = 3
	// Longer events are hackathons and conferences, not evening meetups.
	longestEvening = 4 * time.Hour
	topVenues      = 8
)

// venueAliases joins venues that Meetup lists under more than one name.
var venueAliases = map[string]string{
	"Atlassian Melbourne Office": "Atlassian",
	"Seek.com":                   "SEEK",
	"SEEK Limited":               "SEEK",
	"ANZ Branch Docklands":       "ANZ",
	"ANZ Centre Melbourne":       "ANZ",
	"PaperCut Software Pty Ltd":  "PaperCut",
	"Versent Pty Ltd":            "Versent",
}

func whenWeMeet(past []meetup.Event) WhenWeMeet {
	var evs []meetup.Event
	last := 0
	for _, e := range past {
		if e.RSVPs == 0 || (!e.End.IsZero() && e.End.Sub(e.Start) > longestEvening) {
			continue
		}
		evs = append(evs, e)
		last = max(last, e.Start.Year())
	}
	w := WhenWeMeet{Count: len(evs)}
	if len(evs) == 0 {
		return w
	}
	from := last - recentYears + 1
	w.Recent = fmt.Sprintf("%d–%d", from, last)

	group := func(id, title string, key func(meetup.Event) (string, int)) Breakdown {
		type acc struct {
			order       int
			all, recent []int
		}
		groups := map[string]*acc{}
		for _, e := range evs {
			label, order := key(e)
			if label == "" {
				continue
			}
			g := groups[label]
			if g == nil {
				g = &acc{order: order}
				groups[label] = g
			}
			g.all = append(g.all, e.RSVPs)
			if e.Start.Year() >= from {
				g.recent = append(g.recent, e.RSVPs)
			}
		}
		b := Breakdown{ID: id, Title: title}
		for label, g := range groups {
			b.Rows = append(b.Rows, BreakRow{
				Label:  label,
				All:    Stat{N: len(g.all), Median: median(g.all)},
				Recent: Stat{N: len(g.recent), Median: median(g.recent)},
			})
		}
		slices.SortFunc(b.Rows, func(x, y BreakRow) int {
			return cmp.Or(cmp.Compare(groups[x.Label].order, groups[y.Label].order), cmp.Compare(x.Label, y.Label))
		})
		return b
	}

	w.Breakdowns = []Breakdown{
		group("day", "Day of the week", func(e meetup.Event) (string, int) {
			return e.Start.Weekday().String(), int(e.Start.Weekday())
		}),
		group("week", "Week of the month", func(e meetup.Event) (string, int) {
			n := (e.Start.Day()-1)/7 + 1
			return ordinal(n) + " week", n
		}),
		group("time", "Start time", func(e meetup.Event) (string, int) {
			return strings.ToLower(e.Start.Format("3:04PM")), e.Start.Hour()*60 + e.Start.Minute()
		}),
		group("month", "Month", func(e meetup.Event) (string, int) {
			return e.Start.Month().String(), int(e.Start.Month())
		}),
		venues(group("venue", "Venue", func(e meetup.Event) (string, int) {
			switch {
			case e.Online:
				return "Online", 0
			case e.Place == nil:
				return "", 0
			}
			return cmp.Or(venueAliases[e.Place.Name], e.Place.Name), 0
		})),
	}
	return w
}

// venues puts the most used venues first and folds the rest into one row.
func venues(b Breakdown) Breakdown {
	slices.SortStableFunc(b.Rows, func(x, y BreakRow) int { return cmp.Compare(y.All.N, x.All.N) })
	if len(b.Rows) <= topVenues {
		return b
	}
	rest := b.Rows[topVenues:]
	other := BreakRow{Label: fmt.Sprintf("%d other venues", len(rest))}
	for _, r := range rest {
		other.All.N += r.All.N
		other.Recent.N += r.Recent.N
	}
	other.All.Median, other.Recent.Median = -1, -1 // a median of medians would mislead
	b.Rows = append(b.Rows[:topVenues:topVenues], other)
	return b
}

func ordinal(n int) string {
	switch n {
	case 1:
		return "1st"
	case 2:
		return "2nd"
	case 3:
		return "3rd"
	}
	return fmt.Sprintf("%dth", n)
}

// median rounds halves up; it is 0 for no values.
func median(xs []int) int {
	if len(xs) == 0 {
		return 0
	}
	s := slices.Sorted(slices.Values(xs))
	m := len(s) / 2
	if len(s)%2 == 1 {
		return s[m]
	}
	return (s[m-1] + s[m] + 1) / 2
}

// fewMeetups is the size below which a median is shown faded: one or two
// meetups say little about a day or venue.
const fewMeetups = 3

// Few reports whether the median rests on too few meetups to compare.
func (s Stat) Few() bool { return s.N > 0 && s.N < fewMeetups }

// MedianText is the median for display, or a dash when there is none.
func (s Stat) MedianText() string {
	if s.N == 0 || s.Median < 0 {
		return "–"
	}
	return fmt.Sprint(s.Median)
}

// Headline compares the two days most used in recent years, or is empty if
// fewer than two days have enough meetups.
func (w WhenWeMeet) Headline() string {
	for _, b := range w.Breakdowns {
		if b.ID != "day" {
			continue
		}
		var days []BreakRow
		for _, r := range b.Rows {
			if r.Recent.N >= fewMeetups {
				days = append(days, r)
			}
		}
		if len(days) < 2 {
			return ""
		}
		slices.SortStableFunc(days, func(x, y BreakRow) int { return cmp.Compare(y.Recent.Median, x.Recent.Median) })
		a, z := days[0], days[len(days)-1]
		return fmt.Sprintf("In %s, %s meetups drew a median of %d RSVPs, and %s meetups %d.",
			w.Recent, a.Label, a.Recent.Median, z.Label, z.Recent.Median)
	}
	return ""
}
