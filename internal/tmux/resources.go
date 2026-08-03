package tmux

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

type Session struct {
	ID       string
	Name     string
	Attached bool
	Current  bool
}

type Window struct {
	ID      string
	Index   int
	Name    string
	Active  bool
	Session string
}

type Repository struct {
	executor Executor
	client   string
	pane     string
}

func NewRepository(executor Executor, client, pane string) *Repository {
	return &Repository{executor: executor, client: client, pane: pane}
}

func (r *Repository) Sessions(ctx context.Context) ([]Session, error) {
	currentLines, err := r.executor.Execute(ctx, "display-message", "-p", "-t", r.pane, "-F", "#{session_id}")
	if err != nil {
		return nil, err
	}
	if len(currentLines) != 1 {
		return nil, fmt.Errorf("unexpected current session response")
	}
	currentID := currentLines[0]
	lines, err := r.executor.Execute(ctx, "list-sessions", "-F", "#{session_id}\t#{session_name}\t#{session_attached}")
	if err != nil {
		return nil, err
	}
	sessions := make([]Session, 0, len(lines))
	for _, line := range lines {
		fields := strings.Split(line, "\t")
		if len(fields) != 3 {
			return nil, fmt.Errorf("unexpected session record %q", line)
		}
		sessions = append(sessions, Session{ID: fields[0], Name: fields[1], Attached: fields[2] != "0", Current: fields[0] == currentID})
	}
	return sessions, nil
}

func (r *Repository) CreateSession(ctx context.Context, name string) error {
	_, err := r.executor.Execute(ctx, "new-session", "-d", "-s", name)
	return err
}

func (r *Repository) SwitchSession(ctx context.Context, target string) error {
	if r.client == "" {
		return fmt.Errorf("cannot switch tmux client: invoking terminal could not be resolved")
	}
	args := []string{"switch-client", "-c", r.client, "-t", target}
	_, err := r.executor.Execute(ctx, args...)
	return err
}

func (r *Repository) DeleteSession(ctx context.Context, target string) error {
	_, err := r.executor.Execute(ctx, "kill-session", "-t", target)
	return err
}

func (r *Repository) Windows(ctx context.Context) ([]Window, error) {
	session, err := r.currentSession(ctx)
	if err != nil {
		return nil, err
	}
	lines, err := r.executor.Execute(ctx, "list-windows", "-t", session, "-F", "#{window_id}\t#{window_index}\t#{window_name}\t#{window_active}\t#{session_name}")
	if err != nil {
		return nil, err
	}
	windows := make([]Window, 0, len(lines))
	for _, line := range lines {
		fields := strings.Split(line, "\t")
		if len(fields) != 5 {
			return nil, fmt.Errorf("unexpected window record %q", line)
		}
		index, err := strconv.Atoi(fields[1])
		if err != nil {
			return nil, fmt.Errorf("parse window index %q: %w", fields[1], err)
		}
		windows = append(windows, Window{ID: fields[0], Index: index, Name: fields[2], Active: fields[3] == "1", Session: fields[4]})
	}
	return windows, nil
}

func (r *Repository) CreateWindow(ctx context.Context, name string) error {
	session, err := r.currentSession(ctx)
	if err != nil {
		return err
	}
	_, err = r.executor.Execute(ctx, "new-window", "-t", session+":", "-n", name)
	return err
}

func (r *Repository) SelectWindow(ctx context.Context, target string) error {
	return r.SwitchSession(ctx, target)
}

func (r *Repository) DeleteWindow(ctx context.Context, target string) error {
	_, err := r.executor.Execute(ctx, "kill-window", "-t", target)
	return err
}

func (r *Repository) RenameWindow(ctx context.Context, target, name string) error {
	_, err := r.executor.Execute(ctx, "rename-window", "-t", target, name)
	return err
}

func (r *Repository) currentSession(ctx context.Context) (string, error) {
	lines, err := r.executor.Execute(ctx, "display-message", "-p", "-t", r.pane, "-F", "#{session_name}")
	if err != nil {
		return "", err
	}
	if len(lines) != 1 || lines[0] == "" {
		return "", fmt.Errorf("unexpected current session response")
	}
	return lines[0], nil
}
