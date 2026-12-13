package git

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"github.com/microships/workit/internal/workspace"
)

// Inspect reads the branch tips once, independent of HEAD and upstream config.
// Use their object IDs for all comparisons so a concurrent ref update can't
// change one half of the matrix. No checkout or fetch is needed.
func (Client) Inspect(ctx context.Context, directory string) (workspace.RepoState, error) {
	state, err := inspectHead(ctx, directory)
	if err != nil {
		return state, err
	}
	const (
		main        = "refs/heads/main"
		stage       = "refs/heads/stage"
		originMain  = "refs/remotes/origin/main"
		originStage = "refs/remotes/origin/stage"
	)
	raw, err := command(ctx, directory, "for-each-ref", "--format=%(refname) %(objectname)", main, stage, originMain, originStage)
	if err != nil {
		return state, err
	}
	refs := make(map[string]string)
	for _, line := range strings.Split(raw, "\n") {
		name, oid, ok := strings.Cut(line, " ")
		if ok {
			refs[name] = oid
		}
	}
	b := &state.Branches
	cache := make(map[[2]string]workspace.Comparison)
	for _, pair := range []struct {
		left, right string
		out         *workspace.Comparison
	}{
		{main, originMain, &b.Main},
		{stage, originStage, &b.Stage},
		{stage, main, &b.Local},
		{originStage, originMain, &b.Origin},
	} {
		key := [2]string{refs[pair.left], refs[pair.right]}
		diff, ok := cache[key]
		if !ok {
			diff, err = compare(ctx, directory, key[0], key[1])
			if err != nil {
				return state, fmt.Errorf("%s vs %s: %w", pair.left, pair.right, err)
			}
			cache[key] = diff
		}
		*pair.out = diff
	}
	return state, nil
}

func compare(ctx context.Context, directory, left, right string) (workspace.Comparison, error) {
	diff := workspace.Comparison{Left: left != "", Right: right != ""}
	if !diff.Left || !diff.Right || left == right {
		return diff, nil
	}
	raw, err := command(ctx, directory, "rev-list", "--left-right", "--count", left+"..."+right)
	if err != nil {
		return diff, err
	}
	fields := strings.Fields(raw)
	if len(fields) != 2 {
		return diff, fmt.Errorf("unexpected git rev-list counts %q", raw)
	}
	if diff.Ahead, err = strconv.Atoi(fields[0]); err != nil {
		return diff, err
	}
	if diff.Behind, err = strconv.Atoi(fields[1]); err != nil {
		return diff, err
	}
	if diff.Ahead > 0 && diff.Behind > 0 {
		diff.Unrelated, err = unrelated(ctx, directory, left, right)
	}
	return diff, err
}

func unrelated(ctx context.Context, directory, left, right string) (bool, error) {
	_, err := command(ctx, directory, "merge-base", left, right)
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return true, nil
	}
	return false, err
}
