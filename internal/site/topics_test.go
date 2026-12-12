package site

import (
	"slices"
	"testing"
)

func TestTalkTitles(t *testing.T) {
	md := []byte("# 2019 talks\n\n## 2 April: gRPC\n\n[Meetup event](https://x) · Thanks to DigIO\n\n" +
		"- **Long-lived consistent gRPC streams** by Nick (Lifx)\n" +
		"- **How to properly cancel a mysql query** by PJ, lightning talk\n" +
		"- **Go 1\\.7: What\\'s \\*new\\***: [slides](https://x)\n" +
		"- not a talk line\n")
	got := talkTitles(md)
	want := []string{"Long-lived consistent gRPC streams", "How to properly cancel a mysql query", "Go 1.7: What's *new*"}
	if !slices.Equal(got, want) {
		t.Errorf("titles = %q, want %q", got, want)
	}
}

func TestTopicsOf(t *testing.T) {
	for title, want := range map[string][]string{
		"Leveraging AI Coding Assistants for Golang Development": {"AI and LLMs"},
		"Mocking in Go with Testify/Mockery":                     {"Testing"},
		"Exploring and extending grpc balancing in kubernetes":   {"APIs, gRPC and protobuf", "Cloud and infrastructure"},
		"Make mutex more fair":                                   {"Concurrency"},
		"Peeling the Onion":                                      nil,
		"Brace":                                                  nil, // not "race"
	} {
		if got := topicsOf(title); !slices.Equal(got, want) {
			t.Errorf("topicsOf(%q) = %q, want %q", title, got, want)
		}
	}
}

func TestTopicTable(t *testing.T) {
	talks := []TalkYear{
		{Year: 2026, Markdown: []byte("- **Building a coding agent** by A\n- **Testing with fuzz** by B\n- **Peeling the Onion** by C\n")},
		{Year: 2014, Markdown: []byte("- **Intro to Testing** by D\n- **Mocking http** by E\n")},
	}
	tt := topicTable(talks)
	var labels []string
	for _, e := range tt.Eras {
		labels = append(labels, e.Label)
	}
	if want := []string{"2013–2016", "2017–2020", "2021–2024", "2025–2026"}; !slices.Equal(labels, want) {
		t.Fatalf("eras = %q, want %q", labels, want)
	}
	if tt.Eras[0].Talks != 2 || tt.Eras[3].Talks != 3 || tt.Total != 5 || tt.Unmatched != 1 {
		t.Errorf("eras = %+v, total %d, unmatched %d", tt.Eras, tt.Total, tt.Unmatched)
	}
	if tt.Topics[0].Name != "Testing" || tt.Topics[0].Count != 3 {
		t.Fatalf("first topic = %+v, want Testing with 3 talks", tt.Topics[0])
	}
	// 2 of 2 talks in 2013–2016; none in the empty eras; 1 of 3 in 2025–2026.
	if want := []Share{{Percent: 100, N: 2, Width: 100}, {Empty: true}, {Empty: true}, {Percent: 33, N: 1, Width: 33}}; !slices.Equal(tt.Topics[0].Shares, want) {
		t.Errorf("testing shares = %+v, want %+v", tt.Topics[0].Shares, want)
	}
}

func TestTopicHeadline(t *testing.T) {
	talks := []TalkYear{
		{Year: 2026, Markdown: []byte("- **Building a coding agent** by A\n- **Testing with fuzz** by B\n")},
		{Year: 2024, Markdown: []byte("- **Intro to Testing** by D\n- **Mocking http** by E\n")},
		{Year: 2013, Markdown: []byte("- **Go meets the web** by F\n")},
	}
	want := "AI and LLMs: 50% of talks in 2025–2026, up from 0% in 2021–2024."
	if got := topicTable(talks).Headline(); got != want {
		t.Errorf("headline = %q, want %q", got, want)
	}
	if got := topicTable(talks[1:]).Headline(); got != "" {
		t.Errorf("headline with no 2025 talks = %q, want empty", got)
	}
}
