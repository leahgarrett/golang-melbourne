package site

import (
	"strings"

	"github.com/leahgarrett/golang-melbourne/internal/polls"
)

type pollsBody struct {
	Work, Levels, Experience *YearSteps // questions asked in several polls
	Companies                []CompanyYear
	Topics                   []Bar
	Activities               []Bar
	TopicsFrom               string // which poll the topics come from
	ActivitiesFrom           string // which poll the activities come from
	Words                    []WordsQuestion
	WordsFrom                string
}

func pollsPage(d *Data) pollsBody {
	var b pollsBody
	steps := func(id string, order []string, highlight, headline string) *YearSteps {
		if s, ok := yearSteps(d.Polls, id, order, highlight, headline); ok {
			return &s
		}
		return nil
	}
	b.Work = steps("go-at-work", nil, "Yes, currently", "In %d, %d%% of us used Go at work. By %d, it was %d%%.")
	b.Levels = steps("content-level", levelOrder, "Introductory", "In %d, %d%% of us wanted introductory talks. By %d, it was %d%%.")
	b.Experience = steps("experience", []string{"Beginner", "Intermediate", "Advanced"}, "Beginner", "In %d, %d%% of us called ourselves Go beginners. In %d, it was %d%%.")
	b.Companies = newCompanies(d.Polls)
	var from polls.Result
	b.Topics, from = latestBars(d.Polls, "topics")
	b.TopicsFrom = from.Title
	b.Activities, from = latestBars(d.Polls, "activities")
	b.ActivitiesFrom = from.Title
	if r, qs, ok := wordsPoll(d.Polls); ok {
		b.Words, b.WordsFrom = qs, r.Title
	}
	return b
}

// joinAnd joins words as English does: "a, b and c".
func joinAnd(s []string) string {
	if len(s) <= 1 {
		return strings.Join(s, "")
	}
	return strings.Join(s[:len(s)-1], ", ") + " and " + s[len(s)-1]
}
