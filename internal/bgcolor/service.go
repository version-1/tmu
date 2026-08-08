package bgcolor

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/kyoh86/tmu/internal/tmux"
)

const (
	windowStyle       = "window-style"
	windowActiveStyle = "window-active-style"
)

type Service struct {
	executor tmux.Executor
	target   string
}

type styleState struct {
	local     string
	effective string
	localSet  bool
}

func NewService(executor tmux.Executor, target string) *Service {
	return &Service{executor: executor, target: target}
}

func Normalize(value string) (string, error) {
	hex := strings.TrimPrefix(value, "#")
	if len(hex) != 6 {
		return "", errors.New("background color must be exactly 6 hexadecimal digits, optionally prefixed with #")
	}
	for _, character := range hex {
		if !strings.ContainsRune("0123456789abcdefABCDEF", character) {
			return "", errors.New("background color must be exactly 6 hexadecimal digits, optionally prefixed with #")
		}
	}
	return "#" + strings.ToLower(hex), nil
}

func (s *Service) Set(ctx context.Context, color string) error {
	inactive, err := s.readStyle(ctx, windowStyle)
	if err != nil {
		return err
	}
	active, err := s.readStyle(ctx, windowActiveStyle)
	if err != nil {
		return err
	}

	if err := s.setStyle(ctx, windowStyle, inactive.withBackground(color)); err != nil {
		return fmt.Errorf("update %s: %w", windowStyle, err)
	}
	if err := s.setStyle(ctx, windowActiveStyle, active.withBackground(color)); err != nil {
		updateErr := fmt.Errorf("update %s: %w", windowActiveStyle, err)
		rollbackErr := errors.Join(
			s.rollbackStyle(ctx, windowActiveStyle, active),
			s.rollbackStyle(ctx, windowStyle, inactive),
		)
		if rollbackErr != nil {
			return errors.Join(updateErr, rollbackErr)
		}
		return updateErr
	}
	return nil
}

func (s *Service) rollbackStyle(ctx context.Context, option string, state styleState) error {
	if err := s.restoreStyle(ctx, option, state); err != nil {
		return fmt.Errorf("rollback %s: %w", option, err)
	}
	return nil
}

func (s *Service) readStyle(ctx context.Context, option string) (styleState, error) {
	local, err := s.executor.Execute(ctx, "show-options", "-w", "-qv", "-t", s.target, option)
	if err != nil {
		return styleState{}, fmt.Errorf("get local %s: %w", option, err)
	}
	switch len(local) {
	case 1:
		return styleState{local: local[0], effective: local[0], localSet: true}, nil
	case 0:
		// Continue below to materialize inherited foreground and attributes.
	default:
		return styleState{}, fmt.Errorf("get local %s: tmux returned an unexpected response", option)
	}

	effective, err := s.executor.Execute(ctx, "show-options", "-w", "-A", "-v", "-t", s.target, option)
	if err != nil {
		return styleState{}, fmt.Errorf("get inherited %s: %w", option, err)
	}
	if len(effective) != 1 {
		return styleState{}, fmt.Errorf("get inherited %s: tmux returned an unexpected response", option)
	}
	return styleState{effective: effective[0]}, nil
}

func (s *Service) setStyle(ctx context.Context, option, value string) error {
	_, err := s.executor.Execute(ctx, "set-option", "-w", "-t", s.target, option, value)
	return err
}

func (s *Service) restoreStyle(ctx context.Context, option string, state styleState) error {
	if state.localSet {
		return s.setStyle(ctx, option, state.local)
	}
	_, err := s.executor.Execute(ctx, "set-option", "-w", "-u", "-t", s.target, option)
	return err
}

func (s styleState) withBackground(color string) string {
	return s.effective + ",bg=" + color
}
