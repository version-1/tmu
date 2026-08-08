package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/kyoh86/tmu/internal/bgcolor"
	"github.com/kyoh86/tmu/internal/config"
	"github.com/kyoh86/tmu/internal/layout"
	"github.com/kyoh86/tmu/internal/stack"
	"github.com/kyoh86/tmu/internal/tmux"
	"github.com/kyoh86/tmu/internal/tui"
	"github.com/kyoh86/tmu/internal/version"
)

func Run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		printUsage(stdout)
		return nil
	}
	if args[0] == "version" {
		if len(args) != 1 {
			return errors.New("usage: tmu version")
		}
		fmt.Fprintln(stdout, version.Value)
		return nil
	}
	configPath, err := config.DefaultPath()
	if err != nil {
		return err
	}
	store := config.NewStore(configPath)
	client := tmux.NewClient()
	targetPane := os.Getenv("TMUX_PANE")
	if targetPane == "" && args[0] != "help" && args[0] != "-h" && args[0] != "--help" {
		return errors.New("this command must run inside tmux (TMUX_PANE is not set)")
	}
	if targetPane != "" {
		if err := store.Initialize(); err != nil {
			return err
		}
	}
	layoutService := layout.NewService(client, store, targetPane)

	switch args[0] {
	case "bgcolor":
		return runBGColor(ctx, bgcolor.NewService(client, targetPane), args[1:])
	case "layout":
		return runLayout(ctx, layoutService, args[1:])
	case "stack":
		return runStack(ctx, stack.NewService(client, store, layoutService, targetPane), args[1:])
	case "session":
		return runTUI(ctx, "Sessions", tui.SessionBackend{Repository: tmux.NewRepository(client, terminalName(), targetPane)}, stdout)
	case "window":
		return runTUI(ctx, "Windows", tui.WindowBackend{Repository: tmux.NewRepository(client, terminalName(), targetPane)}, stdout)
	case "help", "-h", "--help":
		printUsage(stdout)
		return nil
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

type backgroundColorSetter interface {
	Set(context.Context, string) error
}

func runBGColor(ctx context.Context, service backgroundColorSetter, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: tmu bgcolor HEX")
	}
	color, err := bgcolor.Normalize(args[0])
	if err != nil {
		return err
	}
	return service.Set(ctx, color)
}

func runLayout(ctx context.Context, service *layout.Service, args []string) error {
	if len(args) == 0 {
		return errors.New("usage: tmu layout <apply NAME|reset>")
	}
	switch args[0] {
	case "apply":
		if len(args) != 2 {
			return errors.New("usage: tmu layout apply NAME")
		}
		return service.Apply(ctx, args[1])
	case "reset":
		if len(args) != 1 {
			return errors.New("usage: tmu layout reset")
		}
		return service.Reset(ctx)
	default:
		return fmt.Errorf("unknown layout command %q", args[0])
	}
}

func runStack(ctx context.Context, service *stack.Service, args []string) error {
	if len(args) == 1 && args[0] == "focus" {
		return service.Focus(ctx)
	}
	if len(args) > 0 && args[0] == "count" {
		if len(args) != 2 {
			return errors.New("usage: tmu stack count N")
		}
		count, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("invalid stack count %q", args[1])
		}
		return service.SetCount(count)
	}
	if len(args) != 0 {
		return errors.New("usage: tmu stack [count N|focus]")
	}
	count, err := service.Count()
	if err != nil {
		return err
	}
	return service.Build(ctx, count)
}

func runTUI(ctx context.Context, title string, backend tui.Backend, output io.Writer) error {
	program := tea.NewProgram(tui.NewModel(ctx, title, backend), tea.WithOutput(output))
	_, err := program.Run()
	return err
}

func terminalName() string {
	name, err := os.Readlink("/dev/fd/0")
	if err == nil {
		return name
	}
	name, _ = os.Readlink("/proc/self/fd/0")
	return name
}

func printUsage(output io.Writer) {
	fmt.Fprintln(output, `tmu - tmux utility wrapper

Usage:
  tmu bgcolor HEX           Set the current window pane background color
  tmu layout apply NAME     Build a configured pane layout
  tmu layout reset          Close every pane except the current pane
  tmu stack                 Build the configured stack workspace
  tmu stack count N         Set the number of right-hand stack panes
  tmu stack focus           Move the current stack pane into the focus area
  tmu session               Manage sessions in a TUI
  tmu window                Manage windows in a TUI
  tmu version               Print the tmu version`)
}
