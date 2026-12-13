package cli

import (
	"bytes"
	_ "embed"
	"encoding/json"

	"github.com/microships/workit/internal/graph"
	"github.com/microships/workit/internal/workspace"
)

//go:embed graph.html
var graphPage []byte

type browserNode struct {
	Path      string
	Head      string
	Branch    string
	Changes   int
	Conflicts int
	Matrix    []string
	Failed    bool
}

func graphHTML(report workspace.DependencyReport, reverse bool, focus string) ([]byte, error) {
	data := struct {
		Nodes []browserNode
		Links [][2]string
		Focus string
	}{Nodes: []browserNode{}, Links: [][2]string{}}
	var index graph.Index
	var visit func(graph.Dependency)
	visit = func(d graph.Dependency) {
		if d.Shared || d.Cycle {
			return
		}
		path := d.Node.Path
		index.Nodes = append(index.Nodes, d.Node)
		r := report.Status[path]
		n := browserNode{Path: path, Failed: r.Err != nil}
		if r.State != nil && !n.Failed {
			s := *r.State
			n.Head = palette(false).compactHead(s)
			n.Branch = s.Branch
			n.Changes = s.Staged + s.Unstaged + s.Untracked
			n.Conflicts = s.Conflicts
			main, stage, local, origin := comparisons(s.Branches)
			n.Matrix = []string{main, stage, local, origin}
		}
		data.Nodes = append(data.Nodes, n)
		for _, child := range d.Children {
			from, to := path, child.Node.Path
			if reverse {
				from, to = to, from
			}
			data.Links = append(data.Links, [2]string{from, to})
			visit(child)
		}
	}
	for _, root := range report.Roots {
		visit(root)
	}
	if focus != "" {
		node, err := index.ResolveRepo(focus)
		if err != nil {
			return nil, err
		}
		data.Focus = node.Path
	}
	// Marshal escapes HTML delimiters in Git branch names. The viewer only
	// inserts workspace strings as text, never as markup or executable code.
	payload, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	return bytes.Replace(graphPage, []byte("WORKIT_GRAPH_DATA"), payload, 1), nil
}
