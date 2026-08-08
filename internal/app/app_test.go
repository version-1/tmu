package app

import (
	"bytes"
	"context"
	"os"
	"strings"
	"testing"

	"github.com/kyoh86/tmu/internal/config"
	"github.com/kyoh86/tmu/internal/version"
)

type recordingColorSetter struct {
	color string
}

func (s *recordingColorSetter) Set(_ context.Context, color string) error {
	s.color = color
	return nil
}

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

func TestRunBGColorRejectsArgumentCount(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "missing", args: nil},
		{name: "extra", args: []string{"112233", "445566"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := runBGColor(context.Background(), nil, test.args)
			if err == nil || err.Error() != "usage: tmu bgcolor HEX" {
				t.Fatalf("runBGColor() error = %v", err)
			}
		})
	}
}

func TestRunBGColorRejectsInvalidColorBeforeTmux(t *testing.T) {
	err := runBGColor(context.Background(), nil, []string{"xyzxyz"})
	if err == nil || !strings.Contains(err.Error(), "6 hexadecimal digits") {
		t.Fatalf("runBGColor() error = %v", err)
	}
}

func TestRunBGColorNormalizesColor(t *testing.T) {
	setter := &recordingColorSetter{}
	if err := runBGColor(context.Background(), setter, []string{"#A1b2C3"}); err != nil {
		t.Fatalf("runBGColor() error = %v", err)
	}
	if setter.color != "#a1b2c3" {
		t.Fatalf("Set() color = %q, want %q", setter.color, "#a1b2c3")
	}
}

func TestRunBGColorRequiresTmuxPane(t *testing.T) {
	t.Setenv("TMUX_PANE", "")
	err := Run(context.Background(), []string{"bgcolor", "112233"}, &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || err.Error() != "this command must run inside tmux (TMUX_PANE is not set)" {
		t.Fatalf("Run() error = %v", err)
	}
}

func TestRunBGColorInitializesConfigLikeNormalCommands(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("TMUX_PANE", "%1")
	err := Run(context.Background(), []string{"bgcolor", "invalid"}, &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "6 hexadecimal digits") {
		t.Fatalf("Run() error = %v", err)
	}
	path, pathErr := config.DefaultPath()
	if pathErr != nil {
		t.Fatalf("DefaultPath() error = %v", pathErr)
	}
	if _, statErr := os.Stat(path); statErr != nil {
		t.Fatalf("initialized config: %v", statErr)
	}
}

func TestHelpIncludesBGColor(t *testing.T) {
	var output bytes.Buffer
	if err := Run(context.Background(), []string{"help"}, &output, &bytes.Buffer{}); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if !strings.Contains(output.String(), "tmu bgcolor HEX") {
		t.Fatalf("Run() output = %q", output.String())
	}
}
