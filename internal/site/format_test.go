package site

import (
	"testing"
	"time"
)

func TestShortVenue(t *testing.T) {
	tests := []struct {
		venue  string
		online bool
		want   string
	}{
		{"Atlassian Melbourne Office, Level 20, 100 Queen Street, Melbourne, VIC 3000 · Melbourne", false, "Atlassian Melbourne Office"},
		{"Stile Education · Melbourne", false, "Stile Education"},
		{"", true, "Online"},
		{"", false, ""},
	}
	for _, tt := range tests {
		if got := shortVenue(tt.venue, tt.online); got != tt.want {
			t.Errorf("shortVenue(%q, %v) = %q, want %q", tt.venue, tt.online, got, tt.want)
		}
	}
}

func TestDates(t *testing.T) {
	mel := time.FixedZone("AEDT", 11*60*60)
	at := time.Date(2026, 12, 10, 18, 15, 0, 0, mel)
	if got := longDate(at); got != "Thursday 10 December 2026" {
		t.Errorf("longDate = %q", got)
	}
	if got := shortDate(at); got != "10 Dec" {
		t.Errorf("shortDate = %q", got)
	}
	if got := clock(at); got != "6:15pm" {
		t.Errorf("clock = %q", got)
	}
}
