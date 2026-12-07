package polls

import (
	"slices"
	"strings"
	"testing"
)

func summariseTest(t *testing.T, cfg *Config, csv string) (Result, error) {
	t.Helper()
	s := cfg.Surveys[0]
	rows, err := ReadCSV(writeFile(t, t.TempDir(), "poll.csv", csv), s.Headers())
	if err != nil {
		t.Fatal(err)
	}
	qualifying, _ := cfg.QualifyingCompanies(map[string][]map[string]string{s.ID: rows})
	return Summarise(cfg, s, rows, qualifying)
}

func percents(q QuestionResult) map[string]int {
	m := map[string]int{}
	for _, a := range q.Answers {
		m[a.Answer] = *a.Percent
	}
	return m
}

func TestSummarisePercentagesRulesAndMultiSelect(t *testing.T) {
	res, err := summariseTest(t, loadTest(t, testConfig), testCSV)
	if err != nil {
		t.Fatal(err)
	}

	work := percents(res.Questions[0])
	if work["Yes, currently"] != 67 || work["No"] != 33 {
		t.Errorf("go-at-work = %v, want Yes 67, No 33 (\"No :(\" mapped by rule)", work)
	}

	// Two people answered activities; the third left it blank.
	acts := percents(res.Questions[1])
	want := map[string]int{"Technical talks": 100, "Lightning talks (short, 5-minute presentations)": 50, "Something else": 50}
	for k, v := range want {
		if acts[k] != v {
			t.Errorf("activities[%q] = %d, want %d (all: %v)", k, acts[k], v, acts)
		}
	}
	if !res.Questions[1].Multi {
		t.Error("activities should be marked multi")
	}
}

func TestUnknownAnswerIsAnError(t *testing.T) {
	csv := strings.Replace(testCSV, "No :(", "Not yet", 1)
	_, err := summariseTest(t, loadTest(t, testConfig), csv)
	if err == nil || !strings.Contains(err.Error(), "matches no option or rule") {
		t.Fatalf("err = %v, want an unknown answer error", err)
	}
}

func TestWordsStyleHasNoPercentages(t *testing.T) {
	cfg := loadTest(t, strings.Replace(testConfig, "file: poll.csv", "file: poll.csv\n    style: words", 1))
	res, err := summariseTest(t, cfg, testCSV)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range res.Questions {
		for _, a := range q.Answers {
			if a.Percent != nil || a.Share == "" {
				t.Errorf("%s / %s: percent %v, share %q; want words only", q.ID, a.Answer, a.Percent, a.Share)
			}
		}
	}
}

func TestShare(t *testing.T) {
	cases := []struct {
		k, n int
		want string
	}{
		{0, 8, "none"}, {1, 8, "a few"}, {2, 8, "some"}, {3, 8, "some"},
		{4, 8, "about half"}, {5, 8, "most"}, {7, 8, "most"}, {8, 8, "everyone"},
		// Boundaries: 0.15, 0.4 and 0.6 belong to the higher word.
		{3, 20, "some"}, {2, 5, "about half"}, {3, 5, "most"},
	}
	for _, c := range cases {
		if got := Share(c.k, c.n); got != c.want {
			t.Errorf("Share(%d, %d) = %q, want %q", c.k, c.n, got, c.want)
		}
	}
}

func TestCompaniesNeedTwoMentionsAndADisplayName(t *testing.T) {
	res, err := summariseTest(t, loadTest(t, testConfig), testCSV)
	if err != nil {
		t.Fatal(err)
	}
	// "ANZ" and "anzx" merge to ANZ (2 mentions); "Tiny Startup" (1) stays private.
	if len(res.Companies) != 1 || res.Companies[0] != "ANZ" {
		t.Errorf("companies = %v, want [ANZ]", res.Companies)
	}

	// Named twice but not listed in questions.yaml: skipped, never published.
	cfg := loadTest(t, testConfig)
	twice := testCSV + "1/1/2018,SECRET-NAME-4,No,,tiny startup :)\n"
	rows, err := ReadCSV(writeFile(t, t.TempDir(), "poll.csv", twice), cfg.Surveys[0].Headers())
	if err != nil {
		t.Fatal(err)
	}
	qualifying, skipped := cfg.QualifyingCompanies(map[string][]map[string]string{"2018-07": rows})
	if qualifying["tiny startup"] || len(skipped) != 1 || skipped[0] != "tiny startup" {
		t.Errorf("qualifying = %v, skipped = %v; want tiny startup skipped", qualifying, skipped)
	}
	res, err = Summarise(cfg, cfg.Surveys[0], rows, qualifying)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.Join(res.Companies, ","), "tiny") {
		t.Errorf("companies = %v, want tiny startup left out", res.Companies)
	}
}

func TestCompaniesCountAcrossSurveys(t *testing.T) {
	cfg := loadTest(t, `
companies:
  - { name: Zendesk, match: ['^zendesk$'] }
surveys:
  - id: 2017-05
    title: May 2017 poll
    file: a.csv
    columns:
      - { question: companies, header: "Company" }
  - id: 2018-07
    title: July 2018 poll
    file: b.csv
    columns:
      - { question: companies, header: "Company" }
`)
	// Zendesk is named once in each survey: twice in total, so it is published in both.
	rows := map[string][]map[string]string{
		"2017-05": {{"Company": "Zendesk"}, {"Company": "Solo Shop"}},
		"2018-07": {{"Company": "zendesk"}},
	}
	qualifying, skipped := cfg.QualifyingCompanies(rows)
	if len(skipped) != 0 {
		t.Errorf("skipped = %v, want none", skipped)
	}
	if !qualifying["Zendesk"] || len(qualifying) != 1 {
		t.Fatalf("qualifying = %v, want only Zendesk", qualifying)
	}
	for _, s := range cfg.Surveys {
		res, err := Summarise(cfg, s, rows[s.ID], qualifying)
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Companies) != 1 || res.Companies[0] != "Zendesk" {
			t.Errorf("%s companies = %v, want [Zendesk]", s.ID, res.Companies)
		}
	}
}

// Free text that merely contains an option's words must not count as that option.
func TestClassifyMatchesWholeItemsOnly(t *testing.T) {
	q := loadTest(t, testConfig).question("activities")
	cases := []struct {
		raw  string
		want []string
	}{
		{"More Technical talks please", []string{"Something else"}},
		{
			"Technical talks, Lightning talks (short, 5-minute presentations)",
			[]string{"Lightning talks (short, 5-minute presentations)", "Technical talks"},
		},
	}
	for _, c := range cases {
		got, err := q.classify(c.raw)
		if err != nil {
			t.Fatal(err)
		}
		slices.Sort(got)
		slices.Sort(c.want)
		if !slices.Equal(got, c.want) {
			t.Errorf("classify(%q) = %q, want %q", c.raw, got, c.want)
		}
	}
}
