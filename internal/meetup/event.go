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
}

// File is the layout of events.json.
type File struct {
	Group    string  `json:"group"`
	Past     []Event `json:"past"`
	Upcoming []Event `json:"upcoming"`
}
