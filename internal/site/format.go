package site

import (
	"strings"
	"time"
)

// Dates are shown in the event's own time zone (Melbourne), as Meetup gives it.

func longDate(t time.Time) string  { return t.Format("Monday 2 January 2006") }
func shortDate(t time.Time) string { return t.Format("2 Jan") }
func clock(t time.Time) string     { return t.Format("3:04pm") }

// shortVenue turns Meetup's full address, such as
// "Atlassian Melbourne Office, Level 20, 100 Queen Street, Melbourne, VIC 3000 · Melbourne",
// into the venue's name: "Atlassian Melbourne Office".
func shortVenue(venue string, online bool) string {
	v, _, _ := strings.Cut(venue, " · ")
	v, _, _ = strings.Cut(v, ",")
	v = strings.TrimSpace(v)
	if v == "" && online {
		return "Online"
	}
	return v
}
