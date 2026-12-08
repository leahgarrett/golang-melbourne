// Package site builds the Golang Melbourne website from the data in this
// repo: the meetup archive, the poll summaries and the talks pages. It writes
// plain HTML, CSS and SVG, with no JavaScript framework.
package site

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/leahgarrett/golang-melbourne/internal/meetup"
	"github.com/leahgarrett/golang-melbourne/internal/polls"
)

// Data is everything the site is built from.
type Data struct {
	Events meetup.File    // Past is newest first
	Polls  []polls.Result // oldest first
	Talks  []TalkYear     // newest first
}

// TalkYear is one talks/YYYY.md file.
type TalkYear struct {
	Year     int
	Markdown []byte
}

// Load reads the site's data from the repo at root.
func Load(root string) (*Data, error) {
	var d Data
	if err := readJSON(filepath.Join(root, "data", "meetups", "events.json"), &d.Events); err != nil {
		return nil, err
	}
	// Sort newest first ourselves rather than trusting the file's order.
	slices.SortFunc(d.Events.Past, func(a, b meetup.Event) int { return b.Start.Compare(a.Start) })
	slices.SortFunc(d.Events.Upcoming, func(a, b meetup.Event) int { return a.Start.Compare(b.Start) })

	// Poll files are named by id (YYYY-MM), so sorting by name sorts by date.
	pollFiles, err := filepath.Glob(filepath.Join(root, "data", "polls", "*.json"))
	if err != nil {
		return nil, err
	}
	slices.Sort(pollFiles)
	for _, f := range pollFiles {
		var r polls.Result
		if err := readJSON(f, &r); err != nil {
			return nil, err
		}
		d.Polls = append(d.Polls, r)
	}

	talkFiles, err := filepath.Glob(filepath.Join(root, "talks", "[0-9][0-9][0-9][0-9].md"))
	if err != nil {
		return nil, err
	}
	for _, f := range talkFiles {
		year, _ := strconv.Atoi(strings.TrimSuffix(filepath.Base(f), ".md"))
		md, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		d.Talks = append(d.Talks, TalkYear{Year: year, Markdown: md})
	}
	slices.SortFunc(d.Talks, func(a, b TalkYear) int { return b.Year - a.Year })
	return &d, nil
}

func readJSON(path string, v any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// startedGrace is how long after its start a meetup stops being "next".
const startedGrace = 3 * time.Hour

// settle moves upcoming meetups that have already happened into Past. The
// site is rebuilt daily, but events.json only changes when someone merges
// the weekly sync, so without this the home page would keep inviting people
// to RSVP to a meetup that is over.
func (d *Data) settle(now time.Time) {
	var upcoming []meetup.Event
	for _, e := range d.Events.Upcoming {
		if now.Before(e.Start.Add(startedGrace)) {
			upcoming = append(upcoming, e)
		} else {
			d.Events.Past = append(d.Events.Past, e)
		}
	}
	d.Events.Upcoming = upcoming
	slices.SortFunc(d.Events.Past, func(a, b meetup.Event) int { return b.Start.Compare(a.Start) })
}
