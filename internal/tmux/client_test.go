package tmux

import (
	"strings"
	"testing"
)

func TestParseControlOutput(t *testing.T) {
	output := "%begin 1 2 0\nalpha\nbeta\n%end 1 2 0\n%sessions-changed\n%exit\n"
	got, err := parseControlOutput(output)
	if err != nil {
		t.Fatalf("parseControlOutput() error = %v", err)
	}
	if strings.Join(got, ",") != "alpha,beta" {
		t.Fatalf("parseControlOutput() = %q", got)
	}
}

func TestParseControlOutputReturnsTmuxError(t *testing.T) {
	output := "%begin 1 2 0\ncan't find pane: missing\n%error 1 2 0\n"
	_, err := parseControlOutput(output)
	if err == nil || err.Error() != "can't find pane: missing" {
		t.Fatalf("parseControlOutput() error = %v", err)
	}
}

func TestParseControlOutputRejectsMalformedFrames(t *testing.T) {
	tests := []struct {
		name   string
		output string
	}{
		{name: "missing end", output: "%begin 1 2 0\nvalue\n"},
		{name: "unmatched end", output: "%end 1 2 0\n"},
		{name: "nested begin", output: "%begin 1 2 0\n%begin 1 3 0\n"},
		{name: "no response", output: "%sessions-changed\n%exit\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := parseControlOutput(test.output); err == nil {
				t.Fatal("parseControlOutput() error = nil")
			}
		})
	}
}
