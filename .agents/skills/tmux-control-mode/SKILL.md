---
name: tmux-control-mode
description: Implement or review applications that communicate with tmux control mode, including Go tmux wrappers, pane layouts, stack workspaces, and session/window TUIs. Use this skill whenever changing `tmux -C` protocol parsing, target selection, pane creation or swapping, saved layouts, or tmux session/window management because a control client has a different implicit context from the invoking pane.
compatibility: Requires tmux with control mode support; examples target tmux 3.5 and Go 1.26.
---

# tmux Control Mode

Build tmux integrations around an explicit protocol and target boundary. A
control client is a real tmux client with its own current session, window, and
pane, so commands that omit `-t` or `-c` can silently affect a different target
from the shell that launched the wrapper.

## Establish the contract

Keep four responsibilities separate:

1. A control-mode executor starts `tmux -C`, passes arguments without a shell,
   and parses protocol output.
2. Repository or service types translate application operations into tmux
   commands with explicit targets.
3. State and layout logic remain independent from subprocess I/O.
4. CLI or TUI code only coordinates user input and service results.

Use a narrow executor interface so command sequences and failures can be tested
without modifying a developer's live tmux server.

```go
type Executor interface {
	Execute(ctx context.Context, args ...string) ([]string, error)
}
```

## Parse control-mode output

Each command response is framed by `%begin` and `%end`, or by `%begin` and
`%error`. Notifications such as `%sessions-changed`, `%window-add`, and `%exit`
occur outside response blocks and must not be returned as command data.

Parse the stream as a state machine:

- start a new response block on `%begin`;
- collect data only while inside the block;
- append the block on `%end`;
- return the collected error text on `%error`;
- ignore notifications outside blocks;
- propagate scanner, subprocess, and context errors.

Do not parse human-oriented default output. Supply `-F` with a stable format and
a delimiter, then validate the exact number and type of fields.

## Preserve the invoking context

Read `$TMUX_PANE` at the CLI boundary and pass it into services. Explicitly add
`-t <pane-id>` when reading or changing the invoking window:

```console
tmux -C display-message -p -t %5 -F '#{window_layout}'
tmux -C list-panes -t %5 -F '#{pane_id}'
tmux -C select-layout -t %5 '<layout>'
```

Resolve a pane's session with `display-message` before commands whose target is
a session rather than a pane. For example, create a window with a target such as
`session-name:` so tmux chooses an available index.

Switching the control client itself does not switch the user's visible client.
Resolve the invoking terminal and use `switch-client -c <client-tty> -t
<session-or-window>`. After switching, exit a TUI running in the previous pane so
it does not leave a hidden interactive process behind.

## Manage layouts safely

Save `#{window_layout}` under a validated name and apply it with
`select-layout -t`. Applying a saved layout requires a compatible pane count;
surface tmux's failure instead of trying to guess missing panes.

For reset operations:

1. Resolve the invoking pane explicitly.
2. List panes in that pane's window.
3. Kill every listed pane except the invoking pane.
4. Stop on the first error and report which pane failed.

Warn callers before commands that intentionally replace an existing layout.

## Build stack workspaces

Validate geometric constraints before closing existing panes. A vertical column
of `N` panes needs at least `2*N-1` rows when each pane has one content row and
adjacent panes use separator rows.

Create large regions before their subdivisions. A typical order is:

1. Split the original pane horizontally into the left work area and side area.
2. Split the side area into a focus pane and narrow stack column.
3. Split the left work area into main and lower sub-pane regions.
4. Divide the lower region into sub-panes.
5. Add one-row panes to the stack column.

Record roles with tmux user options rather than inferring them later from pane
coordinates. For example, mark stack members with a pane option and store the
current focus pane ID in a window option. Moving a selected stack member into the
focus area then becomes `swap-pane`, followed by updating the stored focus ID.

## Design session and window TUIs

Keep TUI state independent from tmux records. Map typed session/window records
into display items at the adapter boundary.

- Confirm destructive delete actions.
- Reject empty names before sending commands.
- Target session switches at the invoking client.
- Scope window listing and creation to the invoking pane's session.
- Quit after a successful switch; retain the TUI and display the error after a
  failed switch.

## Test without changing live tmux state

Prefer deterministic unit tests using a recording executor:

- protocol blocks, notifications, and `%error` parsing;
- exact explicit-target command arguments;
- layout save/apply and reset keeping the current pane;
- stack count boundaries and height validation before reset;
- focus membership validation and swap command order;
- TUI create, rename, delete confirmation, switch success, and switch failure;
- configuration defaults, malformed data, and atomic round trips.

Use an isolated tmux socket for E2E tests. Never run destructive layout or
session tests against the developer's default tmux server.

## Completion checklist

- Every context-sensitive command has an explicit pane, session, window, or
  client target.
- Control notifications cannot leak into command results.
- User-provided names are passed as process arguments, not shell fragments.
- Destructive operations validate all discoverable preconditions first.
- Tests verify observable command contracts without requiring a live tmux
  session.
- `go test -race ./...`, `go vet ./...`, and `go build ./cmd/tmu` succeed.
