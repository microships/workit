package workspace

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"

	"github.com/microships/workit/internal/graph"
)

func (s Service) Edge(ctx context.Context, directory, from, to string, remove bool, options Options) (Plan, []Result, error) {
	return s.writeScope(directory, options.DryRun, func(root string, i graph.Index, raw []byte, selected graph.Node) (Plan, []Result, error) {
		plan := Plan{Root: root, Selected: selected, Destructive: remove}
		source, err := i.ResolveRepo(from)
		if err != nil {
			return plan, nil, err
		}
		if !graph.Within(selected.Path, source.Path) {
			return plan, nil, fmt.Errorf("consumer %s is outside scope %s", source.Path, selected.Path)
		}
		target, err := i.ResolveRepo(to)
		if err != nil {
			return plan, nil, err
		}
		edge := graph.Edge{From: source.Path, To: target.Path}
		action := "add edge → "
		if remove {
			pos := slices.Index(i.Edges, edge)
			if pos < 0 {
				return plan, nil, fmt.Errorf("no edge %s → %s", edge.From, edge.To)
			}
			i.Edges = slices.Delete(i.Edges, pos, pos+1)
			action = "remove edge → "
		} else {
			i.Edges = append(i.Edges, edge)
		}
		if err := i.Validate(); err != nil {
			return plan, nil, err
		}
		step := Step{Node: source, Action: action + target.Path}
		plan.Steps = []Step{step}
		if err := approve(plan, options); err != nil || options.DryRun {
			return plan, nil, err
		}
		if err := ctx.Err(); err != nil {
			return plan, nil, err
		}
		if err := s.Store.Save(root, i, raw); err != nil {
			return plan, nil, err
		}
		return plan, []Result{{Step: step}}, nil
	})
}

func (s Service) inspect(ctx context.Context, root string, step Step) Result {
	result := Result{Step: step}
	result.Err = s.identity(ctx, root, step.Node)
	if result.Err == nil {
		state, err := s.Git.Inspect(ctx, filepath.Join(root, filepath.FromSlash(step.Node.Path)))
		result.State, result.Err = &state, err
	}
	return result
}

type DependencyReport struct {
	Roots  []graph.Dependency
	Status map[string]Result
}

func (s Service) Graph(ctx context.Context, directory, focus string, reverse, status bool) (DependencyReport, error) {
	root, i, _, selected, err := s.locate(directory)
	if err != nil {
		return DependencyReport{}, err
	}
	if focus != "" {
		selected, err = i.ResolveRepo(focus)
		if err != nil {
			return DependencyReport{}, err
		}
	}
	report := DependencyReport{Roots: i.Dependencies(selected, reverse)}
	if !status {
		return report, nil
	}
	report.Status = make(map[string]Result)
	var failures []error
	var inspect func([]graph.Dependency)
	inspect = func(deps []graph.Dependency) {
		for _, d := range deps {
			if ctx.Err() != nil {
				return
			}
			if d.Shared || d.Cycle {
				continue
			}
			result := s.inspect(ctx, root, Step{Action: "status", Node: d.Node})
			report.Status[d.Node.Path] = result
			if result.Err != nil {
				failures = append(failures, fmt.Errorf("%s: %w", d.Node.Path, result.Err))
			}
			inspect(d.Children)
		}
	}
	inspect(report.Roots)
	return report, errors.Join(append(failures, ctx.Err())...)
}
