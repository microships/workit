package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/microships/workit/internal/workspace"
)

type palette bool

func statusStyle(out io.Writer) palette {
	file, ok := out.(*os.File)
	if !ok || os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func (p palette) color(code, text string) string {
	if !p {
		return text
	}
	return "\x1b[" + code + "m" + text + "\x1b[0m"
}

func printLegend(out io.Writer) {
	fmt.Fprintln(out, "Git  ·  main and stage vs cached origin  ·  stage/main compares stage to main")
	fmt.Fprintln(out, "       = synced   ↑ ahead   ↓ behind   — missing   ! no visible common ancestor")
	fmt.Fprintln(out)
}

func delta(ahead, behind int, unrelated bool) string {
	if ahead == 0 && behind == 0 {
		return "="
	}
	var text string
	if unrelated {
		text = "!"
	}
	if ahead > 0 {
		text += fmt.Sprintf("↑%d", ahead)
	}
	if behind > 0 {
		text += fmt.Sprintf("↓%d", behind)
	}
	return text
}

func comparisons(b workspace.BranchMatrix) (main, stage, local, origin string) {
	branch := func(c workspace.Comparison) string {
		switch {
		case c.Left && c.Right:
			return delta(c.Ahead, c.Behind, c.Unrelated)
		case c.Left:
			return "local only"
		case c.Right:
			return "origin only"
		default:
			return "—"
		}
	}
	between := func(c workspace.Comparison) string {
		if !c.Left || !c.Right {
			return "—"
		}
		return delta(c.Ahead, c.Behind, c.Unrelated)
	}
	return branch(b.Main), branch(b.Stage), between(b.Local), between(b.Origin)
}

func (style palette) matrix(b workspace.BranchMatrix) string {
	main, stage, local, origin := comparisons(b)
	// Pad before adding ANSI escapes so columns stay aligned in a terminal.
	cell := func(value string, width int) string {
		code := "33"
		switch {
		case value == "=":
			code = "32"
		case value == "—":
			code = "2"
		case strings.HasPrefix(value, "!") || strings.Contains(value, "↓"):
			code = "31"
		}
		return style.color(code, fmt.Sprintf("%-*s", width, value))
	}
	return fmt.Sprintf("main %s │ stage %s │ stage/main  local %s origin %s",
		cell(main, 4), cell(stage, 4), cell(local, 4), cell(origin, 0))
}

func (style palette) compactHead(s workspace.RepoState) string {
	head := "@" + s.Branch
	switch {
	case !s.HasCommit:
		head += " (no commits)"
	case s.Branch == "(detached)":
		head = "detached"
	case s.Upstream == "":
		head += " (no upstream)"
	case !s.HasComparison:
		head += " (unavailable " + s.Upstream + ")"
	case (s.Branch != "main" && s.Branch != "stage") || s.Upstream != "origin/"+s.Branch:
		head += " " + delta(s.Ahead, s.Behind, s.Unrelated) + " " + s.Upstream
	}

	head = style.color("36", head)
	conflicts := "conflicts"
	if s.Conflicts == 1 {
		conflicts = "conflict"
	}
	var changes []string
	for _, item := range []struct {
		count int
		name  string
	}{{s.Conflicts, conflicts}, {s.Staged, "staged"}, {s.Unstaged, "unstaged"}, {s.Untracked, "untracked"}} {
		if item.count > 0 {
			changes = append(changes, fmt.Sprintf("%d %s", item.count, item.name))
		}
	}
	if len(changes) == 0 {
		return head + style.color("2", " · clean")
	}
	code := "33"
	if s.Conflicts > 0 {
		code = "31"
	}
	return head + " · " + style.color(code, strings.Join(changes, "  "))
}
