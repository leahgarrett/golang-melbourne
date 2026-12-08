package site

import (
	"fmt"
	"html/template"
	"slices"
	"strings"
	"time"

	"github.com/leahgarrett/golang-melbourne/internal/meetup"
)

// The ribbon's size in SVG units. The page scales it to fit.
const (
	ribbonW     = 980.0
	ribbonTop   = 4.0
	ribbonPlotH = 170.0
	ribbonBarW  = 4.0
	ribbonH     = ribbonTop + ribbonPlotH + 22 // room for the year labels
)

// Ribbon draws every meetup as one bar on a timeline, oldest on the left.
// A bar's height is its RSVP count, online meetups are drawn hollow, and the
// next meetup (if there is one) is the yellow bar at the end. Gaps in the
// ribbon are real: months with no meetup.
func Ribbon(past []meetup.Event, next *meetup.Event) template.HTML {
	events := slices.Clone(past)
	slices.SortFunc(events, func(a, b meetup.Event) int { return a.Start.Compare(b.Start) })
	all := events
	if next != nil {
		all = append(slices.Clone(events), *next)
	}
	if len(all) == 0 {
		return ""
	}

	first, last := all[0].Start, all[len(all)-1].Start
	t0 := time.Date(first.Year(), 1, 1, 0, 0, 0, 0, first.Location())
	t1 := time.Date(last.Year()+1, 1, 1, 0, 0, 0, 0, first.Location())
	x := func(t time.Time) float64 { return float64(t.Sub(t0)) / float64(t1.Sub(t0)) * ribbonW }

	most := 1
	for _, e := range all {
		most = max(most, e.RSVPs)
	}
	base := ribbonTop + ribbonPlotH

	var b strings.Builder
	fmt.Fprintf(&b, `<svg class="ribbon" viewBox="0 0 %.0f %.0f" role="img" aria-labelledby="ribbon-title">`, ribbonW, ribbonH)
	title := fmt.Sprintf("The next meetup, %s.", last.Format("January 2006")) // only the next one is known
	if len(events) > 0 {
		title = fmt.Sprintf("%d meetups from %s to %s. Each bar is one meetup; taller bars had more RSVPs.",
			len(events), first.Format("January 2006"), events[len(events)-1].Start.Format("January 2006"))
	}
	fmt.Fprintf(&b, `<title id="ribbon-title">%s</title>`, template.HTMLEscapeString(title))
	for y := t0.Year(); y < t1.Year(); y++ {
		xx := x(time.Date(y, 1, 1, 0, 0, 0, 0, first.Location()))
		fmt.Fprintf(&b, `<line class="tick" x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f"/>`, xx, base, xx, base+6)
		fmt.Fprintf(&b, `<text class="year" x="%.1f" y="%.1f">%d</text>`, xx+3, base+18, y)
	}
	fmt.Fprintf(&b, `<line class="base" x1="0" y1="%.1f" x2="%.0f" y2="%.1f"/>`, base, ribbonW, base)

	for _, e := range all {
		h := max(2, float64(e.RSVPs)/float64(most)*ribbonPlotH)
		class := "bar"
		label := fmt.Sprintf("%s: %s, %d RSVPs", e.Start.Format("2 Jan 2006"), e.Title, e.RSVPs)
		switch {
		case next != nil && e.ID == next.ID:
			class += " next"
			label = fmt.Sprintf("Next meetup, %s: %s, %d RSVPs so far", e.Start.Format("2 Jan 2006"), e.Title, e.RSVPs)
		case e.Online:
			class += " online"
		}
		// tabindex -1: keyboard and screen reader users get the same links,
		// as a list, on the meetups page.
		// Only link to https URLs: this SVG doesn't go through html/template's URL checks.
		open, end := `<g>`, `</g>`
		if strings.HasPrefix(e.URL, "https://") {
			open, end = fmt.Sprintf(`<a href="%s" tabindex="-1">`, template.HTMLEscapeString(e.URL)), `</a>`
		}
		fmt.Fprintf(&b, `%s<title>%s</title><rect class="%s" x="%.1f" y="%.1f" width="%.0f" height="%.1f"/>%s`,
			open, template.HTMLEscapeString(label), class,
			max(0, x(e.Start)-ribbonBarW/2), base-h, ribbonBarW, h, end)
	}
	b.WriteString(`</svg>`)
	return template.HTML(b.String())
}
