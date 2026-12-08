package site

import (
	"slices"
	"strconv"

	"github.com/leahgarrett/golang-melbourne/internal/polls"
)

// Bar is one answer with its percentage.
type Bar struct {
	Label   string
	Percent int
}

// CompanyYear lists the companies that first appeared in a year's poll.
type CompanyYear struct {
	Year int
	New  []string
}

// Phrase is one answer from a small poll, published as a word ("most").
type Phrase struct {
	Share  string
	Answer string
}

// WordsQuestion is a question from a small poll, with its answers as words.
type WordsQuestion struct {
	Text    string
	Answers []Phrase
}

func pollYear(r polls.Result) int {
	y, _ := strconv.Atoi(r.ID[:4])
	return y
}

func find(r polls.Result, id string) (polls.QuestionResult, bool) {
	for _, q := range r.Questions {
		if q.ID == id {
			return q, true
		}
	}
	return polls.QuestionResult{}, false
}

func percent(a polls.AnswerResult) int {
	if a.Percent == nil {
		return 0
	}
	return *a.Percent
}

// newCompanies returns, poll by poll, the companies not named in an earlier poll,
// so the list grows over time. Polls that add nobody are left out.
func newCompanies(ps []polls.Result) []CompanyYear {
	seen := map[string]bool{}
	var out []CompanyYear
	for _, r := range ps {
		var fresh []string
		for _, c := range r.Companies {
			if !seen[c] {
				seen[c] = true
				fresh = append(fresh, c)
			}
		}
		if len(fresh) > 0 {
			out = append(out, CompanyYear{Year: pollYear(r), New: fresh})
		}
	}
	return out
}

// latestBars returns the answers to question id from the most recent
// percentage poll that asked it, biggest first, with "Something else" last.
func latestBars(ps []polls.Result, id string) (bars []Bar, from polls.Result) {
	for i := len(ps) - 1; i >= 0; i-- {
		q, ok := find(ps[i], id)
		if !ok || ps[i].Style != "percent" {
			continue
		}
		for _, a := range q.Answers {
			bars = append(bars, Bar{Label: a.Answer, Percent: percent(a)})
		}
		slices.SortStableFunc(bars, func(a, b Bar) int {
			if (a.Label == "Something else") != (b.Label == "Something else") {
				if a.Label == "Something else" {
					return 1
				}
				return -1
			}
			return b.Percent - a.Percent
		})
		return bars, ps[i]
	}
	return nil, polls.Result{}
}

// levelOrder is the order content-level answers are shown in. Anything not
// listed (index -1) would sort first, so the summariser's fixed options matter.
var levelOrder = []string{"Introductory", "A mix", "Advanced", "Something else"}

// shareOrder ranks the words a small poll uses, largest first.
var shareOrder = []string{"everyone", "most", "about half", "some", "a few", "none"}

// wordsPoll returns the most recent poll published in words, biggest share first.
func wordsPoll(ps []polls.Result) (r polls.Result, qs []WordsQuestion, ok bool) {
	for i := len(ps) - 1; i >= 0; i-- {
		if ps[i].Style != "words" {
			continue
		}
		for _, q := range ps[i].Questions {
			wq := WordsQuestion{Text: q.Text}
			for _, a := range q.Answers {
				if a.Share == "none" {
					continue
				}
				wq.Answers = append(wq.Answers, Phrase{Share: a.Share, Answer: a.Answer})
			}
			slices.SortStableFunc(wq.Answers, func(a, b Phrase) int {
				return slices.Index(shareOrder, a.Share) - slices.Index(shareOrder, b.Share)
			})
			qs = append(qs, wq)
		}
		return ps[i], qs, true
	}
	return polls.Result{}, nil, false
}
