package meetup

import (
	"errors"
	"testing"
)

func TestMergeKeepsSavedRSVPsAndTakesMeetupFields(t *testing.T) {
	saved := []Event{{ID: "1", Title: "Old title", RSVPs: 41}}
	fetched := []Event{{ID: "1", Title: "New title"}, {ID: "2", Title: "Brand new"}}

	got, err := Merge(saved, fetched)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d events, want 2", len(got))
	}
	if got[0].Title != "New title" || got[0].RSVPs != 41 {
		t.Errorf("event 1 = %+v, want new title and 41 RSVPs", got[0])
	}
	if got[1].RSVPs != 0 {
		t.Errorf("new event should have 0 RSVPs until its page is read, got %d", got[1].RSVPs)
	}
	if fetched[0].RSVPs != 0 {
		t.Error("Merge modified the fetched slice")
	}
}

func TestMergeRefusesToShrink(t *testing.T) {
	saved := []Event{{ID: "1"}, {ID: "2"}}
	_, err := Merge(saved, []Event{{ID: "1"}})
	if !errors.Is(err, ErrShrunk) {
		t.Fatalf("err = %v, want ErrShrunk", err)
	}
}

// Same number of events, but one saved event is gone and a different one has
// appeared. A count check would miss this; an ID check does not.
func TestMergeRefusesWhenAnEventDisappears(t *testing.T) {
	saved := []Event{{ID: "1"}, {ID: "2"}}
	_, err := Merge(saved, []Event{{ID: "1"}, {ID: "3"}})
	if !errors.Is(err, ErrShrunk) {
		t.Fatalf("err = %v, want ErrShrunk", err)
	}
}
