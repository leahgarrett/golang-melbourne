package meetup

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func testClient(url string) *Client {
	c := NewClient()
	c.Endpoint = url
	return c
}

func TestEventsFollowsCursorAndMapsFields(t *testing.T) {
	var cursors []any
	var body0 string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Query     string         `json:"query"`
			Variables map[string]any `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			return
		}
		if !strings.Contains(body.Query, "status: PAST") {
			t.Errorf("query did not ask for PAST events: %s", body.Query)
		}
		if body.Variables["group"] != "golang-mel" {
			t.Errorf("group = %v", body.Variables["group"])
		}
		cursors = append(cursors, body.Variables["after"])
		body0 = body.Query
		if body.Variables["after"] == nil {
			fmt.Fprint(w, `{"data":{"groupByUrlname":{"events":{
				"pageInfo":{"hasNextPage":true,"endCursor":"c1"},
				"edges":[{"node":{"id":"313942561","title":"Golang April @ Atlassian","description":"Talks. Mail organiser@example.com",
					"dateTime":"2026-04-09T18:00:00+10:00","eventUrl":"https://www.meetup.com/golang-mel/events/313942561/",
					"eventType":"PHYSICAL","venue":{"name":"Atlassian Melbourne Office","address":"1 Collins St","city":"Melbourne","lat":-37.81,"lon":144.97},
					"endTime":"2026-04-09T20:30:00+10:00","maxTickets":80,"eventHosts":[{"name":"Ada"},{"name":"Rob Pike"}],"photoAlbum":{"photoCount":5},"comments":{"totalCount":2}}}]}}}}`)
			return
		}
		fmt.Fprint(w, `{"data":{"groupByUrlname":{"events":{
			"pageInfo":{"hasNextPage":false,"endCursor":"c2"},
			"edges":[{"node":{"id":"313521231","title":"Golang March Online Meetup","description":"",
				"dateTime":"2026-03-12T18:00:00+11:00","eventUrl":"https://www.meetup.com/golang-mel/events/313521231/",
				"eventType":"ONLINE","venue":null,"endTime":"2026-03-12T20:00:00+11:00","maxTickets":0,"photoAlbum":null,"comments":{"totalCount":0}}}]}}}}`)
	}))
	defer srv.Close()

	events, err := testClient(srv.URL).Events(context.Background(), "golang-mel", "PAST")
	if err != nil {
		t.Fatal(err)
	}
	if len(cursors) != 2 || cursors[0] != nil || cursors[1] != "c1" {
		t.Fatalf("cursors sent = %v, want [nil c1]", cursors)
	}
	if len(events) != 2 {
		t.Fatalf("got %d events, want 2", len(events))
	}
	a := events[0]
	if a.ID != "313942561" || a.Title != "Golang April @ Atlassian" || a.Online {
		t.Errorf("unexpected first event: %+v", a)
	}
	if a.Description != "Talks. Mail [email removed]" {
		t.Errorf("description = %q, want email redacted", a.Description)
	}
	if a.Venue != "Atlassian Melbourne Office, 1 Collins St · Melbourne" {
		t.Errorf("venue = %q", a.Venue)
	}
	if got := a.Start.Format("2006-01-02T15:04:05-07:00"); got != "2026-04-09T18:00:00+10:00" {
		t.Errorf("start = %s", got)
	}
	if got := a.End.Format("15:04"); got != "20:30" {
		t.Errorf("end = %s, want 20:30", got)
	}
	want := Place{Name: "Atlassian Melbourne Office", City: "Melbourne", Lat: -37.81, Lon: 144.97}
	if a.Place == nil || *a.Place != want {
		t.Errorf("place = %+v, want %+v", a.Place, want)
	}
	if !slices.Equal(a.Hosts, []string{"Ada", "Rob Pike"}) {
		t.Errorf("hosts = %q, want [Ada Rob Pike]", a.Hosts)
	}
	if !strings.Contains(body0, "eventHosts { name }") {
		t.Errorf("query does not ask for host names: %s", body0)
	}
	if a.RSVPLimit != 80 || a.Photos != 5 || a.Comments != 2 {
		t.Errorf("limit, photos, comments = %d, %d, %d; want 80, 5, 2", a.RSVPLimit, a.Photos, a.Comments)
	}
	if events[1].Place != nil || events[1].Photos != 0 {
		t.Errorf("online event should have no place or photos: %+v", events[1])
	}
	if !events[1].Online || events[1].Venue != "" {
		t.Errorf("online event mapped wrongly: %+v", events[1])
	}
}

func TestEventsReportsGraphQLErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"errors":[{"message":"Field 'going' is undefined"}]}`)
	}))
	defer srv.Close()

	_, err := testClient(srv.URL).Events(context.Background(), "golang-mel", "PAST")
	if err == nil || !strings.Contains(err.Error(), "Field 'going' is undefined") {
		t.Fatalf("err = %v, want the API's message", err)
	}
}

func TestEventsReportsMissingGroup(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":{"groupByUrlname":null}}`)
	}))
	defer srv.Close()

	_, err := testClient(srv.URL).Events(context.Background(), "no-such-group", "PAST")
	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("err = %v, want a not found error", err)
	}
}

// A server that says "there is more" but keeps giving the same cursor would
// make Events loop forever. It must give up after the repeated cursor.
func TestEventsStopsWhenCursorDoesNotAdvance(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		fmt.Fprint(w, `{"data":{"groupByUrlname":{"events":{"pageInfo":{"hasNextPage":true,"endCursor":"c1"},"edges":[]}}}}`)
	}))
	defer srv.Close()

	_, err := testClient(srv.URL).Events(context.Background(), "golang-mel", "PAST")
	if err == nil || !strings.Contains(err.Error(), "did not advance") {
		t.Fatalf("err = %v, want a pagination error", err)
	}
	if hits > 2 {
		t.Errorf("server hit %d times, want at most 2", hits)
	}
}

func TestEventsReportsHTTPStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusForbidden)
	}))
	defer srv.Close()

	_, err := testClient(srv.URL).Events(context.Background(), "golang-mel", "PAST")
	if err == nil || !strings.Contains(err.Error(), "403") {
		t.Fatalf("err = %v, want a 403 error", err)
	}
}

func TestEventsRejectsUnknownStatus(t *testing.T) {
	if _, err := NewClient().Events(context.Background(), "golang-mel", "DRAFT"); err == nil {
		t.Fatal("want an error for status DRAFT")
	}
}

func TestParseGoingCount(t *testing.T) {
	page := []byte(`..."waitingCount":{"__typename":"RsvpConnection","totalCount":0},"goingCount":{"__typename":"RsvpConnection","totalCount":30},"waitlistMode":"AUTO"...`)
	n, err := ParseGoingCount(page)
	if err != nil || n != 30 {
		t.Fatalf("got %d, %v; want 30", n, err)
	}
	if _, err := ParseGoingCount([]byte("<html>no data</html>")); err == nil {
		t.Fatal("want an error when the count is missing")
	}
}

func TestGoingCountFetchesPage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/golang-mel/events/1/" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `"goingCount":{"__typename":"RsvpConnection","totalCount":66}`)
	}))
	defer srv.Close()

	n, err := NewClient().GoingCount(context.Background(), srv.URL+"/golang-mel/events/1/")
	if err != nil || n != 66 {
		t.Fatalf("got %d, %v; want 66", n, err)
	}
}

func TestMemberCount(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":{"groupByUrlname":{"stats":{"memberCounts":{"all":2278}}}}}`)
	}))
	defer srv.Close()
	n, err := testClient(srv.URL).MemberCount(context.Background(), "golang-mel")
	if err != nil || n != 2278 {
		t.Fatalf("MemberCount = %d, %v; want 2278", n, err)
	}
}

func TestMemberCountMissingGroup(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":{"groupByUrlname":null}}`)
	}))
	defer srv.Close()
	if _, err := testClient(srv.URL).MemberCount(context.Background(), "nope"); err == nil {
		t.Fatal("want an error for a missing group")
	}
}
