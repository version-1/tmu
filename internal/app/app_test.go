package app

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/kyoh86/tmu/internal/version"
)

func TestRunLayoutRejectsRemovedAddCommand(t *testing.T) {
	err := runLayout(context.Background(), nil, []string{"add", "work"})
	if err == nil || !strings.Contains(err.Error(), `unknown layout command "add"`) {
		t.Fatalf("runLayout() error = %v", err)
	}
}

func TestRunVersionOutsideTmux(t *testing.T) {
	original := version.Value
	version.Value = "v1.2.3-rc.1"
	t.Cleanup(func() { version.Value = original })
	t.Setenv("TMUX_PANE", "")

	var output bytes.Buffer
	if err := Run(context.Background(), []string{"version"}, &output, &bytes.Buffer{}); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if got, want := output.String(), "v1.2.3-rc.1\n"; got != want {
		t.Fatalf("Run() output = %q, want %q", got, want)
	}
}

func TestRunVersionRejectsArguments(t *testing.T) {
	err := Run(context.Background(), []string{"version", "extra"}, &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || err.Error() != "usage: tmu version" {
		t.Fatalf("Run() error = %v", err)
	}
}
