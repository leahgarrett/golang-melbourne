package site

import (
	"embed"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/leahgarrett/golang-melbourne/internal/meetup"
)

//go:embed templates/*.html static/site.css
var files embed.FS

// Links used across the site.
const (
	MeetupURL = "https://www.meetup.com/golang-mel/"
	SlackURL  = "https://invite.slack.golangbridge.org/"
	MethodURL = RepoURL + "/blob/main/data/polls/METHOD.md"
)

// page is what every template gets: the layout's needs, plus the page's own data.
type page struct {
	Title     string // in <title>, after the site name; empty on the home page
	Nav       string // the current section, to mark in the menu
	TalksHref string // the newest talks page
	Body      any
}

var funcs = template.FuncMap{
	"longDate":  longDate,
	"shortDate": shortDate,
	"clock":     clock,
	"venue":     shortVenue,
	"repo":      func() string { return RepoURL },
	"issueForm": func(name string) string { return RepoURL + "/issues/new?template=" + name + ".yml" },
	"methodURL": func() string { return MethodURL },
	"whenArgs": func(b Breakdown, recent string) any {
		return struct {
			B      Breakdown
			Recent string
		}{b, recent}
	},
	"plural": func(n int, one, many string) string {
		if n == 1 {
			return fmt.Sprintf("%d %s", n, one)
		}
		return fmt.Sprintf("%d %s", n, many)
	},
}

// Build writes the whole site into out: HTML pages, the stylesheet and the
// Go fonts. It never deletes anything in out. Meetups that started before
// now are shown as past ones, even if events.json still lists them as
// upcoming; this changes d.
func Build(d *Data, out string, now time.Time) error {
	d.settle(now)
	if err := os.MkdirAll(filepath.Join(out, "fonts"), 0o755); err != nil {
		return err
	}
	css, err := files.ReadFile("static/site.css")
	if err != nil {
		return err
	}
	assets := map[string][]byte{
		"site.css":             css,
		"fonts/Go-Regular.ttf": goregular.TTF,
		"fonts/Go-Bold.ttf":    gobold.TTF,
	}
	for name, b := range assets {
		if err := os.WriteFile(filepath.Join(out, name), b, 0o644); err != nil {
			return err
		}
	}

	talksHref := ""
	if len(d.Talks) > 0 {
		talksHref = "talks.html"
	}
	write := func(file, tmpl, title, nav string, body any) error {
		return render(filepath.Join(out, file), tmpl, page{Title: title, Nav: nav, TalksHref: talksHref, Body: body})
	}

	if err := write("index.html", "home.html", "", "home", homePage(d)); err != nil {
		return err
	}
	if err := write("meetups.html", "meetups.html", "Every meetup", "meetups", meetupsPage(d)); err != nil {
		return err
	}
	for _, ty := range d.Talks {
		html, err := renderTalks(ty.Markdown)
		if err != nil {
			return fmt.Errorf("talks/%d.md: %w", ty.Year, err)
		}
		body := talksPage{Year: ty.Year, HTML: html, Years: d.Talks}
		if err := write(talksFile(ty.Year), "talks.html", fmt.Sprintf("Talks in %d", ty.Year), "talks", body); err != nil {
			return err
		}
	}
	if len(d.Talks) > 0 {
		if err := write("talks.html", "talks-index.html", "Talks", "talks", talksIndexPage(d)); err != nil {
			return err
		}
	}
	return write("polls.html", "polls.html", "Polls", "polls", pollsPage(d))
}

func talksFile(year int) string { return fmt.Sprintf("talks-%d.html", year) }

func render(path, tmpl string, p page) error {
	t, err := template.New("").Funcs(funcs).Funcs(template.FuncMap{"talksFile": talksFile}).
		ParseFS(files, "templates/layout.html", "templates/"+tmpl)
	if err != nil {
		return err
	}
	var b strings.Builder
	if err := t.ExecuteTemplate(&b, "layout", p); err != nil {
		return fmt.Errorf("%s: %w", tmpl, err)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

type homeBody struct {
	Next   *meetup.Event
	Ribbon template.HTML
	Count  int
	Since  string
}

func homePage(d *Data) homeBody {
	var next *meetup.Event
	if len(d.Events.Upcoming) > 0 {
		next = &d.Events.Upcoming[0]
	}
	h := homeBody{Next: next, Ribbon: Ribbon(d.Events.Past, next), Count: len(d.Events.Past)}
	if n := len(d.Events.Past); n > 0 {
		h.Since = d.Events.Past[n-1].Start.Format("January 2006")
	}
	return h
}

type yearOfMeetups struct {
	Year     int
	Events   []meetup.Event // newest first
	HasTalks bool
}

type meetupsBody struct {
	Ribbon template.HTML
	When   WhenWeMeet
	Years  []yearOfMeetups
}

func meetupsPage(d *Data) meetupsBody {
	talks := map[int]bool{}
	for _, ty := range d.Talks {
		talks[ty.Year] = true
	}
	var next *meetup.Event
	if len(d.Events.Upcoming) > 0 {
		next = &d.Events.Upcoming[0]
	}
	body := meetupsBody{Ribbon: Ribbon(d.Events.Past, next), When: whenWeMeet(d.Events.Past)}
	for _, e := range d.Events.Past { // newest first, so years come out newest first
		y := e.Start.Year()
		if n := len(body.Years); n == 0 || body.Years[n-1].Year != y {
			body.Years = append(body.Years, yearOfMeetups{Year: y, HasTalks: talks[y]})
		}
		last := &body.Years[len(body.Years)-1]
		last.Events = append(last.Events, e)
	}
	return body
}

type talksPage struct {
	Year  int
	HTML  template.HTML
	Years []TalkYear
}

type talksIndex struct {
	Since  int
	Topics TopicTable
	Years  []talkCount
}

type talkCount struct{ Year, Count int }

func talksIndexPage(d *Data) talksIndex {
	body := talksIndex{Topics: topicTable(d.Talks)}
	for _, ty := range d.Talks { // newest first
		body.Years = append(body.Years, talkCount{Year: ty.Year, Count: len(talkTitles(ty.Markdown))})
		body.Since = ty.Year
	}
	return body
}
