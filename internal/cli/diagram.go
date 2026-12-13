package cli

import (
	"fmt"
	"image"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/microships/workit/internal/workspace"
)

func printDiagram(out io.Writer, report workspace.DependencyReport, reverse, svg bool) {
	title := "Dependencies  ·  consumer → dependency"
	if reverse {
		title = "Consumers  ·  dependency ← consumer"
	}
	columns, err := strconv.Atoi(os.Getenv("COLUMNS"))
	if err != nil || columns <= 0 {
		columns = 80
	}
	if svg {
		columns = 160
	}
	label := func(path string) []string {
		result := report.Status[path]
		if result.Err != nil {
			return []string{path, "status unavailable"}
		}
		if result.State == nil {
			return []string{path}
		}
		s := *result.State
		main, stage, local, origin := comparisons(s.Branches)
		return []string{path, palette(false).compactHead(s),
			"main " + main + "   stage " + stage,
			"stage/main  local " + local + "  origin " + origin}
	}
	d := layout(report.Roots, label, columns)
	hint := ""
	if len(d.boxes) == 0 {
		hint = "No repositories in scope."
	} else if len(d.links) == 0 {
		hint = "No links in this view. Declare one with workit edge <consumer> <dependency>."
	}
	if svg {
		d.svg(out, title, hint, reverse)
		return
	}
	fmt.Fprintln(out, title)
	if hint != "" {
		fmt.Fprintln(out, hint)
	}
	if len(d.boxes) == 0 {
		return
	}
	fmt.Fprintln(out)
	if report.Status != nil {
		printLegend(out)
	}
	d.terminal(out, reverse)
	if d.width > columns {
		fmt.Fprintln(out, "For a wider view, use --format svg or --no-status.")
	}
}

// Each cell records its connected sides. Crossings are bridges, never forks.
const (
	up = 1 << iota
	right
	down
	left
)

func (d diagram) terminal(out io.Writer, reverse bool) {
	stride := d.width + 1
	grid := make([]rune, stride*d.height)
	sides := make([]byte, len(grid))
	for i := range grid {
		grid[i] = ' '
	}
	for _, e := range d.links {
		p := e.points
		for i, a := range p[:len(p)-1] {
			b := p[i+1]
			if a == b {
				continue
			}
			if a.X > b.X || a.Y > b.Y {
				a, b = b, a
			}
			step, forward, back := image.Pt(1, 0), byte(right), byte(left)
			if a.X == b.X {
				step, forward, back = image.Pt(0, 1), down, up
			}
			for a != b {
				sides[a.Y*stride+a.X] |= forward
				a = a.Add(step)
				sides[a.Y*stride+a.X] |= back
			}
		}
		arrow := p[len(p)-1].Sub(image.Pt(0, 1))
		tip := '▼'
		if reverse {
			arrow = p[0].Add(image.Pt(0, 1))
			tip = '▲'
		}
		grid[arrow.Y*stride+arrow.X] = tip
	}
	glyph := [16]rune{up | down: '│', left | right: '─', up | right: '╰', up | left: '╯', down | right: '╭', down | left: '╮', up | down | left | right: '╪'}
	for i, s := range sides {
		if glyph[s] != 0 && grid[i] == ' ' {
			grid[i] = glyph[s]
		}
	}
	style := statusStyle(out)
	// Apply ANSI styling after positioning the plain text, so escapes occupy
	// no cells. A title may contain any valid registered path.
	titles := map[int]string{}
	for _, b := range d.boxes {
		top := b.y*stride + b.x
		bottom := top + (b.height-1)*stride
		for x := 1; x < b.width-1; x++ {
			grid[top+x], grid[bottom+x] = '─', '─'
			if !reverse && sides[bottom+x] != 0 {
				grid[bottom+x] = '┬'
			}
			if reverse && sides[top+x] != 0 {
				grid[top+x] = '┴'
			}
		}
		grid[top], grid[top+b.width-1] = '╭', '╮'
		grid[bottom], grid[bottom+b.width-1] = '╰', '╯'
		for idx := top + stride; idx < bottom; idx += stride {
			grid[idx], grid[idx+b.width-1] = '│', '│'
		}
		for i, text := range b.lines {
			start := top + (i+1)*stride + 2
			if len(b.lines) == 1 {
				start = top + stride + (b.width-utf8.RuneCountInString(text))/2
			}
			copy(grid[start:], []rune(text))
			if i == 0 {
				titles[start] = text
			}
		}
	}
	for y := 0; y < d.height; y++ {
		var line strings.Builder
		for x := 0; x < d.width; x++ {
			i := y*stride + x
			if title, ok := titles[i]; ok {
				line.WriteString(style.color("1;36", title))
				x += len(title) - 1 // registered paths are ASCII
			} else if grid[i] == '▼' || grid[i] == '▲' {
				line.WriteString(style.color("33", string(grid[i])))
			} else {
				line.WriteRune(grid[i])
			}
		}
		fmt.Fprintln(out, strings.TrimRight(line.String(), " "))
	}
}
