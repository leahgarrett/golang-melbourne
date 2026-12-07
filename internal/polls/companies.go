package polls

import (
	"slices"
	"strings"
	"unicode"
)

// minMentions is how many times, across all surveys, a company must be named
// before we publish it. A company named once could point to one person.
const minMentions = 2

// QualifyingCompanies returns the display names of companies named at least
// minMentions times across every survey's "Go-friendly company" answers.
// rowsBySurvey maps a survey id to its rows, as returned by ReadCSV.
//
// Only companies listed in questions.yaml are published. That list is public,
// so a company we choose not to show (for example, one too small to keep its
// people anonymous) is simply left off it. Such companies are returned in
// skipped, for the organiser to see on their own machine; never write them out.
func (c *Config) QualifyingCompanies(rowsBySurvey map[string][]map[string]string) (qualifying map[string]bool, skipped []string) {
	counts := map[string]int{}
	for _, s := range c.Surveys {
		for _, col := range s.Columns {
			if col.Question != CompaniesQuestion {
				continue
			}
			for _, row := range rowsBySurvey[s.ID] {
				if a := normaliseCompany(row[col.Header]); a != "" {
					counts[c.companyName(a)]++
				}
			}
		}
	}

	qualifying = map[string]bool{}
	for name, n := range counts {
		if n < minMentions {
			continue
		}
		if !c.isCompany(name) {
			skipped = append(skipped, name)
			continue
		}
		qualifying[name] = true
	}
	slices.Sort(skipped)
	return qualifying, skipped
}

// companies returns the qualifying companies named in this survey, sorted.
func (c *Config) companies(rows []map[string]string, header string, qualifying map[string]bool) []string {
	var names []string
	for _, row := range rows {
		a := normaliseCompany(row[header])
		if a == "" {
			continue
		}
		if name := c.companyName(a); qualifying[name] && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	slices.SortFunc(names, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) })
	return names
}

// companyName returns the display name for a normalised answer, or the
// answer itself when no Company entry matches it.
func (c *Config) companyName(answer string) string {
	for _, co := range c.Companies {
		for _, re := range co.res {
			if re.MatchString(answer) {
				return co.Name
			}
		}
	}
	return answer
}

func (c *Config) isCompany(name string) bool {
	return slices.ContainsFunc(c.Companies, func(co Company) bool { return co.Name == name })
}

// normaliseCompany lower-cases an answer, squashes spaces and trims
// punctuation, so "SEEK :)" and "seek" count as the same answer.
func normaliseCompany(s string) string {
	s = strings.ToLower(strings.Join(strings.Fields(s), " "))
	return strings.TrimFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}
