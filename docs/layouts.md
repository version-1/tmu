# Declarative layouts

Define tmu layouts in the configuration file before applying them. On the
primary Unix-like target, the file is `~/.config/tmu/config.json`; more generally
it is `<UserConfigDir>/tmu/config.json` as returned by Go.

When a normal tmu command runs for the first time, tmu creates this file from
[config.example.json](../config.example.json). The built-in `ide`, `legacy`,
`ai`, and `grid` definitions reproduce the layouts previously provided by the
legacy `tml` script; `ai` was that script's default layout. Edit or extend the
generated file to add project-specific layouts.

## Complete example

```json
{
  "version": 1,
  "layouts": {
    "coding": {
      "type": "split",
      "direction": "horizontal",
      "children": [
        {
          "type": "split",
          "direction": "vertical",
          "weight": 7,
          "children": [
            {
              "type": "pane",
              "name": "main",
              "weight": 7
            },
            {
              "type": "pane",
              "name": "sub",
              "weight": 3
            }
          ]
        },
        {
          "type": "pane",
          "name": "side",
          "weight": 3
        }
      ]
    }
  },
  "stack_count": 30
}
```

Apply the layout from inside tmux:

```console
tmu layout apply coding
```

This example divides the window left-to-right at a `7:3` ratio. The left region
is then divided top-to-bottom at another `7:3` ratio.

## Node types

Every layout is a tree containing `split` and `pane` nodes.

A split node has:

- `type`: `"split"`;
- `direction`: `"horizontal"` for left-to-right children or `"vertical"` for
  top-to-bottom children;
- `children`: two or more child nodes;
- `weight`: optional on a non-root split.

A pane node has:

- `type`: `"pane"`;
- `name`: a required name unique within the layout;
- `weight`: optional.

Pane and layout names must begin with an ASCII letter or number. They may contain
ASCII letters, numbers, dots, underscores, and hyphens, up to 64 characters.

Unknown JSON fields are rejected. A pane cannot declare `direction` or
`children`; a split cannot declare `name`.

## Weights and terminal cells

`weight` is a sibling ratio, not a percentage. It defaults to `1` and may be an
integer from 1 through 10,000. The root node has no weight.

tmu reserves one separator cell between adjacent children and guarantees each
child at least one content cell. It distributes the remaining cells by weight,
then assigns rounding leftovers using the largest-remainder method. Nested
weights are relative to their immediate parent region.

If any split is too small to give every child one content cell, tmu reports the
required size and leaves the existing panes unchanged.

## Apply behavior

`tmu layout apply NAME` is destructive after validation succeeds:

1. Load and strictly validate the entire configuration.
2. Calculate every child region for the current window dimensions.
3. Keep the invoking pane and close all other panes in its window.
4. Assign the invoking pane to the first pane node in depth-first order.
5. Create the remaining panes using the invoking pane's working directory.

An unexpected tmux error after step 3 can leave a partially constructed layout.
Configuration and size errors are detected before step 3.

Use this command to close every other pane without applying a layout:

```console
tmu layout reset
```

## Limits

- Configuration version: exactly `1`
- Layout tree depth: at most 32
- Panes per layout: at most 100
- Children per split: at least 2
- Weight: 1 through 10,000 when specified
- Stack count: 1 through 1,000

## Migration from saved tmux strings

`tmu layout add` and raw tmux layout strings are no longer supported. Replace an
old entry such as:

```json
{
  "layouts": {
    "coding": "b25f,80x24,0,0,2"
  },
  "stack_count": 30
}
```

with a versioned split tree like the complete example above. tmu rejects the old
format with a configuration decoding error rather than guessing its structure.
