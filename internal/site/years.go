package site

import (
	"strconv"
	"strings"

	"github.com/leahgarrett/golang-melbourne/internal/polls"
)

// YearSteps is one question asked in several polls, ready to step through
// year by year: the page shows the latest year, and each year button carries
// its own percentages so a small script can move the bars between years.
type YearSteps struct {
	Labels []string   // the answers, in the order the first poll listed them
	Years  []StepYear // oldest first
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

// StepRow is one answer as the page first shows it: the latest year, with a
// marker where the bar was in the poll before.
type StepRow struct {
	Label   string
	Percent int
	Was     int
	HasWas  bool
}

// Rows is the latest year, ready to draw.
func (s YearSteps) Rows() []StepRow {
	n := len(s.Years)
	rows := make([]StepRow, len(s.Labels))
	for i, l := range s.Labels {
		rows[i] = StepRow{Label: l, Percent: s.Years[n-1].Percents[i]}
		if n > 1 {
			rows[i].Was, rows[i].HasWas = s.Years[n-2].Percents[i], true
		}
	}
	return rows
}

// Latest is the year the page shows first.
func (s YearSteps) Latest() int { return s.Years[len(s.Years)-1].Year }

// yearSteps collects question id from every "percent" style poll. An answer
// a later poll didn't offer counts as 0%. It returns false if fewer than two
// polls asked, as there is nothing to step through.
func yearSteps(ps []polls.Result, id string) (YearSteps, bool) {
	var s YearSteps
	for _, r := range ps {
		q, ok := find(r, id)
		if !ok || r.Style != "percent" {
			continue
		}
		if s.Labels == nil {
			for _, a := range q.Answers {
				s.Labels = append(s.Labels, a.Answer)
			}
		}
		y := StepYear{Year: pollYear(r), Percents: make([]int, len(s.Labels))}
		for _, a := range q.Answers {
			for i, l := range s.Labels {
				if a.Answer == l {
					y.Percents[i] = percent(a)
				}
			}
		}
		if n := len(s.Years); n > 0 && y.Year-s.Years[n-1].Year > 1 {
			y.Gap = true
		}
		s.Years = append(s.Years, y)
	}
	return s, len(s.Years) >= 2
}
