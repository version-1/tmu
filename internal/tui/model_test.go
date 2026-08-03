package tui

import (
	"context"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

type fakeBackend struct {
	activated string
}

func (b *fakeBackend) Load(context.Context) ([]Item, error) {
	return []Item{{ID: "$1", Label: "work", Activate: "$1"}}, nil
}
func (*fakeBackend) Create(context.Context, string) error { return nil }
func (b *fakeBackend) Activate(_ context.Context, target string) error {
	b.activated = target
	return nil
}
func (*fakeBackend) Delete(context.Context, string) error         { return nil }
func (*fakeBackend) Rename(context.Context, string, string) error { return nil }
func (*fakeBackend) CanRename() bool                              { return false }

func TestActivateQuitsAfterSwitch(t *testing.T) {
	backend := &fakeBackend{}
	model := NewModel(context.Background(), "Sessions", backend)
	model.items = []Item{{ID: "$1", Label: "work", Activate: "$1"}}

	updated, command := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if command == nil {
		t.Fatal("Update() command = nil")
	}
	message := command()
	updated, quit := updated.Update(message)
	if backend.activated != "$1" {
		t.Fatalf("Activate() target = %q", backend.activated)
	}
	if quit == nil {
		t.Fatalf("activation did not return a quit command: %#v", updated)
	}
}
