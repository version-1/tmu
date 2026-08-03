package layout

import (
	"context"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/kyoh86/tmu/internal/config"
)

type fakeExecutor struct {
	responses [][]string
	calls     [][]string
}

func (f *fakeExecutor) Execute(_ context.Context, args ...string) ([]string, error) {
	f.calls = append(f.calls, append([]string(nil), args...))
	response := f.responses[0]
	f.responses = f.responses[1:]
	return response, nil
}

func TestApplyBuildsConfiguredLayout(t *testing.T) {
	store := config.NewStore(filepath.Join(t.TempDir(), "config.json"))
	configuration := config.Config{
		Version: config.CurrentVersion,
		Layouts: map[string]config.LayoutNode{
			"work": {
				Type:      config.NodeTypeSplit,
				Direction: config.DirectionHorizontal,
				Children: []config.LayoutNode{
					{Type: config.NodeTypePane, Name: "main"},
					{Type: config.NodeTypePane, Name: "side"},
				},
			},
		},
		StackCount: config.DefaultStackCount,
	}
	if err := store.Save(configuration); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	executor := &fakeExecutor{responses: [][]string{
		{"80x24"}, {"/work"}, {"%2"}, {"%2"}, {}, {}, {"%2"}, {"%3"}, {},
	}}
	service := NewService(executor, store, "%2")
	if err := service.Apply(context.Background(), "work"); err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	wantSplit := []string{
		"split-window", "-d", "-P", "-F", "#{pane_id}",
		"-c", "/work", "-t", "%2", "-h", "-l", "39",
	}
	if !reflect.DeepEqual(executor.calls[7], wantSplit) {
		t.Fatalf("split call = %q, want %q", executor.calls[7], wantSplit)
	}
}

func TestApplyRejectsInsufficientSizeBeforeReset(t *testing.T) {
	store := config.NewStore(filepath.Join(t.TempDir(), "config.json"))
	configuration := config.Config{
		Version: config.CurrentVersion,
		Layouts: map[string]config.LayoutNode{
			"work": {
				Type:      config.NodeTypeSplit,
				Direction: config.DirectionHorizontal,
				Children: []config.LayoutNode{
					{Type: config.NodeTypePane, Name: "one"},
					{Type: config.NodeTypePane, Name: "two"},
					{Type: config.NodeTypePane, Name: "three"},
				},
			},
		},
		StackCount: config.DefaultStackCount,
	}
	if err := store.Save(configuration); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	executor := &fakeExecutor{responses: [][]string{{"4x24"}}}
	service := NewService(executor, store, "%2")
	err := service.Apply(context.Background(), "work")
	if err == nil || !strings.Contains(err.Error(), "at least 5 cells") {
		t.Fatalf("Apply() error = %v", err)
	}
	if len(executor.calls) != 1 {
		t.Fatalf("Apply() made %d tmux calls, want 1", len(executor.calls))
	}
}

func TestResetKeepsCurrentPane(t *testing.T) {
	executor := &fakeExecutor{responses: [][]string{{"%2"}, {"%1", "%2", "%3"}, {}, {}, {}, {}}}
	service := NewService(executor, config.NewStore(filepath.Join(t.TempDir(), "config.json")), "%9")
	if err := service.Reset(context.Background()); err != nil {
		t.Fatalf("Reset() error = %v", err)
	}
	wantFirstKill := []string{"kill-pane", "-t", "%1"}
	wantSecondKill := []string{"kill-pane", "-t", "%3"}
	if !reflect.DeepEqual(executor.calls[2], wantFirstKill) || !reflect.DeepEqual(executor.calls[3], wantSecondKill) {
		t.Fatalf("Reset() calls = %q", executor.calls)
	}
}
