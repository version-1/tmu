# Project instructions

## Language

- 特に指定がなければ、日本語で応答する。

## Development

- Go 1.26 を使用する。
- tmux との通信は必ず control mode (`tmux -C`) を通す。
- control client の暗黙の current target を信用せず、呼び出し元の
  `$TMUX_PANE` または対象 client を明示する。
- tmux control mode、pane layout、session/window 操作を変更するときは、
  `.agents/skills/tmux-control-mode/SKILL.md` を読む。
- 外部 I/O、状態、表示ロジックを分離し、tmux を変更しない unit test を優先する。

## Verification

```console
go test -race ./...
go vet ./...
go build ./cmd/tmu
```
