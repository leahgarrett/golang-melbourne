// Package meetup reads Golang Melbourne's events from Meetup and stores them
// in data/meetups/events.json.
package meetup

import "time"

// Event is one meetup. It holds no attendee or member data.
type Event struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Start       time.Time `json:"start"`
	Venue       string    `json:"venue"`
	Online      bool      `json:"online"`
	URL         string    `json:"url"`
	RSVPs       int       `json:"rsvps"`
	Description string    `json:"description"`

	End       time.Time `json:"end,omitzero"`
	Place     *Place    `json:"place,omitempty"`      // nil for online events
	RSVPLimit int       `json:"rsvp_limit,omitempty"` // 0 means no limit
	Photos    int       `json:"photos,omitempty"`
	Comments  int       `json:"comments,omitempty"`
}

// Place is where an event was held, split into parts for grouping by venue
// or mapping. Venue keeps the one-line form for display.
type Place struct {
	Name string  `json:"name"`
	City string  `json:"city,omitempty"`
	Lat  float64 `json:"lat,omitempty"`
	Lon  float64 `json:"lon,omitempty"`
}

// File is the layout of events.json.
type File struct {
	Group    string  `json:"group"`
	Past     []Event `json:"past"`
	Upcoming []Event `json:"upcoming"`
}
