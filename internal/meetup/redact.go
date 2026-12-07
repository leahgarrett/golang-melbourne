package meetup

import "regexp"

// emailRe matches a Markdown mailto link wrapping an address (so the whole
// link collapses) or a bare address. The link alternative comes first.
var emailRe = regexp.MustCompile(
	`\[[^\]\s]*@[^\]\s]*\]\(mailto:[^)\s]*\)|[A-Za-z0-9._%+-]+@[A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)+`)

// RedactEmails replaces every email address in s with "[email removed]".
// Personal contact details in an old announcement date badly and get
// scraped; the archive keeps the words, not the addresses.
func RedactEmails(s string) string {
	return emailRe.ReplaceAllString(s, "[email removed]")
}
