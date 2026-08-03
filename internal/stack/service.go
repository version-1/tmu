package stack

import (
	"context"
	"errors"
	"fmt"

	"github.com/kyoh86/tmu/internal/config"
	"github.com/kyoh86/tmu/internal/layout"
	"github.com/kyoh86/tmu/internal/tmux"
)

const DefaultCount = 30

const (
	maximumStackCount  = 1000
	minimumWindowWidth = 20
)

type Service struct {
	executor tmux.Executor
	store    *config.Store
	resetter *layout.Service
	target   string
}

func NewService(executor tmux.Executor, store *config.Store, resetter *layout.Service, target string) *Service {
	return &Service{executor: executor, store: store, resetter: resetter, target: target}
}

func (s *Service) Count() (int, error) {
	cfg, err := s.store.Load()
	if err != nil {
		return 0, err
	}
	return cfg.StackCount, nil
}

func (s *Service) SetCount(count int) error {
	if err := validateCount(count); err != nil {
		return err
	}
	cfg, err := s.store.Load()
	if err != nil {
		return err
	}
	cfg.StackCount = count
	return s.store.Save(cfg)
}

func (s *Service) Build(ctx context.Context, count int) error {
	if err := validateCount(count); err != nil {
		return err
	}
	sizeText, err := one(s.executor.Execute(ctx, "display-message", "-p", "-t", s.target, "-F", "#{window_width}x#{window_height}"))
	if err != nil {
		return err
	}
	var width int
	var height int
	if _, err := fmt.Sscanf(sizeText, "%dx%d", &width, &height); err != nil {
		return fmt.Errorf("parse window size %q: %w", sizeText, err)
	}
	if width < minimumWindowWidth {
		return fmt.Errorf("stack workspace needs a window width of at least %d (current: %d)", minimumWindowWidth, width)
	}
	maximumForHeight := (height + 1) / 2
	if count > maximumForHeight {
		minimumHeight := count*2 - 1
		return fmt.Errorf("stack count %d needs a window height of at least %d (current: %d); lower it with tmu stack count <n>", count, minimumHeight, height)
	}
	if err := s.resetter.Reset(ctx); err != nil {
		return err
	}
	mainPane, err := one(s.executor.Execute(ctx, "display-message", "-p", "-t", s.target, "-F", "#{pane_id}"))
	if err != nil {
		return err
	}
	if _, err := s.executor.Execute(ctx, "set-option", "-p", "-u", "-t", mainPane, "@tmu_stack_member"); err != nil {
		return fmt.Errorf("clear stale stack role: %w", err)
	}

	focusPane, err := s.split(ctx, mainPane, "-h", "-p", "45")
	if err != nil {
		return err
	}
	stackPane, err := s.split(ctx, focusPane, "-h", "-p", "35")
	if err != nil {
		return err
	}
	if err := s.markStackMember(ctx, focusPane); err != nil {
		return err
	}
	if err := s.markStackMember(ctx, stackPane); err != nil {
		return err
	}
	if _, err := s.executor.Execute(ctx, "set-option", "-w", "-t", mainPane, "@tmu_focus_pane", focusPane); err != nil {
		return fmt.Errorf("record focus pane: %w", err)
	}
	subLeft, err := s.split(ctx, mainPane, "-v", "-p", "30")
	if err != nil {
		return err
	}
	subMiddle, err := s.split(ctx, subLeft, "-h", "-p", "66")
	if err != nil {
		return err
	}
	if _, err := s.split(ctx, subMiddle, "-h", "-p", "50"); err != nil {
		return err
	}
	for range count - 1 {
		pane, err := s.split(ctx, stackPane, "-v", "-l", "1")
		if err != nil {
			return fmt.Errorf("create stack pane: %w", err)
		}
		if err := s.markStackMember(ctx, pane); err != nil {
			return err
		}
	}
	_, err = s.executor.Execute(ctx, "select-pane", "-t", mainPane)
	return err
}

func validateCount(count int) error {
	if count < 1 {
		return errors.New("stack count must be at least 1")
	}
	if count > maximumStackCount {
		return fmt.Errorf("stack count must not exceed %d", maximumStackCount)
	}
	return nil
}

// Focus swaps the invoking stack member into the persistent focus area.
func (s *Service) Focus(ctx context.Context) error {
	member, err := one(s.executor.Execute(ctx, "show-options", "-p", "-t", s.target, "-v", "@tmu_stack_member"))
	if err != nil || member != "1" {
		return errors.New("the current pane is not a stack or focus pane")
	}
	focusPane, err := one(s.executor.Execute(ctx, "show-options", "-w", "-t", s.target, "-v", "@tmu_focus_pane"))
	if err != nil {
		return errors.New("this window is not a tmu stack workspace")
	}
	if focusPane == s.target {
		return nil
	}
	if _, err := s.executor.Execute(ctx, "swap-pane", "-s", s.target, "-t", focusPane); err != nil {
		return fmt.Errorf("move pane into focus area: %w", err)
	}
	if _, err := s.executor.Execute(ctx, "set-option", "-w", "-t", s.target, "@tmu_focus_pane", s.target); err != nil {
		return fmt.Errorf("update focus pane: %w", err)
	}
	return nil
}

func (s *Service) markStackMember(ctx context.Context, pane string) error {
	if _, err := s.executor.Execute(ctx, "set-option", "-p", "-t", pane, "@tmu_stack_member", "1"); err != nil {
		return fmt.Errorf("mark stack pane %s: %w", pane, err)
	}
	return nil
}

func (s *Service) split(ctx context.Context, target string, splitArgs ...string) (string, error) {
	args := []string{"split-window", "-d", "-P", "-F", "#{pane_id}", "-t", target}
	args = append(args, splitArgs...)
	return one(s.executor.Execute(ctx, args...))
}

func one(lines []string, err error) (string, error) {
	if err != nil {
		return "", err
	}
	if len(lines) != 1 || lines[0] == "" {
		return "", errors.New("tmux returned an unexpected response")
	}
	return lines[0], nil
}
