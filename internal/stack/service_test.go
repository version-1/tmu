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
	executor := &fakeExecutor{responses: [][]string{{"58"}}}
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

func TestSetCountRejectsZero(t *testing.T) {
	store := config.NewStore(filepath.Join(t.TempDir(), "config.json"))
	service := NewService(&fakeExecutor{}, store, nil, "%9")
	if err := service.SetCount(0); err == nil {
		t.Fatal("SetCount(0) error = nil")
	}
}
