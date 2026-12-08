package site

import (
	"reflect"
	"testing"

	"github.com/leahgarrett/golang-melbourne/internal/polls"
)

func TestYearSteps(t *testing.T) {
	q := func(names []string, pcts ...int) []polls.QuestionResult {
		var as []polls.AnswerResult
		for i, p := range pcts {
			as = append(as, polls.AnswerResult{Answer: names[i], Percent: &p})
		}
		return []polls.QuestionResult{{ID: "level", Text: "Which level?", Answers: as}}
	}
	listed := []string{"Advanced", "Introductory", "Something else"}
	ps := []polls.Result{
		{ID: "2017-05", Style: "percent", Questions: q(listed, 50, 30, 20)},
		{ID: "2018-07", Style: "percent", Questions: q(listed, 60, 20, 20)},
		{ID: "2023-07", Style: "percent", Questions: q(listed, 70, 10)}, // "Something else" not offered
		{ID: "2026-11", Style: "words", Questions: q(listed, 1, 1, 1)},  // words polls are left out
	}
	s, ok := yearSteps(ps, "level", []string{"Introductory", "Advanced"}, "Introductory", "%d: %d%%, %d: %d%%")
	if !ok {
		t.Fatal("want ok")
	}
	if want := []string{"Introductory", "Advanced", "Something else"}; !reflect.DeepEqual(s.Labels, want) {
		t.Errorf("labels = %v, want %v", s.Labels, want)
	}
	if got := s.Years[2]; got.Year != 2023 || !got.Gap || !reflect.DeepEqual(got.Percents, []int{10, 70, 0}) {
		t.Errorf("2023 = %+v", got)
	}
	if s.Years[1].Gap || s.Years[0].Data() != "30,50,20" || s.Latest() != 2023 || s.Joined() != "2017, 2018 and 2023" {
		t.Errorf("steps = %+v", s)
	}
	if s.Headline != "2017: 30%, 2023: 10%" || s.Question != "Which level?" {
		t.Errorf("headline %q, question %q", s.Headline, s.Question)
	}
	if r := s.Rows(); r[0] != (StepRow{"Introductory", 10, true}) || r[1].Highlight {
		t.Errorf("rows = %+v", r)
	}
	if _, ok := yearSteps(ps[:1], "level", nil, "", ""); ok {
		t.Error("one poll is nothing to step through")
	}
}

func TestYearStepsLaterAnswersAndMissingHighlight(t *testing.T) {
	q := func(names []string, pcts ...int) []polls.QuestionResult {
		var as []polls.AnswerResult
		for i, p := range pcts {
			as = append(as, polls.AnswerResult{Answer: names[i], Percent: &p})
		}
		return []polls.QuestionResult{{ID: "work", Text: "At work?", Answers: as}}
	}
	ps := []polls.Result{
		{ID: "2024-01", Style: "percent", Questions: q([]string{"Yes", "No"}, 40, 60)},
		{ID: "2025-01", Style: "percent", Questions: q([]string{"Yes", "Part-time", "No"}, 50, 15, 35)},
	}
	s, ok := yearSteps(ps, "work", nil, "Always", "%d %d %d %d")
	if !ok {
		t.Fatal("want ok")
	}
	if want := []string{"Yes", "No", "Part-time"}; !reflect.DeepEqual(s.Labels, want) {
		t.Errorf("labels = %v, want %v (an answer added later is kept)", s.Labels, want)
	}
	if !reflect.DeepEqual(s.Years[0].Percents, []int{40, 60, 0}) || !reflect.DeepEqual(s.Years[1].Percents, []int{50, 35, 15}) {
		t.Errorf("years = %+v", s.Years)
	}
	if s.Headline != "At work?" {
		t.Errorf("without the highlighted answer the headline should be the question, got %q", s.Headline)
	}
	if s.Years[0].Latest || !s.Years[1].Latest {
		t.Errorf("only the last year is the latest: %+v", s.Years)
	}
}
