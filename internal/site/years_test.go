package site

import (
	"reflect"
	"testing"

	"github.com/leahgarrett/golang-melbourne/internal/polls"
)

func TestYearSteps(t *testing.T) {
	q := func(pcts ...int) []polls.QuestionResult {
		names := []string{"Yes, currently", "Yes, previously", "No, but planning to", "No"}
		var as []polls.AnswerResult
		for i, p := range pcts {
			p := p
			as = append(as, polls.AnswerResult{Answer: names[i], Percent: &p})
		}
		return []polls.QuestionResult{{ID: "go-at-work", Answers: as}}
	}
	ps := []polls.Result{
		{ID: "2016-02", Style: "percent", Questions: q(22, 17, 22, 39)},
		{ID: "2017-05", Style: "percent", Questions: q(42, 11, 16, 32)},
		{ID: "2023-07", Style: "percent", Questions: q(72, 3, 21)}, // "No" not offered
		{ID: "2026-11", Style: "words", Questions: q(1, 1, 1, 1)},  // words polls are left out
	}
	s, ok := yearSteps(ps, "go-at-work")
	if !ok {
		t.Fatal("want ok")
	}
	if got := s.Years[2]; got.Year != 2023 || !got.Gap || !reflect.DeepEqual(got.Percents, []int{72, 3, 21, 0}) {
		t.Errorf("2023 = %+v", got)
	}
	if s.Years[1].Gap || s.Years[0].Data() != "22,17,22,39" || s.Latest() != 2023 {
		t.Errorf("steps = %+v", s)
	}
	if r := s.Rows()[0]; r != (StepRow{Label: "Yes, currently", Percent: 72, Was: 42, HasWas: true}) {
		t.Errorf("first row = %+v", r)
	}
	if _, ok := yearSteps(ps[:1], "go-at-work"); ok {
		t.Error("one poll is nothing to step through")
	}
}
