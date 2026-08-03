# tmu

`tmu` is a tmux utility wrapper for saving pane layouts, creating a stack-style
workspace, and managing sessions and windows with a TUI. All tmux commands are
sent through tmux control mode (`tmux -C`).

## Requirements

- Go 1.26
- tmux 3.5 or later
- A running tmux client (`tmu` commands are run from inside tmux)

## Install

```console
go install github.com/kyoh86/tmu/cmd/tmu@latest
```

For local development:

```console
go build -o ./bin/tmu ./cmd/tmu
go test ./...
```

## Layouts

Save the current window layout under a name, then apply it later:

```console
tmu layout add coding
tmu layout apply coding
```

Applying a tmux layout requires the window to have the same number of panes as
the saved layout. Layout names may contain letters, numbers, dots, underscores,
and hyphens.

Close every pane in the current window except the invoking pane:

```console
tmu layout reset
```

Layouts are stored in `~/.config/tmu/config.json` (or the platform-specific Go
user configuration directory).

## Stack workspace

Create a workspace containing:

- a main pane in the upper-left area;
- three sub-panes along the lower-left area;
- a focus pane in the side area; and
- a vertical column of stack panes to the right of the focus pane.

```console
tmu stack
```

The stack column contains 30 panes by default. Change the persistent count with:

```console
tmu stack count 12
```

tmux needs at least one content row and one separator row per vertically stacked
pane. A 30-pane stack therefore requires a window height of at least 59 rows.
`tmu` checks this before closing or creating panes.

From a stack pane, move that pane into the focus area with:

```console
tmu stack focus
```

Building a stack replaces the current window's existing pane layout and closes
all panes except the invoking pane.

## Session TUI

```console
tmu session
```

Keys:

- `j`/`↓`, `k`/`↑`: move
- `enter`: switch session
- `n`: create session
- `d`: delete session after confirmation
- `q`: quit

## Window TUI

```console
tmu window
```

The window TUI manages windows in the invoking pane's session. It uses the same
keys as the session TUI and adds `r` to rename the selected window.

## Architecture

The CLI and TUI depend on a small tmux executor interface. The production
executor owns control-mode protocol parsing, while layout persistence, stack
construction, and TUI state remain independently testable. Configuration writes
use an atomic temporary-file replacement.
