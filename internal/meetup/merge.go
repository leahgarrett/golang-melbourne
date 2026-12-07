package meetup

import (
	"errors"
	"fmt"
	"slices"
)

// ErrShrunk means a saved past event is missing from what Meetup returned.
var ErrShrunk = errors.New("a saved past event is missing from what Meetup returned")

// Merge combines freshly fetched past events with the saved ones. Fetched
// events win for every field except RSVPs: the public API does not report
// counts, so saved counts are kept. New events get 0 until their page is read.
// It refuses (ErrShrunk) if any saved event is absent from fetched, because
// past events should never disappear and that usually means a partial response.
func Merge(saved, fetched []Event) ([]Event, error) {
	have := make(map[string]bool, len(fetched))
	for _, e := range fetched {
		have[e.ID] = true
	}
	for _, e := range saved {
		if !have[e.ID] {
			return nil, fmt.Errorf("%w: saved event %s (%s) is missing from Meetup", ErrShrunk, e.ID, e.Title)
		}
	}
	rsvps := make(map[string]int, len(saved))
	for _, e := range saved {
		rsvps[e.ID] = e.RSVPs
	}
	out := slices.Clone(fetched)
	for i := range out {
		out[i].RSVPs = rsvps[out[i].ID]
	}
	return out, nil
}
