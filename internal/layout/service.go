package layout

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	"github.com/kyoh86/tmu/internal/config"
	"github.com/kyoh86/tmu/internal/tmux"
)

var validName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

type Service struct {
	executor tmux.Executor
	store    *config.Store
	target   string
}

func NewService(executor tmux.Executor, store *config.Store, target string) *Service {
	return &Service{executor: executor, store: store, target: target}
}

func (s *Service) Add(ctx context.Context, name string) error {
	if !validName.MatchString(name) {
		return errors.New("layout name must be 1-64 letters, numbers, dots, underscores, or hyphens")
	}
	lines, err := s.executor.Execute(ctx, "display-message", "-p", "-t", s.target, "-F", "#{window_layout}")
	if err != nil {
		return err
	}
	if len(lines) != 1 || lines[0] == "" {
		return errors.New("tmux did not return the current window layout")
	}
	cfg, err := s.store.Load()
	if err != nil {
		return err
	}
	cfg.Layouts[name] = lines[0]
	return s.store.Save(cfg)
}

func (s *Service) Apply(ctx context.Context, name string) error {
	cfg, err := s.store.Load()
	if err != nil {
		return err
	}
	value, ok := cfg.Layouts[name]
	if !ok {
		return fmt.Errorf("layout %q does not exist", name)
	}
	_, err = s.executor.Execute(ctx, "select-layout", "-t", s.target, value)
	return err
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
