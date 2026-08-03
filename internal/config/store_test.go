package config

import (
	"path/filepath"
	"testing"
)

func TestStoreDefaultsAndRoundTrip(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "nested", "config.json"))
	initial, err := store.Load()
	if err != nil {
		t.Fatalf("Load() defaults error = %v", err)
	}
	if initial.StackCount != 30 || initial.Layouts == nil {
		t.Fatalf("Load() defaults = %#v", initial)
	}

	want := Config{Layouts: map[string]string{"work": "layout-value"}, StackCount: 12}
	if err := store.Save(want); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	got, err := store.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.StackCount != want.StackCount || got.Layouts["work"] != "layout-value" {
		t.Fatalf("Load() = %#v, want %#v", got, want)
	}
}
