package meetup

import "testing"

func TestRedactEmails(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"plain", "Contact organiser@example.com today", "Contact [email removed] today"},
		{"markdown mailto link", "Ask [organiser@example.com](mailto:organiser@example.com).", "Ask [email removed]."},
		{"dotted local part", "first.last@example.org.au", "[email removed]"},
		{"two addresses", "a@x.com and b.c@y.org", "[email removed] and [email removed]"},
		{"bit.ly url", "https://bit.ly/GolangMelbourneSpeakersForm", "https://bit.ly/GolangMelbourneSpeakersForm"},
		{"meetup url", "See https://www.meetup.com/golang-mel/ now", "See https://www.meetup.com/golang-mel/ now"},
		{"lone at", "meet @ Atlassian", "meet @ Atlassian"},
		{"empty", "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := RedactEmails(tc.in); got != tc.want {
				t.Errorf("RedactEmails(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
