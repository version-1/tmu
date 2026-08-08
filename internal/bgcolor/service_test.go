package bgcolor

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

type execution struct {
	response []string
	err      error
}

type recordingExecutor struct {
	executions []execution
	calls      [][]string
}

func (e *recordingExecutor) Execute(_ context.Context, args ...string) ([]string, error) {
	e.calls = append(e.calls, append([]string(nil), args...))
	if len(e.executions) == 0 {
		return nil, errors.New("unexpected tmux call")
	}
	execution := e.executions[0]
	e.executions = e.executions[1:]
	return execution.response, execution.err
}

func TestNormalize(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "without prefix", input: "A1b2C3", want: "#a1b2c3"},
		{name: "with prefix", input: "#Ff001A", want: "#ff001a"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := Normalize(test.input)
			if err != nil {
				t.Fatalf("Normalize() error = %v", err)
			}
			if got != test.want {
				t.Fatalf("Normalize() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestNormalizeRejectsInvalidValues(t *testing.T) {
	for _, input := range []string{"", "abc", "#abc", "abcd", "#abcd", "12345678", "#12345678", "gg0000", "##112233"} {
		t.Run(input, func(t *testing.T) {
			if _, err := Normalize(input); err == nil {
				t.Fatalf("Normalize(%q) error = nil", input)
			}
		})
	}
}

func TestSetPreservesLocalStylesAndTargetsWindow(t *testing.T) {
	executor := &recordingExecutor{executions: []execution{
		{response: []string{"fg=white,bg=black,bold"}},
		{response: []string{"fg=yellow,italics"}},
		{},
		{},
	}}
	service := NewService(executor, "%9")

	if err := service.Set(context.Background(), "#a1b2c3"); err != nil {
		t.Fatalf("Set() error = %v", err)
	}
	want := [][]string{
		{"show-options", "-w", "-qv", "-t", "%9", "window-style"},
		{"show-options", "-w", "-qv", "-t", "%9", "window-active-style"},
		{"set-option", "-w", "-t", "%9", "window-style", "fg=white,bg=black,bold,bg=#a1b2c3"},
		{"set-option", "-w", "-t", "%9", "window-active-style", "fg=yellow,italics,bg=#a1b2c3"},
	}
	if !reflect.DeepEqual(executor.calls, want) {
		t.Fatalf("Set() calls = %q, want %q", executor.calls, want)
	}
}

func TestSetMaterializesInheritedStyles(t *testing.T) {
	executor := &recordingExecutor{executions: []execution{
		{},
		{response: []string{"fg=white,bg=black,bold"}},
		{},
		{response: []string{"default"}},
		{},
		{},
	}}
	service := NewService(executor, "%3")

	if err := service.Set(context.Background(), "#001122"); err != nil {
		t.Fatalf("Set() error = %v", err)
	}
	want := [][]string{
		{"show-options", "-w", "-qv", "-t", "%3", "window-style"},
		{"show-options", "-w", "-A", "-v", "-t", "%3", "window-style"},
		{"show-options", "-w", "-qv", "-t", "%3", "window-active-style"},
		{"show-options", "-w", "-A", "-v", "-t", "%3", "window-active-style"},
		{"set-option", "-w", "-t", "%3", "window-style", "fg=white,bg=black,bold,bg=#001122"},
		{"set-option", "-w", "-t", "%3", "window-active-style", "default,bg=#001122"},
	}
	if !reflect.DeepEqual(executor.calls, want) {
		t.Fatalf("Set() calls = %q, want %q", executor.calls, want)
	}
}

func TestSetAcceptsEmptyLocalStyles(t *testing.T) {
	executor := &recordingExecutor{executions: []execution{
		{response: []string{""}},
		{response: []string{""}},
		{},
		{},
	}}
	if err := NewService(executor, "%4").Set(context.Background(), "#112233"); err != nil {
		t.Fatalf("Set() error = %v", err)
	}
	wantInactive := []string{"set-option", "-w", "-t", "%4", "window-style", ",bg=#112233"}
	wantActive := []string{"set-option", "-w", "-t", "%4", "window-active-style", ",bg=#112233"}
	if !reflect.DeepEqual(executor.calls[2], wantInactive) || !reflect.DeepEqual(executor.calls[3], wantActive) {
		t.Fatalf("Set() calls = %q", executor.calls)
	}
}

func TestSetReportsReadFailuresBeforeUpdating(t *testing.T) {
	tests := []struct {
		name       string
		executions []execution
		want       string
	}{
		{name: "inactive local", executions: []execution{{err: errors.New("read failed")}}, want: "get local window-style: read failed"},
		{name: "inactive inherited", executions: []execution{{}, {err: errors.New("read failed")}}, want: "get inherited window-style: read failed"},
		{name: "active local", executions: []execution{{response: []string{"default"}}, {err: errors.New("read failed")}}, want: "get local window-active-style: read failed"},
		{name: "active inherited", executions: []execution{{response: []string{"default"}}, {}, {err: errors.New("read failed")}}, want: "get inherited window-active-style: read failed"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			executor := &recordingExecutor{executions: test.executions}
			err := NewService(executor, "%1").Set(context.Background(), "#112233")
			if err == nil || err.Error() != test.want {
				t.Fatalf("Set() error = %v, want %q", err, test.want)
			}
		})
	}
}

func TestSetReportsFirstUpdateFailureWithoutRollback(t *testing.T) {
	executor := &recordingExecutor{executions: []execution{
		{response: []string{"default"}},
		{response: []string{"default"}},
		{err: errors.New("write failed")},
	}}
	err := NewService(executor, "%1").Set(context.Background(), "#112233")
	if err == nil || err.Error() != "update window-style: write failed" {
		t.Fatalf("Set() error = %v", err)
	}
	if len(executor.calls) != 3 {
		t.Fatalf("Set() calls = %d, want 3", len(executor.calls))
	}
}

func TestSetRollsBackFirstUpdateWhenSecondFails(t *testing.T) {
	tests := []struct {
		name          string
		firstStyle    execution
		reads         []execution
		wantRollbacks [][]string
	}{
		{
			name:       "restore local value",
			firstStyle: execution{response: []string{"fg=white,bold"}},
			reads:      []execution{{response: []string{"fg=blue"}}},
			wantRollbacks: [][]string{
				{"set-option", "-w", "-t", "%7", "window-active-style", "fg=blue"},
				{"set-option", "-w", "-t", "%7", "window-style", "fg=white,bold"},
			},
		},
		{
			name:       "restore inheritance",
			firstStyle: execution{},
			reads:      []execution{{response: []string{"fg=white,bold"}}, {response: []string{"fg=blue"}}},
			wantRollbacks: [][]string{
				{"set-option", "-w", "-t", "%7", "window-active-style", "fg=blue"},
				{"set-option", "-w", "-u", "-t", "%7", "window-style"},
			},
		},
		{
			name:       "restore both inherited styles",
			firstStyle: execution{},
			reads:      []execution{{response: []string{"fg=white,bold"}}, {}, {response: []string{"fg=blue"}}},
			wantRollbacks: [][]string{
				{"set-option", "-w", "-u", "-t", "%7", "window-active-style"},
				{"set-option", "-w", "-u", "-t", "%7", "window-style"},
			},
		},
		{
			name:       "restore empty local values",
			firstStyle: execution{response: []string{""}},
			reads:      []execution{{response: []string{""}}},
			wantRollbacks: [][]string{
				{"set-option", "-w", "-t", "%7", "window-active-style", ""},
				{"set-option", "-w", "-t", "%7", "window-style", ""},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			executions := []execution{test.firstStyle}
			executions = append(executions, test.reads...)
			executions = append(executions, execution{}, execution{err: errors.New("active failed")}, execution{}, execution{})
			executor := &recordingExecutor{executions: executions}
			err := NewService(executor, "%7").Set(context.Background(), "#112233")
			if err == nil || err.Error() != "update window-active-style: active failed" {
				t.Fatalf("Set() error = %v", err)
			}
			if got := executor.calls[len(executor.calls)-2:]; !reflect.DeepEqual(got, test.wantRollbacks) {
				t.Fatalf("rollback calls = %q, want %q", got, test.wantRollbacks)
			}
		})
	}
}

func TestSetReportsUpdateAndRollbackFailures(t *testing.T) {
	executor := &recordingExecutor{executions: []execution{
		{response: []string{"default"}},
		{response: []string{"default"}},
		{},
		{err: errors.New("active failed")},
		{err: errors.New("active rollback failed")},
		{err: errors.New("inactive rollback failed")},
	}}
	err := NewService(executor, "%1").Set(context.Background(), "#112233")
	if err == nil ||
		!strings.Contains(err.Error(), "update window-active-style: active failed") ||
		!strings.Contains(err.Error(), "rollback window-active-style: active rollback failed") ||
		!strings.Contains(err.Error(), "rollback window-style: inactive rollback failed") {
		t.Fatalf("Set() error = %v", err)
	}
}
