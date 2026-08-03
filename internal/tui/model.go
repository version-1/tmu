package tui

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type Item struct {
	ID       string
	Label    string
	Detail   string
	Active   bool
	Activate string
}

type Backend interface {
	Load(ctx context.Context) ([]Item, error)
	Create(ctx context.Context, name string) error
	Activate(ctx context.Context, target string) error
	Delete(ctx context.Context, target string) error
	Rename(ctx context.Context, target, name string) error
	CanRename() bool
}

type mode int

const (
	modeBrowse mode = iota
	modeCreate
	modeRename
	modeConfirmDelete
)

type Model struct {
	ctx     context.Context
	title   string
	backend Backend
	items   []Item
	cursor  int
	mode    mode
	input   string
	err     error
}

type loadedMsg struct {
	items []Item
	err   error
}

type activatedMsg struct{ err error }

func NewModel(ctx context.Context, title string, backend Backend) Model {
	return Model{ctx: ctx, title: title, backend: backend}
}

func (m Model) Init() tea.Cmd {
	return m.load
}

func (m Model) load() tea.Msg {
	items, err := m.backend.Load(m.ctx)
	return loadedMsg{items: items, err: err}
}

func (m Model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := message.(type) {
	case loadedMsg:
		m.items, m.err = msg.items, msg.err
		if m.cursor >= len(m.items) && m.cursor > 0 {
			m.cursor = len(m.items) - 1
		}
		return m, nil
	case activatedMsg:
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		return m, tea.Quit
	case tea.KeyMsg:
		if m.mode != modeBrowse {
			return m.updatePrompt(msg)
		}
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor+1 < len(m.items) {
				m.cursor++
			}
		case "n":
			m.mode, m.input, m.err = modeCreate, "", nil
		case "r":
			if m.backend.CanRename() && len(m.items) > 0 {
				m.mode, m.input, m.err = modeRename, m.items[m.cursor].Label, nil
			}
		case "d":
			if len(m.items) > 0 {
				m.mode, m.err = modeConfirmDelete, nil
			}
		case "enter":
			if len(m.items) > 0 {
				item := m.items[m.cursor]
				return m, func() tea.Msg {
					return activatedMsg{err: m.backend.Activate(m.ctx, item.Activate)}
				}
			}
		}
	}
	return m, nil
}

func (m Model) updatePrompt(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.mode == modeConfirmDelete {
		switch key.String() {
		case "y", "Y":
			item := m.items[m.cursor]
			m.mode = modeBrowse
			return m, m.mutate(func() error { return m.backend.Delete(m.ctx, item.ID) })
		case "n", "N", "esc":
			m.mode = modeBrowse
		}
		return m, nil
	}
	switch key.String() {
	case "esc":
		m.mode, m.input = modeBrowse, ""
	case "backspace":
		characters := []rune(m.input)
		if len(characters) > 0 {
			m.input = string(characters[:len(characters)-1])
		}
	case "enter":
		name := strings.TrimSpace(m.input)
		if name == "" {
			m.err = fmt.Errorf("name cannot be empty")
			return m, nil
		}
		operation := m.mode
		m.mode, m.input = modeBrowse, ""
		if operation == modeCreate {
			return m, m.mutate(func() error { return m.backend.Create(m.ctx, name) })
		}
		item := m.items[m.cursor]
		return m, m.mutate(func() error { return m.backend.Rename(m.ctx, item.ID, name) })
	default:
		if key.Type == tea.KeyRunes {
			m.input += string(key.Runes)
		}
	}
	return m, nil
}

func (m Model) mutate(operation func() error) tea.Cmd {
	return func() tea.Msg {
		if err := operation(); err != nil {
			return loadedMsg{items: m.items, err: err}
		}
		return m.load()
	}
}

func (m Model) View() string {
	var view strings.Builder
	fmt.Fprintf(&view, "%s\n\n", m.title)
	if len(m.items) == 0 {
		view.WriteString("  (none)\n")
	}
	for index, item := range m.items {
		cursor := " "
		if index == m.cursor {
			cursor = ">"
		}
		active := " "
		if item.Active {
			active = "*"
		}
		fmt.Fprintf(&view, "%s%s %-24s %s\n", cursor, active, item.Label, item.Detail)
	}
	view.WriteString("\n↑/k ↓/j: move  enter: switch  n: new  d: delete")
	if m.backend.CanRename() {
		view.WriteString("  r: rename")
	}
	view.WriteString("  q: quit\n")
	if m.mode == modeCreate {
		fmt.Fprintf(&view, "\nNew name: %s█\n", m.input)
	}
	if m.mode == modeRename {
		fmt.Fprintf(&view, "\nRename to: %s█\n", m.input)
	}
	if m.mode == modeConfirmDelete && len(m.items) > 0 {
		fmt.Fprintf(&view, "\nDelete %q? [y/N]\n", m.items[m.cursor].Label)
	}
	if m.err != nil {
		fmt.Fprintf(&view, "\nError: %v\n", m.err)
	}
	return view.String()
}
