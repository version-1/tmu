package layout

import (
	"context"
	"path/filepath"
	"reflect"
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

func TestAddAndApply(t *testing.T) {
	executor := &fakeExecutor{responses: [][]string{{"layout-data"}, {}}}
	store := config.NewStore(filepath.Join(t.TempDir(), "config.json"))
	service := NewService(executor, store, "%9")
	if err := service.Add(context.Background(), "work"); err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	if err := service.Apply(context.Background(), "work"); err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	want := []string{"select-layout", "-t", "%9", "layout-data"}
	if !reflect.DeepEqual(executor.calls[1], want) {
		t.Fatalf("Apply() call = %q, want %q", executor.calls[1], want)
	}
}

func TestResetKeepsCurrentPane(t *testing.T) {
	executor := &fakeExecutor{responses: [][]string{{"%2"}, {"%1", "%2", "%3"}, {}, {}}}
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
