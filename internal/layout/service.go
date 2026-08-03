package layout

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/kyoh86/tmu/internal/config"
	"github.com/kyoh86/tmu/internal/tmux"
)

type Service struct {
	executor tmux.Executor
	store    *config.Store
	target   string
}

func NewService(executor tmux.Executor, store *config.Store, target string) *Service {
	return &Service{executor: executor, store: store, target: target}
}

func (s *Service) Apply(ctx context.Context, name string) error {
	cfg, err := s.store.Load()
	if err != nil {
		return err
	}
	root, ok := cfg.Layouts[name]
	if !ok {
		return fmt.Errorf("layout %q is not defined in the tmu config", name)
	}
	width, height, err := s.windowSize(ctx)
	if err != nil {
		return err
	}
	plan, err := BuildPlan(name, root, width, height)
	if err != nil {
		return err
	}
	workingDirectory, err := singleLine(s.executor.Execute(ctx, "display-message", "-p", "-t", s.target, "-F", "#{pane_current_path}"))
	if err != nil {
		return err
	}
	if err := s.Reset(ctx); err != nil {
		return err
	}
	mainPane, err := singleLine(s.executor.Execute(ctx, "display-message", "-p", "-t", s.target, "-F", "#{pane_id}"))
	if err != nil {
		return err
	}
	if err := s.applyPlan(ctx, mainPane, workingDirectory, plan); err != nil {
		return fmt.Errorf("apply layout %q: %w", name, err)
	}
	_, err = s.executor.Execute(ctx, "select-pane", "-t", mainPane)
	return err
}

func (s *Service) windowSize(ctx context.Context) (int, int, error) {
	value, err := singleLine(s.executor.Execute(ctx, "display-message", "-p", "-t", s.target, "-F", "#{window_width}x#{window_height}"))
	if err != nil {
		return 0, 0, err
	}
	var width int
	var height int
	if _, err := fmt.Sscanf(value, "%dx%d", &width, &height); err != nil {
		return 0, 0, fmt.Errorf("parse window size %q: %w", value, err)
	}
	return width, height, nil
}

func (s *Service) applyPlan(ctx context.Context, target, workingDirectory string, plan Plan) error {
	if plan.Type == config.NodeTypePane {
		return nil
	}
	paneIDs := make([]string, len(plan.Children))
	paneIDs[0] = target
	for index := len(plan.Children) - 1; index >= 1; index-- {
		child := plan.Children[index]
		direction := "-h"
		size := child.Width
		if plan.Direction == config.DirectionVertical {
			direction = "-v"
			size = child.Height
		}
		paneID, err := singleLine(s.executor.Execute(
			ctx,
			"split-window", "-d", "-P", "-F", "#{pane_id}",
			"-c", workingDirectory,
			"-t", target,
			direction, "-l", strconv.Itoa(size),
		))
		if err != nil {
			return fmt.Errorf("create pane for child %d: %w", index, err)
		}
		paneIDs[index] = paneID
	}
	for index, child := range plan.Children {
		if err := s.applyPlan(ctx, paneIDs[index], workingDirectory, child); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) Reset(ctx context.Context) error {
	current, err := singleLine(s.executor.Execute(ctx, "display-message", "-p", "-t", s.target, "-F", "#{pane_id}"))
	if err != nil {
		return err
	}
	panes, err := s.executor.Execute(ctx, "list-panes", "-t", s.target, "-F", "#{pane_id}")
	if err != nil {
		return err
	}
	for _, pane := range panes {
		if pane == current {
			continue
		}
		if _, err := s.executor.Execute(ctx, "kill-pane", "-t", pane); err != nil {
			return fmt.Errorf("close pane %s: %w", pane, err)
		}
	}
	if _, err := s.executor.Execute(ctx, "set-option", "-p", "-u", "-t", current, "@tmu_stack_member"); err != nil {
		return fmt.Errorf("clear stack pane metadata: %w", err)
	}
	if _, err := s.executor.Execute(ctx, "set-option", "-w", "-u", "-t", current, "@tmu_focus_pane"); err != nil {
		return fmt.Errorf("clear stack window metadata: %w", err)
	}
	return nil
}

func singleLine(lines []string, err error) (string, error) {
	if err != nil {
		return "", err
	}
	if len(lines) != 1 || lines[0] == "" {
		return "", errors.New("tmux returned an unexpected response")
	}
	return lines[0], nil
}
