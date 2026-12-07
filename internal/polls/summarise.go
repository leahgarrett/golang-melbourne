package polls

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
)

// Result is one survey's public summary, written to data/polls/<id>.json.
type Result struct {
	ID        string           `json:"id"`
	Title     string           `json:"title"`
	Style     string           `json:"style"`
	Questions []QuestionResult `json:"questions"`
	Companies []string         `json:"companies,omitempty"`
}

// QuestionResult is one question's answers.
type QuestionResult struct {
	ID      string         `json:"id"`
	Text    string         `json:"text"`
	Multi   bool           `json:"multi"`
	Answers []AnswerResult `json:"answers"`
}

// AnswerResult has a Percent (style "percent") or a Share (style "words").
// It never has a count.
type AnswerResult struct {
	Answer  string `json:"answer"`
	Percent *int   `json:"percent,omitempty"`
	Share   string `json:"share,omitempty"`
}

// Summarise turns one survey's responses into its public Result.
// qualifying comes from Config.QualifyingCompanies.
func Summarise(cfg *Config, s Survey, rows []map[string]string, qualifying map[string]bool) (Result, error) {
	res := Result{ID: s.ID, Title: s.Title, Style: s.Style}
	for _, col := range s.Columns {
		if col.Question == CompaniesQuestion {
			res.Companies = cfg.companies(rows, col.Header, qualifying)
			continue
		}
		q := cfg.question(col.Question)
		qr, err := summariseQuestion(q, s.Style, rows, col.Header)
		if err != nil {
			return Result{}, fmt.Errorf("survey %s, question %s: %w", s.ID, q.ID, err)
		}
		res.Questions = append(res.Questions, qr)
	}
	return res, nil
}

// summariseQuestion works out each option's share of the people who answered
// this question. For "select all that apply", shares can add up to more than 100.
func summariseQuestion(q *Question, style string, rows []map[string]string, header string) (QuestionResult, error) {
	counts := map[string]int{}
	answered := 0
	for _, row := range rows {
		raw := row[header]
		if raw == "" {
			continue
		}
		answered++
		labels, err := q.classify(raw)
		if err != nil {
			return QuestionResult{}, err
		}
		for _, l := range labels {
			counts[l]++
		}
	}
	if answered == 0 {
		return QuestionResult{}, errors.New("nobody answered")
	}

	labels := slices.Clone(q.Options)
	if q.Other != "" && counts[q.Other] > 0 {
		labels = append(labels, q.Other)
	}
	qr := QuestionResult{ID: q.ID, Text: q.Text, Multi: q.Multi}
	for _, l := range labels {
		a := AnswerResult{Answer: l}
		if style == "words" {
			a.Share = Share(counts[l], answered)
		} else {
			p := int(math.Round(100 * float64(counts[l]) / float64(answered)))
			a.Percent = &p
		}
		qr.Answers = append(qr.Answers, a)
	}
	return qr, nil
}

// classify maps one response onto option labels. Google Forms joins
// "select all" answers with ", ", but some options contain ", " themselves
// (e.g. "Cloud-native development with Go (e.g., Docker, Kubernetes)"), so
// whole options are matched first, longest first, and only the leftovers are
// split on commas. An option only counts when it is a whole item (between
// ", " separators), so free text that merely contains an option's words
// ("More Technical talks please") is not mistaken for that option.
func (q *Question) classify(raw string) ([]string, error) {
	if !q.Multi {
		l, err := q.label(raw)
		if err != nil {
			return nil, err
		}
		return []string{l}, nil
	}

	var out []string
	// Pad with separators so the first and last items look like the others.
	rest := ", " + raw + ", "
	byLength := slices.Clone(q.Options)
	slices.SortFunc(byLength, func(a, b string) int { return len(b) - len(a) })
	for _, opt := range byLength {
		if i := strings.Index(rest, ", "+opt+", "); i >= 0 {
			out = append(out, opt)
			// Cut the option out but keep one separator between its neighbours.
			rest = rest[:i] + ", " + rest[i+len(opt)+4:]
		}
	}
	for _, part := range strings.Split(rest, ", ") {
		part = strings.Trim(part, " ,")
		if part == "" {
			continue
		}
		l, err := q.label(part)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(out, l) {
			out = append(out, l)
		}
	}
	return out, nil
}

// label maps one answer onto an option: an exact option, else the first
// matching rule, else the Other bucket. Anything else is an error, so a new
// wording is never published by accident.
func (q *Question) label(answer string) (string, error) {
	if slices.Contains(q.Options, answer) {
		return answer, nil
	}
	for _, r := range q.Rules {
		if r.re.MatchString(answer) {
			return r.Answer, nil
		}
	}
	if q.Other != "" {
		return q.Other, nil
	}
	return "", fmt.Errorf("answer %q matches no option or rule: add a rule to questions.yaml", answer)
}

// Share describes k out of n in words, for surveys too small for percentages.
// n must be greater than 0; callers only ask about questions somebody answered.
func Share(k, n int) string {
	f := float64(k) / float64(n)
	switch {
	case k == 0:
		return "none"
	case k == n:
		return "everyone"
	case f >= 0.6:
		return "most"
	case f >= 0.4:
		return "about half"
	case f >= 0.15:
		return "some"
	default:
		return "a few"
	}
}
