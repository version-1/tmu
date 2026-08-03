package app

import (
	"context"
	"strings"
	"testing"
)

func TestRunLayoutRejectsRemovedAddCommand(t *testing.T) {
	err := runLayout(context.Background(), nil, []string{"add", "work"})
	if err == nil || !strings.Contains(err.Error(), `unknown layout command "add"`) {
		t.Fatalf("runLayout() error = %v", err)
	}
}
