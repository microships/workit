package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/microships/workit/internal/graph"
	"github.com/microships/workit/internal/index"
)

func TestEdgeAndGraphFlow(t *testing.T) {
	root := t.TempDir()
	store := index.Store{}
	i := graph.Index{Version: 1, Protocol: "ssh", Nodes: []graph.Node{{Path: ".", Kind: graph.Root}, {Path: "sdk", Kind: graph.Namespace}}}
	for _, p := range []string{"app", "sdk/a", "sdk/b", "sdk/lib", "solo"} {
		i.Nodes = append(i.Nodes, graph.Node{Path: p, Kind: graph.Workstation, Repository: "org/" + filepath.Base(p)})
	}
	if err := store.Create(root, i); err != nil {
		t.Fatal(err)
	}
	raw := func() []byte {
		t.Helper()
		_, data, err := store.Load(root)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	before := raw()
	empty, err := run(t, root, "", "graph", "show", "--no-status")
	if err != nil || !strings.Contains(empty, "workit edge <consumer> <dependency>") || strings.Contains(empty, "▼") {
		t.Fatal(empty, err)
	}
	unlock, err := store.Lock(root)
	if err != nil {
		t.Fatal(err)
	}
	out, err := run(t, root, "", "edge", "app", "a", "--dry-run")
	if err != nil || !strings.Contains(out, "app · add edge → sdk/a") || !bytes.Equal(before, raw()) {
		t.Fatal(out, err)
	}
	if _, err := run(t, root, "", "edge", "app", "a"); err == nil {
		t.Fatal("write ignored lock")
	}
	unlock()
	for _, pair := range [][2]string{{"app", "b"}, {"app", "sdk/a"}, {"a", "lib"}, {"b", "lib"}, {"lib", "a"}} {
		if _, err := run(t, root, "", "edge", pair[0], pair[1]); err != nil {
			t.Fatal(err)
		}
	}
	before = raw()
	if !strings.Contains(string(before), "[[edges]]") || !strings.Contains(string(before), "to = 'sdk/a'") {
		t.Fatalf("noncanonical edge: %s", before)
	}
	out, err = run(t, root, "", "graph", "show", "--no-status")
	if err != nil || strings.Count(out, "▼") != 5 || strings.Count(out, "sdk/lib") != 1 || strings.Count(out, "╭") < 5 || strings.Contains(out, "shared") {
		t.Fatalf("expected five arrows with one shared box:\n%s %v", out, err)
	}
	out, err = run(t, root, "", "graph", "show", "lib", "--no-status", "--reverse", "--format", "svg")
	if err != nil || !strings.Contains(out, "<title>app → sdk/b</title>") || strings.Contains(out, "solo") || strings.Count(out, "marker-end=") != 5 {
		t.Fatal(out, err)
	}
	if _, err = run(t, root, "", "graph", "show", "--format", "invalid"); err == nil {
		t.Fatal("accepted unknown format")
	}
	out, err = run(t, root, "", "graph", "show", "--no-status", "--format", "tree")
	want := "Dependencies  ·  consumer → dependency\n" +
		"├── app\n" +
		"│   ├── → sdk/a\n" +
		"│   │   └── → sdk/lib\n" +
		"│   │       └── → sdk/a  ↺ cycle\n" +
		"│   └── → sdk/b\n" +
		"│       └── → sdk/lib  ↗ shared\n" +
		"└── solo\n"
	if err != nil || out != want {
		t.Fatalf("got:\n%s\nwant:\n%s\n%v", out, want, err)
	}
	out, err = run(t, root, "", "graph", "show", "lib", "--reverse", "--no-status", "--format", "tree")
	if err != nil || !strings.Contains(out, "← app") || strings.Contains(out, "solo") {
		t.Fatal(out, err)
	}
	for _, args := range [][]string{{"edge", "app", "a"}, {"edge", "a", "a"}, {"edge", "app", "a", "--remove"}, {"edge", "a", "app", "--remove", "--yes"}, {"graph", "show", "absent"}} {
		if _, err := run(t, root, "n\n", args...); err == nil {
			t.Fatal("accepted", args)
		}
	}
	if !bytes.Equal(raw(), before) {
		t.Fatal("failed operation modified index")
	}
	if _, err := run(t, root, "", "edge", "app", "a", "--remove", "--yes"); err != nil {
		t.Fatal(err)
	}
	out, err = run(t, root, "", "graph", "show", "app", "--no-status", "--format", "tree")
	if err != nil || strings.Contains(out, "↗ shared") || !strings.Contains(out, "→ sdk/b") {
		t.Fatal(out, err)
	}
	if _, err := os.Stat(filepath.Join(root, "app")); !os.IsNotExist(err) {
		t.Fatal("edge operation created a checkout")
	}
}
