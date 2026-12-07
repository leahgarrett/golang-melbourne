// Command sync-meetup updates data/meetups/events.json from Meetup.
//
//	go run ./cmd/sync-meetup
//
// It uses Meetup's public API and event pages; no login is needed. If anything
// fails, it exits with status 1 and leaves the file unchanged.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/leahgarrett/golang-melbourne/internal/meetup"
)

func main() {
	group := flag.String("group", "golang-mel", "Meetup group name, as in its URL")
	out := flag.String("out", "data/meetups/events.json", "events file to update")
	delay := flag.Duration("delay", time.Second, "pause before each event page request")
	flag.Parse()

	if err := run(context.Background(), meetup.NewClient(), *group, *out, *delay); err != nil {
		fmt.Fprintln(os.Stderr, "sync-meetup:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, c *meetup.Client, group, path string, delay time.Duration) error {
	saved, err := meetup.Load(path)
	if err != nil {
		return err
	}
	fetched, err := c.Events(ctx, group, "PAST")
	if err != nil {
		return err
	}
	past, err := meetup.Merge(saved.Past, fetched)
	if err != nil {
		return err
	}
	upcoming, err := c.Events(ctx, group, "ACTIVE")
	if err != nil {
		return err
	}

	for i := range past {
		if past[i].RSVPs > 0 {
			continue
		}
		if err := fillRSVPs(ctx, c, &past[i], delay); err != nil {
			return err
		}
	}
	for i := range upcoming {
		if err := fillRSVPs(ctx, c, &upcoming[i], delay); err != nil {
			return err
		}
	}

	return meetup.Save(path, meetup.File{Group: group, Past: past, Upcoming: upcoming})
}

func fillRSVPs(ctx context.Context, c *meetup.Client, e *meetup.Event, delay time.Duration) error {
	time.Sleep(delay)
	n, err := c.GoingCount(ctx, e.URL)
	if err != nil {
		return fmt.Errorf("event %s (%s): %w", e.ID, e.Title, err)
	}
	e.RSVPs = n
	return nil
}
