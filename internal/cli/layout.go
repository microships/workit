package cli

import (
	"image"
	"math"
	"slices"
	"sort"
	"unicode/utf8"

	"github.com/microships/workit/internal/graph"
)

// Positions are measured in terminal cells. Both renderers use the same
// boxes and orthogonal polylines, with one box per registered checkout path.
type diagram struct {
	boxes         []*box
	links         []*link
	width, height int
}

type box struct {
	id                  string
	lines               []string
	in, out             []*link
	rank, row           int
	x, y, width, height int
}

type link struct {
	from, to *box
	cycle    bool
	points   []image.Point
}

// A DFS back edge closes a cycle. Ignoring it only while assigning ranks
// lets the remaining edges point down, including links to shared nodes.
func layout(roots []graph.Dependency, label func(string) []string, columns int) diagram {
	var d diagram
	seen := make(map[string]*box)
	var order []*box
	var visit func(graph.Dependency) *box
	visit = func(n graph.Dependency) *box {
		id := n.Node.Path
		if b := seen[id]; b != nil {
			return b
		}
		b := &box{id: id, lines: label(id)}
		seen[id] = b
		d.boxes = append(d.boxes, b)
		for _, child := range n.Children {
			target := visit(child)
			e := &link{from: b, to: target, cycle: child.Cycle}
			b.out = append(b.out, e)
			target.in = append(target.in, e)
			d.links = append(d.links, e)
		}
		order = append(order, b)
		return b
	}
	for _, root := range roots {
		visit(root)
	}
	slices.Reverse(order)
	last := 0
	for _, b := range order {
		for _, e := range b.out {
			if !e.cycle {
				e.to.rank = max(e.to.rank, b.rank+1)
				last = max(last, e.to.rank)
			}
		}
	}

	// Pack wide layers onto extra rows. Unconnected repositories go last.
	layers := make([][]*box, last+2)
	for _, b := range d.boxes {
		if len(b.in)+len(b.out) == 0 {
			b.rank = last + 1
		}
		b.width = max(11, 4*max(len(b.in), len(b.out))+3)
		for _, line := range b.lines {
			b.width = max(b.width, utf8.RuneCountInString(line)+4)
		}
		// Uniform status cards fit two abreast on an 80-column terminal.
		if len(b.lines) > 1 {
			b.width = max(35, b.width)
		}
		// Odd widths and even origins leave alternating columns for ports.
		b.width |= 1
		layers[b.rank] = append(layers[b.rank], b)
	}
	var rows [][]*box
	for _, layer := range layers {
		width := 0
		for _, b := range layer {
			if width == 0 || width+3+b.width > columns {
				rows = append(rows, nil)
				width = 0
			} else {
				width += 3
			}
			b.row = len(rows) - 1
			rows[b.row] = append(rows[b.row], b)
			b.x = width
			width += b.width
			d.width = max(d.width, width)
		}
	}
	for _, row := range rows {
		end := row[len(row)-1]
		offset := ((d.width - end.x - end.width) / 2) &^ 1
		for _, b := range row {
			b.x += offset
		}
	}
	d.route(rows)
	return d
}

type track struct{ left, right int }
type gap [][]track

// Reuse a horizontal track only for disjoint spans. Crossings are always
// perpendicular, so two edges never share a segment or an arrow.
func (g *gap) lane(x, y int) int {
	span := track{min(x, y), max(x, y)}
	for i, used := range *g {
		if !slices.ContainsFunc(used, func(t track) bool { return t.left <= span.right+1 && t.right >= span.left-1 }) {
			(*g)[i] = append(used, span)
			return i
		}
	}
	*g = append(*g, []track{span})
	return len(*g) - 1
}

func (b *box) port(i, count int) int {
	return (b.x + b.width/2 + (2*i-count+1)*2) | 1
}

// Connections that take the right-hand bypass use the rightmost ports.
func (e *link) source() int {
	if e.from.row+1 != e.to.row {
		return math.MaxInt
	}
	return e.from.x
}

func (e *link) destination() int {
	if e.from.row+1 != e.to.row {
		return math.MaxInt
	}
	return e.to.x
}

func (d *diagram) route(rows [][]*box) {
	// Reserve separate ports for every endpoint, ordered by the opposite
	// box to avoid crossed wires on fan-in and fan-out.
	for _, b := range d.boxes {
		sort.SliceStable(b.out, func(i, j int) bool { return b.out[i].destination() < b.out[j].destination() })
		sort.SliceStable(b.in, func(i, j int) bool { return b.in[i].source() < b.in[j].source() })
	}
	gaps := make([]gap, len(rows)+1)
	for _, e := range d.links {
		a, b := e.from, e.to
		x := a.port(slices.Index(a.out, e), len(a.out))
		z := b.port(slices.Index(b.in, e), len(b.in))
		// Outgoing ports use odd columns, incoming ports use even columns
		// unless the entire connection is a straight vertical line.
		if z != x || a.row+1 != b.row {
			if z > x {
				z--
			} else {
				z++
			}
		}
		if a.row+1 == b.row {
			lane := gaps[b.row].lane(x, z)
			e.points = []image.Point{{X: x}, {X: x, Y: lane}, {X: z, Y: lane}, {X: z}}
		} else {
			// Long edges and feedback loops bypass intermediate boxes.
			rail := d.width + 2
			d.width = rail + 1
			top := gaps[a.row+1].lane(x, rail)
			bottom := gaps[b.row].lane(rail, z)
			e.points = []image.Point{{X: x}, {X: x, Y: top}, {X: rail, Y: top}, {X: rail, Y: bottom}, {X: z, Y: bottom}, {X: z}}
		}
	}
	// Convert relative lane numbers into absolute coordinates after all
	// required tracks are known.
	start := make([]int, len(gaps))
	for i, g := range gaps {
		start[i] = d.height + 1
		if len(g) > 0 {
			d.height += len(g) + 2
		} else if i > 0 && i < len(rows) {
			d.height++
		}
		if i == len(rows) {
			break
		}
		h := 0
		for _, b := range rows[i] {
			h = max(h, len(b.lines)+2)
		}
		for _, b := range rows[i] {
			b.y, b.height = d.height, h
		}
		d.height += h
	}
	for _, e := range d.links {
		p := e.points
		p[0].Y = e.from.y + e.from.height - 1
		p[len(p)-1].Y = e.to.y
		for i := 1; i < len(p)-1; i++ {
			if i <= 2 {
				p[i].Y += start[e.from.row+1]
			} else {
				p[i].Y += start[e.to.row]
			}
		}
	}
}
