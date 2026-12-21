# sand

A falling-sand simulator that runs in your terminal, written in Go with zero third-party dependencies.

Drop sand, water, and brick walls with the mouse and watch them pile, sink, and flow.

## Requirements

- Go 1.27.1 (see `go.mod`; the code itself only needs Go 1.21+ for `min`/`max`)
- An interactive terminal with 24-bit color and SGR mouse reporting
  - **Windows:** Windows Terminal (recommended) or a modern console on Windows 10+
  - **Linux / macOS:** any xterm-compatible terminal (kitty, Alacritty, iTerm2, GNOME Terminal, …)

## Run

```sh
go run ./cmd/sand
```

Or build once and run the binary:

```sh
go build -o bin/sand ./cmd/sand
./bin/sand          # Windows: .\bin\sand.exe
```

## Controls

| Input | Action |
| :--- | :--- |
| `1` | Select **Sand** |
| `2` | Select **Water** |
| `3` | Select **Wall** (brick) |
| `4` or `E` | Select **Erase** |
| Left mouse drag | Paint with the selected element |
| Right mouse drag | Erase |
| `[` / `]` | Shrink / grow the brush (diameter 1–17 cells) |
| `Space` or `P` | Pause / resume |
| `C` | Clear the world |
| `Q` or `Ctrl+C` | Quit |

The toolbar on row 1 shows the active tool, brush diameter, and keys. While paused it turns amber and reads `PAUSED space resume`.

## How it works

Simulation runs at 60 frames per second on a grid of terminal cells. Row 0 is the toolbar; the rest is the canvas.

- **`internal/sim`** — the cellular world. Elements are `Empty`, `Sand`, `Water`, `Wall`.
  - Sand falls straight down, or slides diagonally off piles, and sinks through water.
  - Water falls, slides diagonally, then spreads sideways up to 4 cells per frame.
  - Walls never move.
  - Rows are scanned bottom-up with alternating horizontal direction, and a per-frame `moved` mask stops any particle from advancing twice in one frame. Particle counts are conserved.
- **`internal/game`** — input-to-world logic: element hotkeys, circular brush, line interpolation between mouse-drag samples, pause, clear, and resize anchored to the bottom-left so the floor stays put.
- **`internal/render`** — ANSI truecolor renderer. Each cell is a background-colored space with a deterministic per-position shade (sand grains, water ripple, brick pattern). Frames are diffed cell-by-cell, so only changed cells are written; an idle frame writes nothing.
- **`internal/term`** — raw-mode terminal ownership. Unix uses termios via `ioctl`; Windows uses the console API (`ReadConsoleInputW` for keys and mouse records, VT processing for output). Both enter the alternate screen, hide the cursor, enable SGR mouse reporting, and restore everything on exit.
- **`cmd/sand`** — wiring and the main loop.

## Verify

```sh
go vet ./...
go test ./... -count=1
```

Cross-compile checks:

```powershell
$env:GOOS='linux';  go build ./cmd/sand
$env:GOOS='darwin'; go build ./cmd/sand
```

## Known limits

- Terminal cells are roughly twice as tall as they are wide, so brush circles look slightly oval and the world grid is coarse.
- One-cell-per-frame gravity: sand falls at 60 cells/second.
- No save/load, no element reactions beyond sand/water displacement.
- Truecolor is assumed; 256-color-only terminals will show wrong colors.
