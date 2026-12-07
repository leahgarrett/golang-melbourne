// Package polls turns survey exports (CSV) into the public poll summaries in
// data/polls: a percentage (or, for small surveys, a word) per answer. It
// never writes counts, free text or anything about an individual response.
package polls

import (
	"bytes"
	"fmt"
	"os"
	"regexp"
	"slices"

	"go.yaml.in/yaml/v3"
)

// CompaniesQuestion is the reserved question id for "Who is this Go-friendly
// company?" columns. Those answers become a list of names, not percentages.
const CompaniesQuestion = "companies"

// Config is data/polls/questions.yaml: the questions we publish, and where
// each survey asked them.
type Config struct {
	Questions []Question `yaml:"questions"`
	Surveys   []Survey   `yaml:"surveys"`
	Companies []Company  `yaml:"companies"`
}

// Question is one published question, shared by every survey that asked it,
// so the same question can be compared across years.
type Question struct {
	ID      string   `yaml:"id"`
	Text    string   `yaml:"text"`
	Multi   bool     `yaml:"multi"`   // "select all that apply"
	Options []string `yaml:"options"` // the answers we publish, in display order
	Rules   []Rule   `yaml:"rules"`   // other wordings, mapped onto an option
	Other   string   `yaml:"other"`   // bucket for any other answer; empty means an unknown answer is an error
}

// Rule maps any answer matching Match (a case-insensitive regular
// expression) onto Answer.
type Rule struct {
	Match  string `yaml:"match"`
	Answer string `yaml:"answer"`
	re     *regexp.Regexp
}

// Survey is one CSV export.
type Survey struct {
	ID      string   `yaml:"id"`    // e.g. 2016-02; also the output file name
	Title   string   `yaml:"title"` // shown on the site
	File    string   `yaml:"file"`  // CSV file name in the folder passed with -csv
	Style   string   `yaml:"style"` // "percent" (default) or "words" for very small surveys
	Columns []Column `yaml:"columns"`
}

// Column links one CSV column, by its exact header, to a published question.
type Column struct {
	Question string `yaml:"question"`
	Header   string `yaml:"header"`
}

// Company gives a company its display name and the answers that mean it.
// Only companies named at least twice across all surveys are published, and
// each of those must have an entry here.
type Company struct {
	Name string `yaml:"name"`
	// Case-insensitive regular expressions. They are matched against the
	// normalised answer (lower-cased, spaces squashed, outer punctuation
	// trimmed), not the raw text from the CSV.
	Match []string `yaml:"match"`
	res   []*regexp.Regexp
}

// Load reads and checks a questions file.
func Load(path string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c Config
	// KnownFields makes a misspelt key (say "stlye:") an error instead of
	// being silently ignored.
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := c.prepare(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &c, nil
}

var surveyID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// prepare compiles the regular expressions and catches mistakes early.
func (c *Config) prepare() error {
	known := map[string]bool{}
	for i := range c.Questions {
		q := &c.Questions[i]
		if q.ID == "" || q.ID == CompaniesQuestion || known[q.ID] {
			return fmt.Errorf("question id %q is empty, reserved or repeated", q.ID)
		}
		known[q.ID] = true
		if len(q.Options) == 0 {
			return fmt.Errorf("question %s has no options", q.ID)
		}
		if q.Other != "" && slices.Contains(q.Options, q.Other) {
			return fmt.Errorf("question %s: other %q is also an option", q.ID, q.Other)
		}
		for j := range q.Rules {
			r := &q.Rules[j]
			re, err := regexp.Compile("(?i)" + r.Match)
			if err != nil {
				return fmt.Errorf("question %s: %w", q.ID, err)
			}
			r.re = re
			// An empty answer would equal an empty Other, so check it first.
			if r.Answer == "" || (!slices.Contains(q.Options, r.Answer) && r.Answer != q.Other) {
				return fmt.Errorf("question %s: rule %q maps to %q, which is not an option", q.ID, r.Match, r.Answer)
			}
		}
	}

	ids := map[string]bool{}
	for i := range c.Surveys {
		s := &c.Surveys[i]
		if s.ID == "" || ids[s.ID] {
			return fmt.Errorf("survey id %q is empty or repeated", s.ID)
		}
		ids[s.ID] = true
		// The id becomes a file name (<id>.json), so keep it to plain characters:
		// something like "../README" must not be able to escape the output folder.
		if !surveyID.MatchString(s.ID) {
			return fmt.Errorf("survey id %q must be lower-case letters, digits and dashes", s.ID)
		}
		if s.File == "" {
			return fmt.Errorf("survey %s: file is empty", s.ID)
		}
		if s.Style == "" {
			s.Style = "percent"
		}
		if s.Style != "percent" && s.Style != "words" {
			return fmt.Errorf("survey %s: style must be percent or words, not %q", s.ID, s.Style)
		}
		for _, col := range s.Columns {
			if col.Header == "" {
				return fmt.Errorf("survey %s: a column has an empty header", s.ID)
			}
			if col.Question != CompaniesQuestion && !known[col.Question] {
				return fmt.Errorf("survey %s: unknown question %q", s.ID, col.Question)
			}
		}
	}

	for i := range c.Companies {
		co := &c.Companies[i]
		for _, m := range co.Match {
			re, err := regexp.Compile("(?i)" + m)
			if err != nil {
				return fmt.Errorf("company %s: %w", co.Name, err)
			}
			co.res = append(co.res, re)
		}
	}
	return nil
}

func (c *Config) question(id string) *Question {
	for i := range c.Questions {
		if c.Questions[i].ID == id {
			return &c.Questions[i]
		}
	}
	return nil
}

// Headers lists the CSV columns this survey publishes. No other column is read.
func (s Survey) Headers() []string {
	hs := make([]string, len(s.Columns))
	for i, col := range s.Columns {
		hs[i] = col.Header
	}
	return hs
}
