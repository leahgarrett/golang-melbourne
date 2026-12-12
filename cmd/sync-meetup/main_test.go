package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leahgarrett/golang-melbourne/internal/meetup"
)

// fakeMeetup serves the GraphQL endpoint at /gql and event pages at /e/{id}/.
func fakeMeetup(t *testing.T, pastIDs []string, upcomingID string) (*httptest.Server, *int) {
	pageHits := new(int)
	var srv *httptest.Server
	node := func(id, date string) string {
		return fmt.Sprintf(`{"node":{"id":%q,"title":"Event %s","description":"","dateTime":%q,"eventUrl":"%s/e/%s/","eventType":"PHYSICAL","venue":null}}`,
			id, id, date, srv.URL, id)
	}
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/gql" {
			body, _ := io.ReadAll(r.Body)
			if strings.Contains(string(body), "memberCounts") {
				fmt.Fprint(w, `{"data":{"groupByUrlname":{"stats":{"memberCounts":{"all":2300}}}}}`)
				return
			}
			var edges []string
			if strings.Contains(string(body), "status: PAST") {
				for i, id := range pastIDs {
					edges = append(edges, node(id, fmt.Sprintf("2026-0%d-09T18:00:00+10:00", i+1)))
				}
			} else if upcomingID != "" {
				edges = append(edges, node(upcomingID, "2026-12-10T18:15:00+11:00"))
			}
			fmt.Fprintf(w, `{"data":{"groupByUrlname":{"events":{"pageInfo":{"hasNextPage":false,"endCursor":""},"edges":[%s]}}}}`,
				strings.Join(edges, ","))
			return
		}
		*pageHits++
		id := strings.Trim(strings.TrimPrefix(r.URL.Path, "/e/"), "/")
		fmt.Fprintf(w, `"goingCount":{"__typename":"RsvpConnection","totalCount":%d}`, len(id)*10)
	}))
	t.Cleanup(srv.Close)
	return srv, pageHits
}

func TestRunFillsCountsOnlyWhereMissing(t *testing.T) {
	srv, pageHits := fakeMeetup(t, []string{"1", "22"}, "333")
	path := filepath.Join(t.TempDir(), "events.json")
	if err := meetup.Save(path, meetup.File{Past: []meetup.Event{{ID: "1", RSVPs: 41}}}); err != nil {
		t.Fatal(err)
	}
	c := meetup.NewClient()
	c.Endpoint = srv.URL + "/gql"

	if err := run(context.Background(), c, "golang-mel", path, 0); err != nil {
		t.Fatal(err)
	}

	f, err := meetup.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, e := range append(f.Past, f.Upcoming...) {
		got[e.ID] = e.RSVPs
	}
	want := map[string]int{"1": 41, "22": 20, "333": 30}
	for id, n := range want {
		if got[id] != n {
			t.Errorf("event %s RSVPs = %d, want %d", id, got[id], n)
		}
	}
	if *pageHits != 2 {
		t.Errorf("read %d event pages, want 2 (event 1 already had a count)", *pageHits)
	}
	if f.Group != "golang-mel" || len(f.Upcoming) != 1 {
		t.Errorf("file = %+v", f)
	}
}

func TestRunLeavesFileAloneWhenMeetupShrinks(t *testing.T) {
	srv, _ := fakeMeetup(t, []string{"1"}, "")
	path := filepath.Join(t.TempDir(), "events.json")
	before := meetup.File{Group: "golang-mel", Past: []meetup.Event{{ID: "1", RSVPs: 5}, {ID: "2", RSVPs: 6}}}
	if err := meetup.Save(path, before); err != nil {
		t.Fatal(err)
	}
	c := meetup.NewClient()
	c.Endpoint = srv.URL + "/gql"

	if err := run(context.Background(), c, "golang-mel", path, 0); err == nil {
		t.Fatal("want an error")
	}
	after, err := meetup.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	b1, _ := json.Marshal(before.Past)
	b2, _ := json.Marshal(after.Past)
	if string(b1) != string(b2) {
		t.Errorf("file changed:\n%s\n%s", b1, b2)
	}
}

// Event pages answer 500, so the run fails after the API calls succeeded.
// The saved file must come through byte for byte.
func TestRunLeavesFileAloneWhenAPageFails(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/gql" {
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		// Past events: the saved one (1) plus a new one (2) that needs a page read.
		fmt.Fprintf(w, `{"data":{"groupByUrlname":{"events":{"pageInfo":{"hasNextPage":false,"endCursor":""},"edges":[
			{"node":{"id":"1","title":"Event 1","description":"","dateTime":"2026-01-09T18:00:00+11:00","eventUrl":"%s/e/1/","eventType":"PHYSICAL","venue":null}},
			{"node":{"id":"2","title":"Event 2","description":"","dateTime":"2026-02-09T18:00:00+11:00","eventUrl":"%s/e/2/","eventType":"PHYSICAL","venue":null}}]}}}}`,
			srv.URL, srv.URL)
	}))
	t.Cleanup(srv.Close)

	path := filepath.Join(t.TempDir(), "events.json")
	if err := meetup.Save(path, meetup.File{Group: "golang-mel", Past: []meetup.Event{{ID: "1", RSVPs: 5}}}); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	c := meetup.NewClient()
	c.Endpoint = srv.URL + "/gql"

	if err := run(context.Background(), c, "golang-mel", path, 0); err == nil {
		t.Fatal("want an error when an event page fails")
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Errorf("file changed:\n%s\n%s", before, after)
	}
}

func TestRunRecordsMembersOncePerDay(t *testing.T) {
	srv, _ := fakeMeetup(t, []string{"1"}, "")
	path := filepath.Join(t.TempDir(), "events.json")
	if err := meetup.Save(path, meetup.File{
		Past:    []meetup.Event{{ID: "1", RSVPs: 41}},
		Members: []meetup.MemberCount{{Date: "2026-12-05", Count: 2278}, {Date: "2026-12-12", Count: 2290}},
	}); err != nil {
		t.Fatal(err)
	}
	c := meetup.NewClient()
	c.Endpoint = srv.URL + "/gql"

	for _, day := range []string{"2026-12-12", "2026-12-19"} {
		today = func() string { return day }
		if err := run(context.Background(), c, "golang-mel", path, 0); err != nil {
			t.Fatal(err)
		}
	}
	f, err := meetup.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []meetup.MemberCount{{Date: "2026-12-05", Count: 2278}, {Date: "2026-12-12", Count: 2300}, {Date: "2026-12-19", Count: 2300}}
	if fmt.Sprint(f.Members) != fmt.Sprint(want) {
		t.Errorf("members = %v, want %v (same day replaced, new day added)", f.Members, want)
	}
}
