package site

import (
	"bytes"
	"html/template"
	"net/url"
	"path"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// RepoURL is where the site's source lives.
const RepoURL = "https://github.com/leahgarrett/golang-melbourne"

// renderTalks turns a talks/YYYY.md file into HTML. Raw HTML in the Markdown
// is left out (goldmark's default), so a pull request can only add text and links.
func renderTalks(md []byte) (template.HTML, error) {
	gm := goldmark.New()
	doc := gm.Parser().Parse(text.NewReader(md))
	err := ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if l, ok := n.(*ast.Link); ok && entering {
			l.Destination = []byte(talksLink(string(l.Destination)))
		}
		return ast.WalkContinue, nil
	})
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := gm.Renderer().Render(&buf, md, doc); err != nil {
		return "", err
	}
	return template.HTML(buf.String()), nil
}

// talksLink fixes a link from talks/YYYY.md for the site. The Markdown is
// written to work on GitHub, so a relative link such as ../CONTRIBUTING.md
// points at a file in the repo; the site doesn't copy those files, so the
// link goes to GitHub instead. Full URLs and #anchors are unchanged.
func talksLink(dest string) string {
	u, err := url.Parse(dest)
	if err != nil || u.IsAbs() || u.Path == "" || strings.HasPrefix(dest, "/") {
		return dest
	}
	u.Path = path.Join("talks", u.Path)
	return RepoURL + "/blob/main/" + u.String()
}
