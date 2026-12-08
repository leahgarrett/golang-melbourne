package site

import (
	"fmt"
	"html/template"
	"strings"

	"github.com/leahgarrett/golang-melbourne/internal/polls"
)

type pollsBody struct {
	Work           template.HTML
	WorkLine       string // the headline sentence
	WorkYears      string // "2016, 2017, 2018, 2023 and 2025"
	Companies      []CompanyYear
	Topics         []Bar
	Activities     []Bar
	TopicsFrom     string // which poll the topics come from
	ActivitiesFrom string // which poll the activities come from
	Levels         []LevelRow
	Words          []WordsQuestion
	WordsFrom      string
}

func pollsPage(d *Data) pollsBody {
	var b pollsBody
	pts := goAtWork(d.Polls)
	if len(pts) > 0 {
		first, last := pts[0], pts[len(pts)-1]
		b.WorkLine = fmt.Sprintf("In %d, %d%% of us used Go at work. By %d, it was %d%%.", first.Year, first.Percent, last.Year, last.Percent)
		b.Work = LineChart(pts, "Share of people using Go at work, by poll: "+describe(pts))
		years := make([]string, len(pts))
		for i, p := range pts {
			years[i] = fmt.Sprint(p.Year)
		}
		b.WorkYears = joinAnd(years)
	}
	b.Companies = newCompanies(d.Polls)
	var from polls.Result
	b.Topics, from = latestBars(d.Polls, "topics")
	b.TopicsFrom = from.Title
	b.Activities, from = latestBars(d.Polls, "activities")
	b.ActivitiesFrom = from.Title
	b.Levels = contentLevels(d.Polls)
	if r, qs, ok := wordsPoll(d.Polls); ok {
		b.Words, b.WordsFrom = qs, r.Title
	}
	return b
}

func describe(pts []Point) string {
	parts := make([]string, len(pts))
	for i, p := range pts {
		parts[i] = fmt.Sprintf("%d%% in %d", p.Percent, p.Year)
	}
	return strings.Join(parts, ", ")
}

// joinAnd joins words as English does: "a, b and c".
func joinAnd(s []string) string {
	if len(s) <= 1 {
		return strings.Join(s, "")
	}
	return strings.Join(s[:len(s)-1], ", ") + " and " + s[len(s)-1]
}

// levelClass gives each content-level answer its colour, light to dark from
// introductory to advanced, with "Something else" in grey.
func levelClass(answer string) string {
	switch answer {
	case "Introductory":
		return "level-intro"
	case "A mix":
		return "level-mix"
	case "Advanced":
		return "level-advanced"
	}
	return "level-other"
}
