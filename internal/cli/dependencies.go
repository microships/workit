package cli

import (
	"fmt"
	"io"

	"github.com/microships/workit/internal/graph"
	"github.com/microships/workit/internal/workspace"
)

func printGraphTree(out io.Writer, report workspace.DependencyReport, reverse bool) {
	if len(report.Roots) == 0 {
		fmt.Fprintln(out, "No repositories in scope.")
		return
	}
	if report.Status != nil {
		printLegend(out)
	}
	style := statusStyle(out)
	title, arrow := "Dependencies  ·  consumer → dependency", "→ "
	if reverse {
		title, arrow = "Consumers  ·  dependency ← consumer", "← "
	}
	root := &treeLine{label: title}
	var line func(graph.Dependency, string) *treeLine
	line = func(d graph.Dependency, prefix string) *treeLine {
		t := &treeLine{label: prefix + d.Node.Path}
		result := report.Status[d.Node.Path]
		switch {
		case d.Cycle:
			t.label += style.color("31", "  ↺ cycle")
		case d.Shared:
			t.label += style.color("36", "  ↗ shared")
		case result.Err != nil:
			t.label += "  · status failed"
			t.note = result.Err.Error()
		case result.State != nil:
			t.label += "  " + style.compactHead(*result.State)
			t.note = style.matrix(result.State.Branches)
		}
		for _, child := range d.Children {
			t.children = append(t.children, line(child, arrow))
		}
		return t
	}
	for _, d := range report.Roots {
		root.children = append(root.children, line(d, ""))
	}
	printTree(out, root)
}
