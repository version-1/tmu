package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStoreDefaultsAndRoundTrip(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "nested", "config.json"))
	initial, err := store.Load()
	if err != nil {
		t.Fatalf("Load() defaults error = %v", err)
	}
	if initial.Version != CurrentVersion || initial.StackCount != DefaultStackCount || initial.Layouts == nil {
		t.Fatalf("Load() defaults = %#v", initial)
	}
	for _, name := range []string{"ide", "legacy", "ai", "grid"} {
		if _, exists := initial.Layouts[name]; !exists {
			t.Fatalf("Load() defaults missing layout %q", name)
		}
	}

	want := Config{
		Version: CurrentVersion,
		Layouts: map[string]LayoutNode{
			"work": {Type: NodeTypePane, Name: "main"},
		},
		StackCount: 12,
	}
	if err := store.Save(want); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	got, err := store.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.StackCount != want.StackCount || got.Layouts["work"].Name != "main" {
		t.Fatalf("Load() = %#v, want %#v", got, want)
	}
}

func TestInitializeWritesEmbeddedDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tmu", "config.json")
	store := NewStore(path)
	if err := store.Initialize(); err != nil {
		t.Fatalf("Initialize() error = %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("config permissions = %o, want 600", info.Mode().Perm())
	}
	configuration, err := store.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(configuration.Layouts) != 4 {
		t.Fatalf("default layout count = %d, want 4", len(configuration.Layouts))
	}
}

func TestStoreRejectsInvalidDocuments(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{
			name:    "legacy string layout",
			content: `{"version":1,"layouts":{"work":"layout-value"},"stack_count":30}`,
			want:    "cannot unmarshal string",
		},
		{
			name:    "unknown field",
			content: `{"version":1,"layouts":{},"stack_count":30,"unknown":true}`,
			want:    "unknown field",
		},
		{
			name:    "unsupported version",
			content: `{"layouts":{},"stack_count":30}`,
			want:    "version is required",
		},
		{
			name:    "missing layouts",
			content: `{"version":1,"stack_count":30}`,
			want:    "layouts is required",
		},
		{
			name:    "missing stack count",
			content: `{"version":1,"layouts":{}}`,
			want:    "stack_count is required",
		},
		{
			name:    "pane children null",
			content: `{"version":1,"layouts":{"work":{"type":"pane","name":"main","children":null}},"stack_count":30}`,
			want:    "pane must not declare direction or children",
		},
		{
			name:    "split name null",
			content: `{"version":1,"layouts":{"work":{"type":"split","name":null,"direction":"horizontal","children":[{"type":"pane","name":"one"},{"type":"pane","name":"two"}]}},"stack_count":30}`,
			want:    "split must not declare name",
		},
		{
			name:    "zero weight",
			content: `{"version":1,"layouts":{"work":{"type":"split","direction":"horizontal","children":[{"type":"pane","name":"one","weight":0},{"type":"pane","name":"two"}]}},"stack_count":30}`,
			want:    "weight must be between 1",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(path, []byte(test.content), 0o600); err != nil {
				t.Fatalf("WriteFile() error = %v", err)
			}
			_, err := NewStore(path).Load()
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Load() error = %v, want containing %q", err, test.want)
			}
		})
	}
}

func TestValidateRejectsDuplicatePaneNames(t *testing.T) {
	configuration := Config{
		Version: CurrentVersion,
		Layouts: map[string]LayoutNode{
			"work": {
				Type:      NodeTypeSplit,
				Direction: DirectionHorizontal,
				Children: []LayoutNode{
					{Type: NodeTypePane, Name: "same"},
					{Type: NodeTypePane, Name: "same"},
				},
			},
		},
		StackCount: DefaultStackCount,
	}
	if err := Validate(configuration); err == nil || !strings.Contains(err.Error(), "duplicated") {
		t.Fatalf("Validate() error = %v", err)
	}
}
