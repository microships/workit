package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/microships/workit/internal/graph"
	"github.com/microships/workit/internal/index"
	"github.com/microships/workit/internal/workspace"
)

type captureViewer struct {
	html []byte
	open bool
}

func (v *captureViewer) Serve(_ context.Context, page []byte, _ io.Writer, open bool) error {
	v.html, v.open = page, open
	return nil
}

func TestOpenAndExportGraph(t *testing.T) {
	dir := t.TempDir()
	store := index.Store{}
	i := graph.Index{Version: 1, Protocol: "ssh", Nodes: []graph.Node{{Path: ".", Kind: graph.Root}}}
	for _, id := range []string{"app", "tool", "lib", "solo"} {
		i.Nodes = append(i.Nodes, graph.Node{Path: id, Kind: graph.Workstation, Repository: "org/" + id})
	}
	i.Edges = []graph.Edge{{From: "app", To: "lib"}, {From: "tool", To: "lib"}, {From: "lib", To: "tool"}}
	if err := store.Create(dir, i); err != nil {
		t.Fatal(err)
	}
	v := &captureViewer{}
	var out bytes.Buffer
	run := func(args ...string) error {
		cmd := New(workspace.Service{Store: store, Viewer: v}, "test")
		out.Reset()
		cmd.SetOut(&out)
		cmd.SetArgs(append([]string{"-C", dir, "graph"}, args...))
		return cmd.Execute()
	}
	if err := run("open", "lib", "--no-open", "--no-status"); err != nil || v.open || !bytes.Contains(v.html, []byte(`"Focus":"lib"`)) || !bytes.Contains(v.html, []byte(`"Path":"solo"`)) {
		t.Fatal("incorrect browser scope", err)
	}
	if err := run("open", "--no-status"); err != nil || !v.open {
		t.Fatal("no browser requested", err)
	}
	if err := run("open", "missing", "--no-status"); err == nil {
		t.Fatal("missing target accepted")
	}
	if err := run("show", "lib", "--no-status", "--reverse", "--format", "html"); err != nil {
		t.Fatal(err)
	}
	_, raw, ok := strings.Cut(out.String(), `id="data">`)
	if !ok {
		t.Fatal("no embedded graph")
	}
	raw, _, _ = strings.Cut(raw, "</script>")
	var data struct {
		Nodes []browserNode
		Links [][2]string
	}
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		t.Fatal(err)
	}
	if len(data.Nodes) != 3 || len(data.Links) != 3 || !strings.Contains(raw, `["app","lib"]`) {
		t.Fatal("reverse traversal changed direction or duplicated nodes", raw)
	}
}

func TestHTMLQuotesBranchNames(t *testing.T) {
	report := workspace.DependencyReport{
		Roots:  []graph.Dependency{{Node: graph.Node{Path: "repo", Kind: graph.Workstation}}},
		Status: map[string]workspace.Result{"repo": {State: &workspace.RepoState{Branch: "</script><script>alert(42)</script>"}}},
	}
	page, err := graphHTML(report, false, "")
	if err != nil || bytes.Contains(page, []byte("<script>alert")) || !bytes.Contains(page, []byte(`\u003c/script\u003e`)) {
		t.Fatal("branch name escaped data block", err)
	}
}
