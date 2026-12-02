# firpty

[![CI](https://github.com/kfet/firpty/actions/workflows/ci.yml/badge.svg)](https://github.com/kfet/firpty/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/kfet/firpty.svg)](https://pkg.go.dev/github.com/kfet/firpty)
[![Go Report Card](https://goreportcard.com/badge/github.com/kfet/firpty)](https://goreportcard.com/report/github.com/kfet/firpty)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

A Go-native, tmux-free terminal multiplexer for driving interactive
processes. Extracted from the [fir](https://github.com/kfet/fir)
coding-agent harness, where it serves as a fallback for the `tmux-driver`
skill on systems without tmux.

## Features

- Named sessions with multiple windows (`session:window` addressing)
- Send text + Enter, send raw bytes, capture rendered output
- Wait for a regex pattern with timeout
- Records OSC 7577 (Program Resume Protocol) sequences a program emits
- Built-in VT100/ANSI screen emulator with scrollback
- Unix-socket JSON-RPC server (`firpty serve`) + tiny CLI client
- 100% unit-test coverage of the core package (real PTY/exec wrappers
  excluded via `.covignore`)

## Install

```bash
go install github.com/kfet/firpty/cmd/firpty@latest
```

## Use as a library

```go
m := firpty.NewManager()
sess, err := m.New("myproj", "shell")
_ = m.Send(sess.Name, "echo hello")
out, _ := m.Capture(sess.Name, 50)
fmt.Println(out)
_ = m.KillWindow("myproj", "shell")
```

## Use the CLI

```bash
firpty serve &                  # starts server on $FIRPTY_SOCKET_DIR/pty.sock
firpty new myproj shell
firpty send myproj 'echo hi'
firpty wait  myproj 'hi' 5
firpty capture myproj 50
firpty kill myproj
firpty shutdown
```

## Testing OSC 7577 reporters

The screen keeps the body of every OSC 7577
([Program Resume Protocol](https://www.superlogical.com/rex/docs/build/program-resume))
sequence a window's program emits — `ESC ] 7577;… BEL` or `… ESC \`, even
when split across reads — without changing the rendered grid. The last
64 are kept, oldest first. `firpty osc` prints them one per line;
`--clear` forgets them after printing.

A window's command runs under `$SHELL -c`, so extra environment is set
inline in the command:

```bash
firpty win t app 'OSC7577_TOKEN=test-token my-program'
firpty wait t:app 'ready' 10
firpty osc t:app            # 7577;…  one body per line
firpty osc t:app --clear    # print, then forget
```

Library: `Manager.OSC(target, clear)` / `Screen.OSC()`; server method `osc`
(`{"target": "...", "clear": false}` → `["7577;…", …]`).

## Test

```bash
make test          # runs with -race -shuffle=on, gates on 100% coverage
make open_coverage # HTML report
```

## License

MIT — see [LICENSE](LICENSE).
