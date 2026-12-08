package site

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/leahgarrett/golang-melbourne/internal/polls"
)

// YearSteps is one question asked in several polls, ready to step through
// year by year: the page shows the latest year, and each year button carries
// its own percentages so a small script can move the bars between years.
type YearSteps struct {
	ID        string     // the question's id, used for element ids
	Question  string     // the question as the poll asked it
	Headline  string     // one sentence: how the highlighted answer changed
	Labels    []string   // the answers, in display order
	Highlight string     // the answer drawn in Gopher Blue
	Years     []StepYear // oldest first
}

// StepYear is one poll's answers, in YearSteps.Labels order.
type StepYear struct {
	Year     int
	Percents []int
	Gap      bool // years were skipped before this one
}

// Data is the percentages as the year button's data-p attribute: "22,17,22,39".
func (y StepYear) Data() string {
	s := make([]string, len(y.Percents))
	for i, p := range y.Percents {
		s[i] = strconv.Itoa(p)
	}
	return strings.Join(s, ",")
}

// StepRow is one answer as the page first shows it, in the latest year.
type StepRow struct {
	Label     string
	Percent   int
	Highlight bool
}

// Rows is the latest year, ready to draw.
func (s YearSteps) Rows() []StepRow {
	last := s.Years[len(s.Years)-1]
	rows := make([]StepRow, len(s.Labels))
	for i, l := range s.Labels {
		rows[i] = StepRow{Label: l, Percent: last.Percents[i], Highlight: l == s.Highlight}
	}
	return rows
}

// Latest is the year the page shows first.
func (s YearSteps) Latest() int { return s.Years[len(s.Years)-1].Year }

// Joined lists the poll years in words: "2016, 2017 and 2018".
func (s YearSteps) Joined() string {
	ys := make([]string, len(s.Years))
	for i, y := range s.Years {
		ys[i] = strconv.Itoa(y.Year)
	}
	return joinAnd(ys)
}

// yearSteps collects question id from every "percent" style poll. Answers are
// shown in order (any not in it come after, as the first poll listed them);
// an answer a poll didn't offer counts as 0%. headline is a Sprintf format
// given the first year, its highlighted percent, the last year and its
// percent. It returns false if fewer than two polls asked: there is nothing
// to step through.
func yearSteps(ps []polls.Result, id string, order []string, highlight, headline string) (YearSteps, bool) {
	s := YearSteps{ID: id, Highlight: highlight}
	for _, r := range ps {
		q, ok := find(r, id)
		if !ok || r.Style != "percent" {
			continue
		}
		if s.Labels == nil {
			s.Question = q.Text
			for _, a := range q.Answers {
				s.Labels = append(s.Labels, a.Answer)
			}
			rank := func(l string) int {
				if i := slices.Index(order, l); i >= 0 {
					return i
				}
				return len(order)
			}
			slices.SortStableFunc(s.Labels, func(a, b string) int { return rank(a) - rank(b) })
		}
		y := StepYear{Year: pollYear(r), Percents: make([]int, len(s.Labels))}
		for _, a := range q.Answers {
			if i := slices.Index(s.Labels, a.Answer); i >= 0 {
				y.Percents[i] = percent(a)
			}
		}
		if n := len(s.Years); n > 0 && y.Year-s.Years[n-1].Year > 1 {
			y.Gap = true
		}
		s.Years = append(s.Years, y)
	}
	if len(s.Years) < 2 {
		return YearSteps{}, false
	}
	if h := slices.Index(s.Labels, highlight); h >= 0 {
		first, last := s.Years[0], s.Years[len(s.Years)-1]
		s.Headline = fmt.Sprintf(headline, first.Year, first.Percents[h], last.Year, last.Percents[h])
	}
	return s, true
}
