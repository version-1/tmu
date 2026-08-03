package config

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
)

//go:embed config.example.json
var defaultConfigData []byte

const (
	CurrentVersion     = 1
	DefaultStackCount  = 30
	MaximumStackCount  = 1000
	MaximumLayoutDepth = 32
	MaximumLayoutPanes = 100
	MaximumWeight      = 10000
)

type NodeType string

const (
	NodeTypeSplit NodeType = "split"
	NodeTypePane  NodeType = "pane"
)

type Direction string

const (
	DirectionHorizontal Direction = "horizontal"
	DirectionVertical   Direction = "vertical"
)

type LayoutNode struct {
	Type      NodeType     `json:"type"`
	Name      string       `json:"name,omitempty"`
	Direction Direction    `json:"direction,omitempty"`
	Weight    *int         `json:"weight,omitempty"`
	Children  []LayoutNode `json:"children,omitempty"`
	fields    nodeFields
}

type nodeFields struct {
	name      bool
	direction bool
	weight    bool
	children  bool
}

func (n *LayoutNode) UnmarshalJSON(data []byte) error {
	type layoutNode LayoutNode
	var decoded layoutNode
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&decoded); err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	*n = LayoutNode(decoded)
	_, n.fields.name = fields["name"]
	_, n.fields.direction = fields["direction"]
	_, n.fields.weight = fields["weight"]
	_, n.fields.children = fields["children"]
	return nil
}

func (n LayoutNode) EffectiveWeight() int {
	if n.Weight == nil {
		return 1
	}
	return *n.Weight
}

type Config struct {
	Version    int                   `json:"version"`
	Layouts    map[string]LayoutNode `json:"layouts"`
	StackCount int                   `json:"stack_count"`
}

var validName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

type Store struct {
	path string
}

func NewStore(path string) *Store {
	return &Store{path: path}
}

func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find user config directory: %w", err)
	}
	return filepath.Join(dir, "tmu", "config.json"), nil
}

func (s *Store) Load() (Config, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return DefaultConfig()
	}
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}
	return decodeConfig(data)
}

func DefaultConfig() (Config, error) {
	configuration, err := decodeConfig(defaultConfigData)
	if err != nil {
		return Config{}, fmt.Errorf("decode embedded default config: %w", err)
	}
	return configuration, nil
}

func (s *Store) Initialize() error {
	_, err := os.Stat(s.path)
	if err == nil {
		return nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect config: %w", err)
	}
	configuration, err := DefaultConfig()
	if err != nil {
		return err
	}
	return s.Save(configuration)
}

func decodeConfig(data []byte) (Config, error) {
	var document map[string]json.RawMessage
	if err := json.Unmarshal(data, &document); err != nil {
		return Config{}, fmt.Errorf("decode config: %w", err)
	}
	for _, field := range []string{"version", "layouts", "stack_count"} {
		value, exists := document[field]
		if !exists || bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return Config{}, fmt.Errorf("decode config: %s is required and must not be null", field)
		}
	}
	var configuration Config
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&configuration); err != nil {
		return Config{}, fmt.Errorf("decode config: %w", err)
	}
	if err := ensureJSONEnd(decoder); err != nil {
		return Config{}, err
	}
	if err := Validate(configuration); err != nil {
		return Config{}, err
	}
	return configuration, nil
}

func ensureJSONEnd(decoder *json.Decoder) error {
	var extra json.RawMessage
	if err := decoder.Decode(&extra); errors.Is(err, io.EOF) {
		return nil
	} else if err != nil {
		return fmt.Errorf("decode config: %w", err)
	}
	return errors.New("decode config: multiple JSON values are not allowed")
}

func Validate(configuration Config) error {
	if configuration.Version != CurrentVersion {
		return fmt.Errorf("config version must be %d; replace legacy layout strings with structured layout definitions", CurrentVersion)
	}
	if configuration.StackCount < 1 || configuration.StackCount > MaximumStackCount {
		return fmt.Errorf("stack_count must be between 1 and %d", MaximumStackCount)
	}
	if configuration.Layouts == nil {
		return errors.New("layouts must be an object")
	}
	for name, root := range configuration.Layouts {
		if !validName.MatchString(name) {
			return fmt.Errorf("layout name %q must be 1-64 letters, numbers, dots, underscores, or hyphens", name)
		}
		if root.Weight != nil || root.fields.weight {
			return fmt.Errorf("layout %q root must not declare weight", name)
		}
		state := validationState{paneNames: make(map[string]struct{})}
		if err := validateNode(root, "layouts."+name, 1, &state); err != nil {
			return err
		}
	}
	return nil
}

type validationState struct {
	paneCount int
	paneNames map[string]struct{}
}

func validateNode(node LayoutNode, path string, depth int, state *validationState) error {
	if depth > MaximumLayoutDepth {
		return fmt.Errorf("%s exceeds maximum layout depth %d", path, MaximumLayoutDepth)
	}
	if node.fields.weight && node.Weight == nil {
		return fmt.Errorf("%s.weight must not be null", path)
	}
	if node.Weight != nil && (*node.Weight < 1 || *node.Weight > MaximumWeight) {
		return fmt.Errorf("%s.weight must be between 1 and %d when specified", path, MaximumWeight)
	}
	switch node.Type {
	case NodeTypePane:
		return validatePane(node, path, state)
	case NodeTypeSplit:
		return validateSplit(node, path, depth, state)
	default:
		return fmt.Errorf("%s.type must be %q or %q", path, NodeTypeSplit, NodeTypePane)
	}
}

func validatePane(node LayoutNode, path string, state *validationState) error {
	if !validName.MatchString(node.Name) {
		return fmt.Errorf("%s.name must be 1-64 letters, numbers, dots, underscores, or hyphens", path)
	}
	if node.Direction != "" || node.fields.direction || len(node.Children) != 0 || node.fields.children {
		return fmt.Errorf("%s pane must not declare direction or children", path)
	}
	if _, exists := state.paneNames[node.Name]; exists {
		return fmt.Errorf("%s.name %q is duplicated", path, node.Name)
	}
	state.paneNames[node.Name] = struct{}{}
	state.paneCount++
	if state.paneCount > MaximumLayoutPanes {
		return fmt.Errorf("layout must not contain more than %d panes", MaximumLayoutPanes)
	}
	return nil
}

func validateSplit(node LayoutNode, path string, depth int, state *validationState) error {
	if node.Name != "" || node.fields.name {
		return fmt.Errorf("%s split must not declare name", path)
	}
	if node.Direction != DirectionHorizontal && node.Direction != DirectionVertical {
		return fmt.Errorf("%s.direction must be %q or %q", path, DirectionHorizontal, DirectionVertical)
	}
	if len(node.Children) < 2 {
		return fmt.Errorf("%s split must contain at least two children", path)
	}
	for index, child := range node.Children {
		if err := validateNode(child, fmt.Sprintf("%s.children[%d]", path, index), depth+1, state); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) Save(config Config) error {
	if err := Validate(config); err != nil {
		return err
	}
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	temporary, err := os.CreateTemp(filepath.Dir(s.path), ".config-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary config: %w", err)
	}
	temporaryName := temporary.Name()
	defer os.Remove(temporaryName)
	if err := temporary.Chmod(0o600); err != nil {
		temporary.Close()
		return fmt.Errorf("set temporary config permissions: %w", err)
	}
	if _, err := temporary.Write(append(data, '\n')); err != nil {
		temporary.Close()
		return fmt.Errorf("write temporary config: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close temporary config: %w", err)
	}
	if err := os.Rename(temporaryName, s.path); err != nil {
		return fmt.Errorf("replace config: %w", err)
	}
	return nil
}
