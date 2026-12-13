package graph

import (
	"fmt"
	"path"
	"slices"
	"strings"
)

// Edge records a consumer and its dependency by registered checkout path.
type Edge struct {
	From string `toml:"from"`
	To   string `toml:"to"`
}

func validateEdges(edges []Edge, nodes map[string]Node) error {
	seen := make(map[Edge]bool, len(edges))
	for _, e := range edges {
		if nodes[e.From].Kind != Workstation || nodes[e.To].Kind != Workstation {
			return fmt.Errorf("edge %q → %q requires two registered repositories; remove the edge before unregistering either endpoint", e.From, e.To)
		}
		if e.From == e.To {
			return fmt.Errorf("%s cannot depend on itself", e.From)
		}
		if seen[e] {
			return fmt.Errorf("duplicate edge %s → %s", e.From, e.To)
		}
		seen[e] = true
	}
	return nil
}

// ResolveRepo accepts a unique basename or an explicit workspace-relative path.
// A leading ./ disambiguates a top-level checkout with a shared basename.
func (i Index) ResolveRepo(name string) (Node, error) {
	var matches []Node
	for _, n := range i.Nodes {
		if n.Kind != Workstation {
			continue
		}
		if strings.Contains(name, "/") {
			if n.Path == strings.TrimPrefix(name, "./") {
				return n, nil
			}
		} else if path.Base(n.Path) == name {
			matches = append(matches, n)
		}
	}
	switch len(matches) {
	case 0:
		return Node{}, fmt.Errorf("no registered repository named %q", name)
	case 1:
		return matches[0], nil
	}
	var paths []string
	for _, n := range matches {
		paths = append(paths, "./"+n.Path)
	}
	slices.Sort(paths)
	return Node{}, fmt.Errorf("ambiguous repository %q; choose %s", name, strings.Join(paths, " or "))
}

// Dependency is one occurrence in the display forest. Shared and cyclic
// references terminate a path without hiding the edge that led there.
type Dependency struct {
	Node          Node
	Shared, Cycle bool
	Children      []Dependency
}

// Dependencies starts with repositories in scope, following explicit links
// across namespaces. Every reachable checkout is expanded exactly once.
func (i Index) Dependencies(selected Node, reverse bool) []Dependency {
	nodes := i.ByPath()
	next := make(map[string][]string)
	incoming := make(map[string]bool)
	for _, e := range i.Edges {
		from, to := e.From, e.To
		if reverse {
			from, to = to, from
		}
		next[from] = append(next[from], to)
		if Within(selected.Path, from) {
			incoming[to] = true
		}
	}
	for _, targets := range next {
		slices.Sort(targets)
	}
	seen, active := make(map[string]bool), make(map[string]bool)
	var visit func(string) Dependency
	visit = func(p string) Dependency {
		d := Dependency{Node: nodes[p]}
		if seen[p] {
			d.Cycle, d.Shared = active[p], !active[p]
			return d
		}
		seen[p], active[p] = true, true
		for _, target := range next[p] {
			d.Children = append(d.Children, visit(target))
		}
		delete(active, p)
		return d
	}

	scope := i.Scope(selected)
	var roots []Dependency
	// Prefer consumers, then cover components without a natural root (cycles).
	for _, hasParent := range []bool{false, true} {
		for _, n := range scope {
			if n.Kind == Workstation && incoming[n.Path] == hasParent && !seen[n.Path] {
				roots = append(roots, visit(n.Path))
			}
		}
	}
	return roots
}
