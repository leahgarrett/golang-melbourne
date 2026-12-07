package meetup

import (
	"errors"
	"fmt"
	"slices"
)

// ErrShrunk means Meetup returned fewer past events than are already saved.
var ErrShrunk = errors.New("meetup returned fewer past events than are saved")

// Merge combines freshly fetched past events with the saved ones. Fetched
// events win for every field except RSVPs: the public API does not report
// counts, so saved counts are kept. New events get 0 until their page is read.
func Merge(saved, fetched []Event) ([]Event, error) {
	if len(fetched) < len(saved) {
		return nil, fmt.Errorf("%w: have %d, got %d", ErrShrunk, len(saved), len(fetched))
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
