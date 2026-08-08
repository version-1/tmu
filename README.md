# tmu

`tmu` is a tmux utility wrapper for building configured pane layouts, creating a stack-style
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
make build
make check
```

The binary is written to `bin/tmu`. `make test`, `make vet`, and `make clean`
are also available. A local build reports `dev` from `tmu version`.

## Releases

Pushing a SemVer tag creates a GitHub Release after tests and static checks pass:

```console
git tag v0.1.0
git push origin v0.1.0
```

Stable tags such as `v1.0.0` create normal releases. Tags such as
`v1.1.0-rc.1` create pre-releases. Each release contains `.tar.gz` archives for
Linux and macOS on amd64 and arm64, plus `checksums.txt`.

Release builds embed the tag displayed by `tmu version`. To verify the complete
GoReleaser build locally without publishing, install GoReleaser and run:

```console
make release-snapshot
```

## Layouts

Declare named layouts in `~/.config/tmu/config.json`, then apply one with:

```console
tmu layout apply coding
```

On the first command run, tmu creates the config with built-in `ide`, `legacy`,
`ai`, and `grid` layouts ported from the legacy `tml` script. The distributable
template is [config.example.json](config.example.json).

Applying a layout keeps the invoking pane as the first configured pane, closes
the other panes, and creates the declared split tree. All configuration and
window-size checks run before existing panes are closed.

See [Declarative layouts](docs/layouts.md) for the complete JSON format, a
copyable example, weight calculation, validation rules, and migration guidance.

Close every pane in the current window except the invoking pane:

```console
tmu layout reset
```

Configuration is stored in `~/.config/tmu/config.json` (or the platform-specific
Go user configuration directory).

## Window background color

Set the background color of both active and inactive panes in the invoking
pane's window:

```console
tmu bgcolor a1b2c3
tmu bgcolor '#A1B2C3'
```

The value must be exactly six hexadecimal RGB digits; a leading `#` is
optional, and letter case is ignored. The command changes only the background
component of the window-scoped `window-style` and `window-active-style` options.
Existing foreground colors and style attributes are preserved, including
attributes inherited before the command is run.

This change affects the running tmux server only and is not written to the tmu
configuration. There is no `bgcolor reset` command. If the active style update
fails after the inactive style was changed, tmu attempts to restore both styles
to their previous local values or inherited states. An error reports the update
failure and every rollback failure.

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
