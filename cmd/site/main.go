// Command site builds the Golang Melbourne website.
//
//	go run ./cmd/site
//
// then open _site/index.html in a browser. GitHub Actions runs the same
// command and publishes _site to GitHub Pages when main changes.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/leahgarrett/golang-melbourne/internal/site"
)

func main() {
	root := flag.String("root", ".", "the repo folder to read data/ and talks/ from")
	out := flag.String("out", "_site", "folder to write the site into")
	flag.Parse()

	d, err := site.Load(*root)
	if err == nil {
		err = site.Build(d, *out, time.Now())
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "site:", err)
		os.Exit(1)
	}
	fmt.Printf("built the site in %s; open %s/index.html to see it\n", *out, *out)
}
