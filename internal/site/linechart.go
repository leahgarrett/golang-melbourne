package site

import (
	"fmt"
	"html/template"
	"strings"
)

// LineChart draws one percentage over the years, from 0 to 100%, with each
// point labelled. Years are spaced by date, so a long gap between polls looks
// long.
func LineChart(pts []Point, title string) template.HTML {
	if len(pts) == 0 {
		return ""
	}
	const (
		w, h             = 520.0, 280.0
		padL, padR       = 44.0, 28.0
		padTop, padBelow = 34.0, 34.0
	)
	plotW, plotH := w-padL-padR, h-padTop-padBelow
	first, last := pts[0].Year, pts[len(pts)-1].Year
	x := func(year int) float64 {
		if first == last {
			return padL + plotW/2
		}
		return padL + float64(year-first)/float64(last-first)*plotW
	}
	y := func(p int) float64 { return padTop + float64(100-p)/100*plotH }

	var b strings.Builder
	fmt.Fprintf(&b, `<svg class="line-chart" viewBox="0 0 %.0f %.0f" role="img" aria-label="%s">`, w, h, template.HTMLEscapeString(title))
	for _, g := range []int{0, 50, 100} {
		fmt.Fprintf(&b, `<line class="grid" x1="%.0f" y1="%.1f" x2="%.0f" y2="%.1f"/>`, padL, y(g), w-padR, y(g))
		fmt.Fprintf(&b, `<text class="axis" x="0" y="%.1f">%d%%</text>`, y(g)+4, g)
	}
	var d strings.Builder
	for i, p := range pts {
		cmd := "L"
		if i == 0 {
			cmd = "M"
		}
		fmt.Fprintf(&d, "%s%.1f %.1f ", cmd, x(p.Year), y(p.Percent))
	}
	fmt.Fprintf(&b, `<path class="line" pathLength="1" d="%s"/>`, strings.TrimSpace(d.String()))
	for _, p := range pts {
		fmt.Fprintf(&b, `<circle class="point" cx="%.1f" cy="%.1f" r="5"/>`, x(p.Year), y(p.Percent))
		fmt.Fprintf(&b, `<text class="value" x="%.1f" y="%.1f">%d%%</text>`, x(p.Year), y(p.Percent)-12, p.Percent)
		fmt.Fprintf(&b, `<text class="year" x="%.1f" y="%.1f">%d</text>`, x(p.Year), h-10, p.Year)
	}
	b.WriteString(`</svg>`)
	return template.HTML(b.String())
}
