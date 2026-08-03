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
