package site

import (
	"reflect"
	"testing"

	"github.com/leahgarrett/golang-melbourne/internal/polls"
)

func pct(n int) *int { return &n }

func testPolls() []polls.Result {
	work := func(p int) polls.QuestionResult {
		return polls.QuestionResult{ID: "go-at-work", Answers: []polls.AnswerResult{
			{Answer: "Yes, currently", Percent: pct(p)}, {Answer: "No", Percent: pct(100 - p)},
		}}
	}
	return []polls.Result{
		{ID: "2016-02", Style: "percent", Questions: []polls.QuestionResult{work(20)}},
		{ID: "2017-05", Style: "percent", Questions: []polls.QuestionResult{work(40),
			{ID: "content-level", Answers: []polls.AnswerResult{
				{Answer: "Introductory", Percent: pct(30)}, {Answer: "Advanced", Percent: pct(50)},
				{Answer: "A mix", Percent: pct(10)}, {Answer: "Something else", Percent: pct(10)},
			}}},
			Companies: []string{"LIFX", "Zendesk"}},
		{ID: "2018-07", Style: "percent", Questions: []polls.QuestionResult{work(55)}, Companies: []string{"SEEK", "Zendesk"}},
		{ID: "2024-12", Title: "December 2024 survey", Style: "percent", Questions: []polls.QuestionResult{
			{ID: "topics", Multi: true, Answers: []polls.AnswerResult{
				{Answer: "Something else", Percent: pct(90)}, {Answer: "Testing", Percent: pct(40)}, {Answer: "Concurrency", Percent: pct(80)},
			}}}},
		{ID: "2026-11", Title: "November 2026 survey", Style: "words", Questions: []polls.QuestionResult{
			{ID: "go-at-work", Text: "Are you using Go at work?", Answers: []polls.AnswerResult{
				{Answer: "No", Share: "a few"}, {Answer: "Yes, previously", Share: "none"}, {Answer: "Yes, currently", Share: "most"},
			}}}},
	}
}

func TestGoAtWorkSkipsWordsPolls(t *testing.T) {
	got := goAtWork(testPolls())
	want := []Point{{2016, 20}, {2017, 40}, {2018, 55}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("goAtWork = %v, want %v", got, want)
	}
}

func TestNewCompaniesGrowOverTime(t *testing.T) {
	got := newCompanies(testPolls())
	want := []CompanyYear{{2017, []string{"LIFX", "Zendesk"}}, {2018, []string{"SEEK"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("newCompanies = %v, want %v", got, want)
	}
}

func TestLatestBarsBiggestFirstSomethingElseLast(t *testing.T) {
	got, from := latestBars(testPolls(), "topics")
	want := []Bar{{"Concurrency", 80}, {"Testing", 40}, {"Something else", 90}}
	if !reflect.DeepEqual(got, want) || from.ID != "2024-12" {
		t.Errorf("latestBars = %v from %s, want %v from 2024-12", got, from.ID, want)
	}
	if bars, _ := latestBars(testPolls(), "missing"); bars != nil {
		t.Errorf("latestBars(missing) = %v, want nil", bars)
	}
}

func TestContentLevelsInOrder(t *testing.T) {
	got := contentLevels(testPolls())
	want := []LevelRow{{2017, []Bar{{"Introductory", 30}, {"A mix", 10}, {"Advanced", 50}, {"Something else", 10}}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("contentLevels = %v, want %v", got, want)
	}
}

func TestWordsPollBiggestShareFirstWithoutNone(t *testing.T) {
	r, qs, ok := wordsPoll(testPolls())
	if !ok || r.ID != "2026-11" {
		t.Fatalf("wordsPoll found %q, %v", r.ID, ok)
	}
	want := []Phrase{{"most", "Yes, currently"}, {"a few", "No"}}
	if len(qs) != 1 || !reflect.DeepEqual(qs[0].Answers, want) {
		t.Errorf("answers = %v, want %v", qs, want)
	}
}
