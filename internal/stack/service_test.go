package stack

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kyoh86/tmu/internal/config"
	"github.com/kyoh86/tmu/internal/layout"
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

func TestBuildRejectsInsufficientHeightBeforeReset(t *testing.T) {
	executor := &fakeExecutor{responses: [][]string{{"120x58"}}}
	store := config.NewStore(filepath.Join(t.TempDir(), "config.json"))
	service := NewService(executor, store, layout.NewService(executor, store, "%9"), "%9")
	err := service.Build(context.Background(), 30)
	if err == nil || !strings.Contains(err.Error(), "at least 59") {
		t.Fatalf("Build() error = %v", err)
	}
	if len(executor.calls) != 1 {
		t.Fatalf("Build() made %d calls, want 1", len(executor.calls))
	}
}

func TestBuildRejectsInsufficientWidthBeforeReset(t *testing.T) {
	executor := &fakeExecutor{responses: [][]string{{"19x80"}}}
	store := config.NewStore(filepath.Join(t.TempDir(), "config.json"))
	service := NewService(executor, store, layout.NewService(executor, store, "%9"), "%9")
	err := service.Build(context.Background(), 30)
	if err == nil || !strings.Contains(err.Error(), "width of at least 20") {
		t.Fatalf("Build() error = %v", err)
	}
	if len(executor.calls) != 1 {
		t.Fatalf("Build() made %d calls, want 1", len(executor.calls))
	}
}

func TestBuildClearsStaleStackRoleBeforeSplitting(t *testing.T) {
	executor := &fakeExecutor{responses: [][]string{
		{"120x80"}, {"%9"}, {"%9"}, {}, {}, {"%9"},
		{"%10"}, {"%11"}, {}, {}, {}, {"%12"}, {"%13"}, {"%14"}, {},
	}}
	store := config.NewStore(filepath.Join(t.TempDir(), "config.json"))
	service := NewService(executor, store, layout.NewService(executor, store, "%9"), "%9")
	if err := service.Build(context.Background(), 1); err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	got := strings.Join(executor.calls[3], " ")
	want := "set-option -p -u -t %9 @tmu_stack_member"
	if got != want {
		t.Fatalf("stale role command = %q, want %q", got, want)
	}
}

func TestSetCountRejectsZero(t *testing.T) {
	store := config.NewStore(filepath.Join(t.TempDir(), "config.json"))
	service := NewService(&fakeExecutor{}, store, nil, "%9")
	if err := service.SetCount(0); err == nil {
		t.Fatal("SetCount(0) error = nil")
	}
}

func TestSetCountRejectsExcessiveValue(t *testing.T) {
	store := config.NewStore(filepath.Join(t.TempDir(), "config.json"))
	service := NewService(&fakeExecutor{}, store, nil, "%9")
	if err := service.SetCount(1001); err == nil {
		t.Fatal("SetCount(1001) error = nil")
	}
}
