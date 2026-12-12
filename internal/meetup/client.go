package meetup

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// DefaultEndpoint is Meetup's public GraphQL API. It needs no login.
const DefaultEndpoint = "https://api.meetup.com/gql-ext"

// Client talks to Meetup's public API and event pages.
type Client struct {
	HTTP      *http.Client
	Endpoint  string
	UserAgent string
}

// NewClient returns a Client for the real Meetup API.
func NewClient() *Client {
	return &Client{
		HTTP:      &http.Client{Timeout: 30 * time.Second},
		Endpoint:  DefaultEndpoint,
		UserAgent: "Mozilla/5.0 (compatible; golang-melbourne-sync; +https://github.com/leahgarrett/golang-melbourne)",
	}
}

// %s is replaced by the status, which Events checks against a fixed list.
const eventsQuery = `query($group: String!, $after: String) {
  groupByUrlname(urlname: $group) {
    events(status: %s, first: 50, after: $after) {
      pageInfo { hasNextPage endCursor }
      edges { node { id title description dateTime endTime eventUrl eventType maxTickets
        venue { name address city lat lon }
        photoAlbum { photoCount } comments { totalCount } eventHosts { name } } }
    }
  }
}`

type gqlNode struct {
	ID          string
	Title       string
	Description string
	DateTime    string
	EndTime     string
	EventURL    string
	EventType   string
	MaxTickets  int
	Venue       *struct {
		Name    string
		Address string
		City    string
		Lat     float64
		Lon     float64
	}
	EventHosts []struct{ Name string }
	PhotoAlbum *struct{ PhotoCount int }
	Comments   *struct{ TotalCount int }
}

type gqlResponse struct {
	Data struct {
		Group *struct {
			Events struct {
				PageInfo struct {
					HasNextPage bool
					EndCursor   string
				}
				Edges []struct{ Node gqlNode }
			}
		} `json:"groupByUrlname"`
	}
	Errors []struct{ Message string }
}

// Events returns every event of the group with the given status: "PAST" or
// "ACTIVE" (upcoming). RSVPs is always 0, because the public API does not
// report counts; use GoingCount for those.
func (c *Client) Events(ctx context.Context, group, status string) ([]Event, error) {
	if status != "PAST" && status != "ACTIVE" {
		return nil, fmt.Errorf("unknown event status %q", status)
	}
	query := fmt.Sprintf(eventsQuery, status)

	var events []Event
	var after any // nil asks for the first page
	for {
		payload, err := json.Marshal(map[string]any{
			"query":     query,
			"variables": map[string]any{"group": group, "after": after},
		})
		if err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Endpoint, bytes.NewReader(payload))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		body, err := c.do(req)
		if err != nil {
			return nil, err
		}

		var resp gqlResponse
		if err := json.Unmarshal(body, &resp); err != nil {
			return nil, fmt.Errorf("meetup api: %w", err)
		}
		if len(resp.Errors) > 0 {
			return nil, fmt.Errorf("meetup api: %s", resp.Errors[0].Message)
		}
		if resp.Data.Group == nil {
			return nil, fmt.Errorf("meetup api: group %q not found", group)
		}
		for _, edge := range resp.Data.Group.Events.Edges {
			e, err := edge.Node.toEvent()
			if err != nil {
				return nil, err
			}
			events = append(events, e)
		}
		page := resp.Data.Group.Events.PageInfo
		if !page.HasNextPage {
			return events, nil
		}
		// Guard against a server that always says "more" with the same cursor,
		// which would otherwise loop forever.
		if page.EndCursor == "" || page.EndCursor == after {
			return nil, errors.New("meetup api: pagination did not advance")
		}
		after = page.EndCursor
	}
}

func (n gqlNode) toEvent() (Event, error) {
	start, err := time.Parse(time.RFC3339, n.DateTime)
	if err != nil {
		return Event{}, fmt.Errorf("event %s: %w", n.ID, err)
	}
	e := Event{
		ID:          n.ID,
		Title:       n.Title,
		Start:       start,
		Venue:       n.venue(),
		Online:      n.EventType == "ONLINE",
		URL:         n.EventURL,
		Description: RedactEmails(n.Description),
		RSVPLimit:   n.MaxTickets,
	}
	if n.EndTime != "" {
		if e.End, err = time.Parse(time.RFC3339, n.EndTime); err != nil {
			return Event{}, fmt.Errorf("event %s end: %w", n.ID, err)
		}
	}
	// Meetup gives online events a placeholder venue called "Online event".
	if v := n.Venue; v != nil && !e.Online && v.Name != "" && v.Name != "Online event" {
		e.Place = &Place{Name: v.Name, City: v.City, Lat: v.Lat, Lon: v.Lon}
	}
	for _, h := range n.EventHosts {
		if h.Name != "" {
			e.Hosts = append(e.Hosts, h.Name)
		}
	}
	if n.PhotoAlbum != nil {
		e.Photos = n.PhotoAlbum.PhotoCount
	}
	if n.Comments != nil {
		e.Comments = n.Comments.TotalCount
	}
	return e, nil
}

// venue formats as "Name, Address · City", skipping empty parts.
func (n gqlNode) venue() string {
	if n.Venue == nil {
		return ""
	}
	var parts []string
	for _, p := range []string{n.Venue.Name, n.Venue.Address} {
		if p != "" {
			parts = append(parts, p)
		}
	}
	place := strings.Join(parts, ", ")
	switch {
	case n.Venue.City == "":
		return place
	case place == "":
		return n.Venue.City
	default:
		return place + " · " + n.Venue.City
	}
}

const membersQuery = `query($group: String!) { groupByUrlname(urlname: $group) { stats { memberCounts { all } } } }`

// MemberCount returns how many members the group has now.
func (c *Client) MemberCount(ctx context.Context, group string) (int, error) {
	payload, err := json.Marshal(map[string]any{"query": membersQuery, "variables": map[string]any{"group": group}})
	if err != nil {
		return 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Endpoint, bytes.NewReader(payload))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	body, err := c.do(req)
	if err != nil {
		return 0, err
	}
	var resp struct {
		Data struct {
			Group *struct {
				Stats struct{ MemberCounts struct{ All int } }
			} `json:"groupByUrlname"`
		}
		Errors []struct{ Message string }
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return 0, fmt.Errorf("meetup api: %w", err)
	}
	if len(resp.Errors) > 0 {
		return 0, fmt.Errorf("meetup api: %s", resp.Errors[0].Message)
	}
	if resp.Data.Group == nil {
		return 0, fmt.Errorf("meetup api: group %q not found", group)
	}
	return resp.Data.Group.Stats.MemberCounts.All, nil
}

// do sends req and returns the body, or an error for any status but 200.
func (c *Client) do(req *http.Request) ([]byte, error) {
	req.Header.Set("User-Agent", c.UserAgent)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s %s: %s", req.Method, req.URL, resp.Status)
	}
	return body, nil
}

// goingCountRE reads the RSVP count out of the data Meetup embeds in each event
// page. That is not a public, documented format and Meetup can change it at any
// time. If GoingCount starts failing, this pattern needs updating.
var goingCountRE = regexp.MustCompile(`"goingCount":\{"__typename":"RsvpConnection","totalCount":(\d+)`)

// ParseGoingCount finds the "going" RSVP count embedded in a public event page.
func ParseGoingCount(page []byte) (int, error) {
	m := goingCountRE.FindSubmatch(page)
	if m == nil {
		return 0, errors.New("no going count on event page")
	}
	return strconv.Atoi(string(m[1]))
}

// GoingCount fetches a public event page and returns its "going" RSVP count.
func (c *Client) GoingCount(ctx context.Context, eventURL string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, eventURL, nil)
	if err != nil {
		return 0, err
	}
	page, err := c.do(req)
	if err != nil {
		return 0, err
	}
	return ParseGoingCount(page)
}
