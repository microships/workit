package cli

import (
	"errors"
	"strings"
	"testing"

	"github.com/microships/workit/internal/graph"
	"github.com/microships/workit/internal/workspace"
)

func TestRepoStatusIndicators(t *testing.T) {
	for _, test := range []struct {
		name string
		edit func(*workspace.RepoState)
		want string
	}{
		{"synced", func(*workspace.RepoState) {}, "head ✅ synced (main → origin/main) | stage ✅ no changes | conflicts ✅ none"},
		{"ahead and staged", func(s *workspace.RepoState) { s.Ahead, s.Staged = 2, 1 }, "head ⬆️ ahead 2 (main → origin/main) | stage ☑️ 1 staged | conflicts ✅ none"},
		{"behind and untracked", func(s *workspace.RepoState) { s.Behind, s.Untracked = 3, 1 }, "head ⬇️ behind 3 (main → origin/main) | stage ⚠️ 1 untracked | conflicts ✅ none"},
		{"diverged and dirty", func(s *workspace.RepoState) {
			s.Ahead, s.Behind, s.Staged, s.Unstaged, s.Untracked, s.Conflicts = 1, 2, 3, 4, 5, 6
		}, "head ↔️ unsynced (+1 −2) (main → origin/main) | stage ☑️ 3 staged ⚠️ 4 unstaged, 5 untracked | conflicts ⚠️ 6"},
		{"unrelated", func(s *workspace.RepoState) { s.Ahead, s.Behind, s.Unrelated = 1, 1, true }, "head ↔️ no common ancestor visible"},
		{"detached", func(s *workspace.RepoState) { s.Branch, s.Upstream = "(detached)", "" }, "head ⚠️ detached"},
		{"unborn", func(s *workspace.RepoState) { s.HasCommit = false }, "head ⚠️ no commits"},
		{"no upstream", func(s *workspace.RepoState) { s.Upstream = "" }, "head ⚠️ no upstream (main)"},
		{"missing upstream ref", func(s *workspace.RepoState) { s.HasComparison = false }, "head ⚠️ upstream unavailable (main → origin/main)"},
	} {
		t.Run(test.name, func(t *testing.T) {
			state := workspace.RepoState{Branch: "main", Upstream: "origin/main", HasCommit: true, HasComparison: true}
			test.edit(&state)
			if got := repoStatus(state); !strings.HasPrefix(got, test.want) {
				t.Fatalf("got %q, want prefix %q", got, test.want)
			}
		})
	}
}

func TestCompactStatusAndMatrix(t *testing.T) {
	s := workspace.RepoState{
		HasCommit: true, Branch: "feature", Upstream: "origin/feature", HasComparison: true,
		Ahead: 2, Behind: 1, Conflicts: 1, Staged: 1, Unstaged: 3, Untracked: 4,
		Branches: workspace.BranchMatrix{
			Main:   workspace.Comparison{Left: true, Right: true, Behind: 2},
			Stage:  workspace.Comparison{Left: true, Right: true, Ahead: 3, Behind: 1},
			Local:  workspace.Comparison{Left: true, Right: true, Ahead: 1},
			Origin: workspace.Comparison{Left: true, Right: true},
		},
	}
	plain := palette(false)
	if got := plain.compactHead(s); got != "@feature ↑2↓1 origin/feature · 1 conflict  1 staged  3 unstaged  4 untracked" {
		t.Fatal(got)
	}
	if got := plain.matrix(s.Branches); got != "main ↓2   │ stage ↑3↓1 │ stage/main  local ↑1   origin =" {
		t.Fatal(got)
	}
	s.Branches.Main.Right = false
	s.Branches.Stage.Left = false
	s.Branches.Local.Left = false
	s.Branches.Origin.Right = false
	if got := plain.matrix(s.Branches); got != "main local only │ stage origin only │ stage/main  local —    origin —" {
		t.Fatal(got)
	}
	if delta(1, 2, true) != "!↑1↓2" {
		t.Fatal("unrelated history missing marker")
	}
}

func TestGraphStatusKeepsTreeConnectorsAndNoEscapeSequencesInPipes(t *testing.T) {
	var out strings.Builder
	lib := graph.Node{Path: "lib", Kind: graph.Workstation}
	app := graph.Node{Path: "app", Kind: graph.Workstation}
	report := workspace.DependencyReport{
		Roots: []graph.Dependency{{Node: app, Children: []graph.Dependency{{Node: lib}}}},
		Status: map[string]workspace.Result{
			"app": {State: &workspace.RepoState{Branch: "main", HasCommit: true, Upstream: "origin/main", HasComparison: true, Branches: workspace.BranchMatrix{Main: workspace.Comparison{Left: true, Right: true}}}},
			"lib": {Err: errors.New("missing checkout")},
		},
	}
	printGraphTree(&out, report, false)
	want := "└── app  @main · clean\n    │ main =    │ stage —    │ stage/main  local —    origin —\n    └── → lib  · status failed\n          missing checkout\n"
	if !strings.HasSuffix(out.String(), want) || strings.Contains(out.String(), "\x1b") {
		t.Fatal(out.String())
	}
}
