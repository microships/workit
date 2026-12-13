package graph

import (
	"strings"
	"testing"
)

func TestDependencyIdentityAndValidation(t *testing.T) {
	i := sample()
	i.Nodes = append(i.Nodes, Node{Path: "tool", Kind: Workstation, Repository: "cohesian-tools/workit"})
	if _, err := i.ResolveRepo("tool"); err == nil || !strings.Contains(err.Error(), "./a/tool or ./tool") {
		t.Fatalf("expected explicit alternatives, got %v", err)
	}
	for name, want := range map[string]string{"./tool": "tool", "a/tool": "a/tool", "./a/tool": "a/tool"} {
		if n, err := i.ResolveRepo(name); err != nil || n.Path != want {
			t.Fatalf("%s: %+v %v", name, n, err)
		}
	}
	for _, name := range []string{".", "a", "../tool", "unknown"} {
		if _, err := i.ResolveRepo(name); err == nil {
			t.Fatalf("accepted %q", name)
		}
	}
	for _, edges := range [][]Edge{
		{{"tool", "tool"}}, {{"tool", "a"}}, {{"missing", "tool"}}, {{"tool", "."}},
		{{"tool", "a/tool"}, {"tool", "a/tool"}},
	} {
		i.Edges = edges
		if i.Validate() == nil {
			t.Fatal("accepted invalid edges", edges)
		}
	}
	i.Edges = []Edge{{"tool", "a/tool"}, {"a/tool", "tool"}}
	if err := i.Validate(); err != nil {
		t.Fatal(err)
	}
	roots := i.Dependencies(i.Select("."), false)
	if len(roots) != 1 || len(roots[0].Children) != 1 || !roots[0].Children[0].Children[0].Cycle {
		t.Fatalf("rootless cycle: %+v", roots)
	}
}
