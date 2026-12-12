package site

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
)

// talkLineRE matches a talk line in talks/YYYY.md, "- **Title** by Name…",
// allowing backslash-escaped characters inside the title.
var talkLineRE = regexp.MustCompile(`(?m)^- \*\*((?:\\.|[^\\*])+)\*\*`)

var mdEscapeRE = regexp.MustCompile(`\\([!-/:-@\[-` + "`" + `{-~])`)

// talkTitles returns the titles of the talks listed in a talks/YYYY.md file.
func talkTitles(md []byte) []string {
	var titles []string
	for _, m := range talkLineRE.FindAllSubmatch(md, -1) {
		titles = append(titles, mdEscapeRE.ReplaceAllString(string(m[1]), "$1"))
	}
	return titles
}

// topics sorts talks by their titles. Titles are short, so counting words
// says little; each topic lists the words that place a talk in it. A talk
// can be in more than one topic, or in none.
var topics = []struct {
	Name string
	RE   *regexp.Regexp
}{
	{"AI and LLMs", regexp.MustCompile(`(?i)\bai\b|\bllms?\b|language models?|machine learning|copilot|coding (agent|assistant)|agentic|\bmcp\b|\brag\b|langchain|vibe coding|claude`)},
	{"Testing", regexp.MustCompile(`(?i)test|mock|stub|fuzz|\bpact\b|ginkgo|\btdd\b`)},
	{"Concurrency", regexp.MustCompile(`(?i)concurren|mutex|pipelines|singleflight|goroutine`)},
	{"Microservices", regexp.MustCompile(`(?i)micro ?services?|event sourcing|choreography|\beda`)},
	{"APIs, gRPC and protobuf", regexp.MustCompile(`(?i)grpc|proto|flatbuffers|graphql|\bapis?\b|restful|swagger`)},
	{"Web and HTTP", regexp.MustCompile(`(?i)\bweb\b|web-|http|react|angular|martini|javascript|webassembly|scraping|\bquery\b|\bproxy\b|utls`)},
	{"Cloud and infrastructure", regexp.MustCompile(`(?i)kubernetes|docker|lambda|\baws|app engine|packer|flynn|paas|container|cloud|stackql|deploy|buildkite|platform engineering`)},
	{"The Go language", regexp.MustCompile(`(?i)go 1\.\d|generics|pragmas|go/types|standard library|gotchas|\bmaps\b|slices|reflection|\bcgo\b|compiling|transpiler|structur|mistakes|clean code|refactoring|dusty corners`)},
	{"Data and databases", regexp.MustCompile(`(?i)database|sql|gorm|influxdb|dgraph|json|csv|decimals|time series|binary`)},
	{"Hardware, desktop and media", regexp.MustCompile(`(?i)robot|emulation|desktop|fyne|chromecast|audio|discotheque|windows|ancient|mqtt|colours|video|cross[- ]platform`)},
	{"Security", regexp.MustCompile(`(?i)secur|nefarious|gosec|sandbox|credentials|utls`)},
	{"Observability and resilience", regexp.MustCompile(`(?i)monitor|opentelemetry|resilien|fragility|timestamps`)},
	{"Performance", regexp.MustCompile(`(?i)performance|optimis|minimal hardware|just in time|singleflight|large dataset`)},
	{"Go at work", regexp.MustCompile(`(?i)why we chose|inroads|creative agency|how teams are using|rubyist|engineer’s guide|written at|switching as a team|@ seek`)},
	{"Developer tools", regexp.MustCompile(`(?i)emacs|godoc|gosec|lefthook|\bcli\b|\bgit\b|semantic grep|swagger`)},
	{"Community and learning", regexp.MustCompile(`(?i)survey|gophercon|q&a|book chat|journey|onboarding|newbies|beginners|\bintro\b|intro to|workshop|wish i knew|learning go|coding challenge|switching as a team|show and tell`)},
}

func topicsOf(title string) []string {
	var names []string
	for _, t := range topics {
		if t.RE.MatchString(title) {
			names = append(names, t.Name)
		}
	}
	return names
}

// TopicTable is the share of talks on each topic, era by era.
type TopicTable struct {
	Eras      []Era
	Topics    []TopicRow // most talks first
	Total     int        // talks counted
	Unmatched int        // talks in no topic
}

// Era is a span of years and how many talks it had.
type Era struct {
	Label    string
	From, To int
	Talks    int
}

// TopicRow is one topic's share of each era's talks.
type TopicRow struct {
	Name   string
	Count  int
	Shares []Share // one per era
}

// Share is the part of an era's talks on a topic. Empty means the era had
// no talks at all, so there is nothing to compare.
type Share struct {
	Percent, N int
	Empty      bool
	Width      int // bar length, as a percentage of the largest share in the table
}

// Text is the share for display.
func (s Share) Text() string {
	if s.Empty {
		return "–"
	}
	return fmt.Sprintf("%d%%", s.Percent)
}

// eraStarts are the first years of each era; the last era runs to the newest talks.
var eraStarts = []int{2013, 2017, 2021, 2025}

func topicTable(talks []TalkYear) TopicTable {
	var tt TopicTable
	if len(talks) == 0 {
		return tt
	}
	newest := 0
	for _, ty := range talks {
		newest = max(newest, ty.Year)
	}
	for i, from := range eraStarts {
		to := newest
		if i+1 < len(eraStarts) {
			to = eraStarts[i+1] - 1
		}
		if from > newest {
			break
		}
		tt.Eras = append(tt.Eras, Era{Label: fmt.Sprintf("%d–%d", from, to), From: from, To: to})
	}
	era := func(year int) int {
		for i, e := range tt.Eras {
			if year >= e.From && year <= e.To {
				return i
			}
		}
		return -1
	}

	counts := map[string][]int{}
	for _, ty := range talks {
		i := era(ty.Year)
		if i < 0 {
			continue
		}
		for _, title := range talkTitles(ty.Markdown) {
			tt.Eras[i].Talks++
			tt.Total++
			names := topicsOf(title)
			if len(names) == 0 {
				tt.Unmatched++
			}
			for _, n := range names {
				if counts[n] == nil {
					counts[n] = make([]int, len(tt.Eras))
				}
				counts[n][i]++
			}
		}
	}

	for _, t := range topics {
		c := counts[t.Name]
		if c == nil {
			continue
		}
		row := TopicRow{Name: t.Name}
		for i, n := range c {
			row.Count += n
			if tt.Eras[i].Talks == 0 {
				row.Shares = append(row.Shares, Share{Empty: true})
				continue
			}
			row.Shares = append(row.Shares, Share{Percent: (200*n + tt.Eras[i].Talks) / (2 * tt.Eras[i].Talks), N: n})
		}
		tt.Topics = append(tt.Topics, row)
	}
	slices.SortStableFunc(tt.Topics, func(a, b TopicRow) int { return cmp.Compare(b.Count, a.Count) })
	top := 0
	for _, r := range tt.Topics {
		for _, sh := range r.Shares {
			top = max(top, sh.Percent)
		}
	}
	for _, r := range tt.Topics {
		for i := range r.Shares {
			if top > 0 {
				r.Shares[i].Width = 100 * r.Shares[i].Percent / top
			}
		}
	}
	return tt
}

// Headline names the topic whose share grew most from the era before the
// latest one, or is empty if no topic grew.
func (tt TopicTable) Headline() string {
	n := len(tt.Eras)
	if n < 2 || tt.Eras[n-1].Talks == 0 || tt.Eras[n-2].Talks == 0 {
		return ""
	}
	best, rise := -1, 0
	for i, r := range tt.Topics {
		if d := r.Shares[n-1].Percent - r.Shares[n-2].Percent; d > rise {
			best, rise = i, d
		}
	}
	if best < 0 {
		return ""
	}
	r := tt.Topics[best]
	return fmt.Sprintf("%s: %d%% of talks in %s, up from %d%% in %s.",
		r.Name, r.Shares[n-1].Percent, tt.Eras[n-1].Label, r.Shares[n-2].Percent, tt.Eras[n-2].Label)
}
