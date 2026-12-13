package cli

import (
	"encoding/xml"
	"image"
	"strings"
	"testing"

	"github.com/microships/workit/internal/graph"
	"github.com/microships/workit/internal/workspace"
)

func TestFanInDiagram(t *testing.T) {
	t.Setenv("COLUMNS", "80")
	i := graph.Index{Nodes: []graph.Node{
		{Path: "a", Kind: graph.Workstation}, {Path: "b", Kind: graph.Workstation}, {Path: "lib", Kind: graph.Workstation},
	}, Edges: []graph.Edge{{From: "a", To: "lib"}, {From: "b", To: "lib"}}}
	report := workspace.DependencyReport{Roots: i.Dependencies(graph.Node{Path: "."}, false)}
	var out strings.Builder
	printDiagram(&out, report, false, false)
	want := `Dependencies  ·  consumer → dependency

╭─────────╮   ╭─────────╮
│    a    │   │    b    │
╰────┬────╯   ╰────┬────╯
     │             │
     ╰──╮     ╭────╯
        ▼     ▼
      ╭─────────╮
      │   lib   │
      ╰─────────╯
`
	if out.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out.String(), want)
	}
	report.Roots = i.Dependencies(graph.Node{Path: "lib"}, true)
	report.Status = map[string]workspace.Result{"lib": {State: &workspace.RepoState{
		Branch: "feature/<a&b>", HasCommit: true, Untracked: 1, Branches: workspace.BranchMatrix{
			Main: workspace.Comparison{Left: true, Right: true, Ahead: 1},
		},
	}}}
	out.Reset()
	printDiagram(&out, report, true, false)
	if strings.Count(out.String(), "▲") != 2 || !strings.Contains(out.String(), "main ↑1") || strings.Contains(out.String(), "\x1b") {
		t.Fatal(out.String())
	}
	out.Reset()
	printDiagram(&out, report, true, true)
	var svg struct {
		XMLName xml.Name `xml:"svg"`
	}
	if err := xml.Unmarshal([]byte(out.String()), &svg); err != nil || !strings.Contains(out.String(), "feature/&lt;a&amp;b&gt;") || !strings.Contains(out.String(), "<title>b → lib</title>") {
		t.Fatal(out.String(), err)
	}
}

func TestDiagramRoutesAvoidBoxesAndSharedSegments(t *testing.T) {
	// All directed edges exercise fan-in, fan-out, cycles and long paths.
	var index graph.Index
	for _, id := range []string{"a", "b", "c", "d", "e", "f"} {
		index.Nodes = append(index.Nodes, graph.Node{Path: id, Kind: graph.Workstation})
	}
	for _, a := range index.Nodes {
		for _, b := range index.Nodes {
			if a != b {
				index.Edges = append(index.Edges, graph.Edge{From: a.Path, To: b.Path})
			}
		}
	}
	check := func(columns int) {
		t.Helper()
		d := layout(index.Dependencies(graph.Node{Path: "."}, false), func(id string) []string { return []string{id} }, columns)
		if len(d.links) != len(index.Edges) || len(d.boxes) != len(index.Nodes) {
			t.Fatal(len(d.links), len(d.boxes))
		}
		occupied := make(map[image.Point]bool)
		for _, b := range d.boxes {
			for x := b.x; x < b.x+b.width; x++ {
				for y := b.y; y < b.y+b.height; y++ {
					p := image.Pt(x, y)
					if occupied[p] {
						t.Fatalf("overlap at %v", p)
					}
					occupied[p] = true
				}
			}
		}
		segments := map[[2]image.Point]bool{}
		for _, e := range d.links {
			p := e.points
			for i, start := range p[:len(p)-1] {
				end := p[i+1]
				if start.X != end.X && start.Y != end.Y {
					t.Fatal("diagonal", p)
				}
				if start.X > end.X || start.Y > end.Y {
					start, end = end, start
				}
				step := image.Pt(1, 0)
				if start.X == end.X {
					step = image.Pt(0, 1)
				}
				for pos := start; pos != end; pos = pos.Add(step) {
					if occupied[pos] && pos != p[0] && pos != p[len(p)-1] {
						t.Fatal("edge crosses box", p, pos)
					}
					key := [2]image.Point{pos, pos.Add(step)}
					if segments[key] {
						t.Fatal("shared segment", p, key)
					}
					segments[key] = true
				}
			}
		}
	}
	check(80)
	// Make two wide layers that wrap on a narrow terminal.
	index.Edges = []graph.Edge{{From: "a", To: "b"}, {From: "a", To: "c"}, {From: "d", To: "e"}, {From: "d", To: "f"}, {From: "d", To: "b"}}
	check(24)
}
