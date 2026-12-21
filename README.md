# sand

A falling-sand simulator that runs in your terminal, written in Go with zero third-party dependencies.

Drop sand, water, and brick walls with the mouse and watch them pile, sink, and flow.

## Requirements

- Go 1.27.1 (see `go.mod`; the code itself only needs Go 1.21+ for `min`/`max`)
- An interactive terminal with 24-bit color and SGR mouse reporting
  - **Windows:** Windows Terminal (recommended) or a modern console on Windows 10+ with VT output support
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

The game must own an interactive terminal. If stdin or stdout is redirected (pipes, CI, non-TTY shells), it exits with a clear error instead of hanging.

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

Row 1 is the toolbar and shows the active tool, brush diameter, and key hints. While paused, the pause section turns amber and reads `PAUSED space resume` in place of `space pause` and `c clear`. On very narrow terminals the toolbar is truncated from the right.

## How it runs

1. **Startup** — `cmd/sand/main.go` calls `term.Open()`, which switches to the alternate screen, hides the cursor, turns off line buffering/echo, and enables mouse reporting. It then creates a `game.Game` (a `sim.Grid` sized `width × (height−1)`) and a `render.Renderer`.
2. **Event loop** — the loop selects on three sources:
   - **Input events** from the terminal goroutine. Keys and mouse events go straight into `game.HandleEvent`; painting changes grid cells immediately, and `q`/`Ctrl+C` leaves the loop.
   - **A 60 Hz ticker** (`time.Second / 60`). Each tick polls the terminal size, resizes the grid and renderer if needed, calls `game.Step()` (a no-op while paused), builds the toolbar snapshot, and writes the frame returned by `render.Frame`.
   - **OS signals** (`SIGINT`, `SIGTERM`) for a clean exit.
3. **Each frame** — simulation advances one step, then rendering produces either a small ANSI byte slice containing only the cells/toolbar parts that changed, or `nil` when nothing changed (so a paused, idle screen writes zero bytes).
4. **Shutdown** — `term.Close()` writes the leave-screen sequence (restores the main screen and cursor, disables mouse reporting) and restores the original terminal modes. Read/write/restore errors are always reported to stderr; they are not swallowed.
5. **Resizing** — a terminal resize changes the grid dimensions; existing content is re-anchored to the **bottom-left**, so the floor stays under your sand, and the renderer forces one full redraw. If the window is too small to hold the toolbar plus one canvas row, nothing is drawn until it grows.

## How it works

### Simulation — `internal/sim`

Pure logic with no I/O. `Grid` stores a flat `[]Element` slice (`Empty`, `Sand`, `Water`, `Wall`) plus a per-frame `moved` mask and a seeded `math/rand` source.

- Rows are scanned **bottom-up**; the horizontal direction alternates every frame to avoid bias. The `moved` mask prevents a particle that was pushed or swapped into a not-yet-scanned cell from advancing a second time in the same frame.
- `tryMove` swaps source and destination and marks both cells. Sand may move into `Empty` or `Water` (so sand sinks and displaces water upward); water may move into `Empty` only. Walls never move.
- **Sand:** try straight down, then the two diagonals in random order.
- **Water:** try straight down, then the two diagonals in random order, then slide sideways up to 4 cells in a random direction, falling back to the opposite direction.
- Because particles only swap with each other or move into empty cells, counts of sand, water, and wall are conserved (covered by a test).
- `NewGrid(w, h, seed)` is deterministic for a fixed seed, which makes tests reproducible.
- `Resize` copies the overlapping region from the bottom-left corner of the old grid into the new one.

### Game state — `internal/game`

Turns terminal events into world edits. Keys map to tools, pause, clear, and brush radius (0–8, i.e. diameter 1–17). Mouse coordinates are converted from terminal cells to canvas cells (`y − 1`, because row 0 is the toolbar). A left press starts a stroke, drags are joined with Bresenham line interpolation so fast mouse movement leaves no gaps, and the right button paints `Empty`. The brush is a circle (`dx² + dy² ≤ r²`) clamped to the grid. Mouse presses outside the canvas are ignored; drags are clamped so a stroke continues along the edge.

### Rendering — `internal/render`

Each cell is drawn as a single space with a **24-bit background color** escape. Colors come from `cellColor(element, x, y)`, which hashes the position for a stable shade — four sand tones, three water tones, and a baked brick pattern for walls (rows of bricks with mortar joints) — so texture never flickers between frames.

`Renderer.Frame` keeps the previous frame's cells, the previous toolbar bytes, and the canvas size:

- First frame and every frame after a resize: emit `\x1b[2J`, draw the toolbar at row 1, and paint every cell.
- Later frames: the toolbar row is rewritten only when `UIState` (selected tool, brush radius, pause) changes. For the canvas, unchanged cells end a run; each run of changed cells gets one cursor-position escape, a background-color escape whenever the color changes, then spaces for the cells. Every non-empty frame ends with `\x1b[0m`.
- No visible change anywhere → returns `nil`.

The toolbar is built from styled text segments and padded/truncated to the terminal width; the active tool chip uses the element's own color as its background.

### Terminal layer — `internal/term`

Shared code defines `Event` (key, mouse down/drag/up with button and cell coordinates) and the `Terminal` interface (`Size`, `Events`, `Err`, `Close`), plus the enter/leave screen sequences. Each platform fills in `open()`:

- **Unix (`term_unix.go`, `term_linux.go`, `term_darwin.go`):** raw mode via termios `ioctl` (constants differ per OS). A reader goroutine feeds stdin bytes into `parser.go`, which decodes UTF-8 keys and SGR mouse reports (`ESC [ < code ; col ; row M/m`) across arbitrary read chunk boundaries; drag events have bit 32 set, wheel events are ignored. Terminal size comes from `TIOCGWINSZ`.
- **Windows (`term_windows.go`, `winapi_windows.go`):** console modes are switched to disable line input, echo, processed input, and Quick Edit, and to enable window/mouse input; stdout gets `ENABLE_VIRTUAL_TERMINAL_PROCESSING`. A reader goroutine calls `ReadConsoleInputW` and decodes the 20-byte `INPUT_RECORD` structs with `encoding/binary` (key-down Unicode chars, mouse button state and movement flags, viewport origin subtracted from mouse coordinates). Terminal size comes from `GetConsoleScreenBufferInfo`.
- Event channels are buffered (64); if the game loop falls behind, fresh events are dropped rather than blocking the reader. Fatal read errors are stored and surfaced through `Err()` when the channel closes.

### Dependency direction

`cmd/sand` → `game`, `render`, `term`; `game` → `sim`, `term`; `render` → `sim`; `sim` imports only the standard library. Nothing imports `game` except the entry point, and `sim`/`render` contain no terminal I/O, so they are testable headlessly.

## File structure

```text
sand/
├── cmd/sand/
│   ├── main.go            # term.Open, run loop, tick(), draw, canvasSize
│   └── main_test.go       # headless loop tests using a fake Terminal
├── internal/
│   ├── sim/               # pure world simulation (no I/O)
│   │   ├── element.go     # Element enum + String()
│   │   ├── grid.go        # Grid, NewGrid, At/Set, Clear, Count, Resize, Step, tryMove
│   │   ├── rules.go       # sand/water movement, sideways flow, randomDir
│   │   └── grid_test.go   # falling, piles, displacement, spread, conservation, seed, resize
│   ├── game/
│   │   ├── game.go        # tool state, HandleEvent, brush circle, Bresenham line
│   │   └── game_test.go   # hotkeys, pause, clear, paint, drag, erase, resize
│   ├── render/
│   │   ├── palette.go     # element colors, brick pattern, position hash
│   │   ├── toolbar.go     # UIState, toolbar segments, ANSI style helpers
│   │   ├── renderer.go    # Renderer, Resize, Frame() diffing, cursor/bg escapes
│   │   └── renderer_test.go # toolbar visibility, diff-only redraw, resize, palette
│   └── term/
│       ├── term.go        # Event/Terminal types, Open(), Err holder, screen sequences
│       ├── parser.go      # key + SGR mouse byte-stream parser (used by Unix)
│       ├── parser_test.go # key, mouse, split-sequence, UTF-8 tests
│       ├── term_unix.go   # raw mode, ioctl helpers, reader loop, size, close
│       ├── term_linux.go  # Linux ioctl/termios constants
│       ├── term_darwin.go # macOS ioctl/termios constants
│       ├── term_windows.go   # Windows console setup, input records, mouse mapping
│       └── winapi_windows.go # Win32 bindings, structs, INPUT_RECORD layout
├── bin/                   # local build output (gitignored)
├── mdfiles/               # rules baseline kept untouched (gitignored)
├── go.mod                 # module sand, Go 1.27.1, no requirements
├── .gitignore             # /bin/, *.exe, /mdfiles/, /AGENTS.md
├── AGENTS.md              # repo-specific rules for coding agents
└── README.md
```

## Verify

All tests are deterministic and headless — they do not need a real terminal.

```sh
gofmt -l .                 # should print nothing
go vet ./...
go test ./... -count=1
go build ./...
```

Cross-compile checks (the terminal layer is build-tagged per OS, so changing it means checking all three):

```powershell
$env:GOOS='linux';  go vet ./... ; go build ./cmd/sand
$env:GOOS='darwin'; go vet ./... ; go build ./cmd/sand
```

## Known limits

- Terminal cells are roughly twice as tall as they are wide, so brush circles look slightly oval and the world grid is coarse.
- One-cell-per-frame gravity: sand falls at 60 cells/second.
- No save/load, no element reactions beyond sand/water displacement.
- Truecolor is assumed; 256-color-only terminals will show wrong colors.
- Linux and macOS code paths are compile-checked; runtime testing so far has been on Windows.
