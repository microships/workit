package cli

import (
	"fmt"
	"html"
	"io"
	"slices"
	"strings"
)

// svg writes a standalone vector image. All dynamic text (including arbitrary
// branch names) is escaped, and the document has no external resources.
func (d diagram) svg(out io.Writer, title, hint string, reverse bool) {
	columns := max(80, d.width)
	x := func(col int) int { return 32 + (columns-d.width)*9/2 + col*9 }
	y := func(row int) int { return 96 + row*22 }
	const edge = "#247d79"
	width, height := columns*9+55, y(d.height)+10
	fmt.Fprintf(out, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" font-family="monospace" font-size="14" fill="#162c45">
<title>%s</title>
<rect width="100%%" height="100%%" fill="#f5f8fc"/>
<defs><marker id="arrow" viewBox="0 0 10 10" refX="10" refY="5" markerWidth="6" markerHeight="6" orient="auto"><path d="M0 0L10 5L0 10Z" fill="%s"/></marker></defs>
<text x="32" y="36" font-weight="bold" font-size="18">%s</text>
`, width, height, width, height, html.EscapeString(title), edge, html.EscapeString(title))
	if hint == "" {
		hint = fmt.Sprintf("%d repositories  ·  %d edges", len(d.boxes), len(d.links))
		if len(d.boxes[0].lines) > 1 {
			hint += "  ·  cached origin   ↑ ahead   ↓ behind   = synced"
		}
	}
	fmt.Fprintf(out, "<text x=\"32\" y=\"61\" fill=\"#4b6380\">%s</text>\n", html.EscapeString(hint))
	for _, e := range d.links {
		points := slices.Clone(e.points)
		from, to := e.from.id, e.to.id
		if reverse {
			slices.Reverse(points)
			from, to = to, from
		}
		var path strings.Builder
		for _, p := range points {
			fmt.Fprintf(&path, "%d,%d ", x(p.X), y(p.Y))
		}
		// A narrow halo makes the direction readable at crossing points.
		fmt.Fprintf(out, `<g fill="none" stroke-linejoin="round">
<title>%s → %s</title>
<polyline points="%s" stroke="#f5f8fc" stroke-width="7"/>
<polyline points="%s" stroke="%s" stroke-width="2" marker-end="url(#arrow)"/>
</g>
`, html.EscapeString(from), html.EscapeString(to), path.String(), path.String(), edge)
	}
	for _, b := range d.boxes {
		fmt.Fprintf(out, `<g transform="translate(%d %d)">
<rect width="%d" height="%d" rx="9" fill="white" stroke="#a4bacd"/>
`, x(b.x), y(b.y), (b.width-1)*9, (b.height-1)*22)
		for i, text := range b.lines {
			color, weight := "#405974", "normal"
			if i == 0 {
				color, weight = "#12385a", "bold"
			}
			fmt.Fprintf(out, "<text x=\"14\" y=\"%d\" fill=\"%s\" font-weight=\"%s\" xml:space=\"preserve\">%s</text>\n", 27+i*22, color, weight, html.EscapeString(text))
		}
		fmt.Fprintln(out, "</g>")
	}
	fmt.Fprintln(out, "</svg>")
}
