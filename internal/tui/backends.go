package tui

import (
	"context"
	"fmt"

	"github.com/kyoh86/tmu/internal/tmux"
)

type SessionBackend struct{ Repository *tmux.Repository }

func (b SessionBackend) Load(ctx context.Context) ([]Item, error) {
	sessions, err := b.Repository.Sessions(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]Item, 0, len(sessions))
	for _, session := range sessions {
		items = append(items, Item{ID: session.ID, Label: session.Name, Detail: fmt.Sprintf("attached=%t", session.Attached), Active: session.Attached, Activate: session.ID})
	}
	return items, nil
}
func (b SessionBackend) Create(ctx context.Context, name string) error {
	return b.Repository.CreateSession(ctx, name)
}
func (b SessionBackend) Activate(ctx context.Context, target string) error {
	return b.Repository.SwitchSession(ctx, target)
}
func (b SessionBackend) Delete(ctx context.Context, target string) error {
	return b.Repository.DeleteSession(ctx, target)
}
func (SessionBackend) Rename(context.Context, string, string) error { return nil }
func (SessionBackend) CanRename() bool                              { return false }

type WindowBackend struct{ Repository *tmux.Repository }

func (b WindowBackend) Load(ctx context.Context) ([]Item, error) {
	windows, err := b.Repository.Windows(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]Item, 0, len(windows))
	for _, window := range windows {
		items = append(items, Item{
			ID:       window.ID,
			Label:    window.Name,
			Detail:   fmt.Sprintf("%s:%d", window.Session, window.Index),
			Active:   window.Active,
			Activate: fmt.Sprintf("%s:%d", window.Session, window.Index),
		})
	}
	return items, nil
}
func (b WindowBackend) Create(ctx context.Context, name string) error {
	return b.Repository.CreateWindow(ctx, name)
}
func (b WindowBackend) Activate(ctx context.Context, target string) error {
	return b.Repository.SelectWindow(ctx, target)
}
func (b WindowBackend) Delete(ctx context.Context, target string) error {
	return b.Repository.DeleteWindow(ctx, target)
}
func (b WindowBackend) Rename(ctx context.Context, target, name string) error {
	return b.Repository.RenameWindow(ctx, target, name)
}
func (WindowBackend) CanRename() bool { return true }
