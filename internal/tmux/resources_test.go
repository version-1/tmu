package tmux

import (
	"context"
	"strings"
	"testing"
)

type recordingExecutor struct{ calls [][]string }

func (e *recordingExecutor) Execute(_ context.Context, args ...string) ([]string, error) {
	e.calls = append(e.calls, append([]string(nil), args...))
	return nil, nil
}

func TestSwitchSessionRequiresInvokingClient(t *testing.T) {
	executor := &recordingExecutor{}
	repository := NewRepository(executor, "", "%5")
	err := repository.SwitchSession(context.Background(), "$1")
	if err == nil || !strings.Contains(err.Error(), "terminal could not be resolved") {
		t.Fatalf("SwitchSession() error = %v", err)
	}
	if len(executor.calls) != 0 {
		t.Fatalf("SwitchSession() calls = %q", executor.calls)
	}
}

func TestSwitchSessionTargetsInvokingClient(t *testing.T) {
	executor := &recordingExecutor{}
	repository := NewRepository(executor, "/dev/ttys001", "%5")
	if err := repository.SwitchSession(context.Background(), "$1"); err != nil {
		t.Fatalf("SwitchSession() error = %v", err)
	}
	want := "switch-client -c /dev/ttys001 -t $1"
	if got := strings.Join(executor.calls[0], " "); got != want {
		t.Fatalf("SwitchSession() call = %q, want %q", got, want)
	}
}
