# sand

A falling-sand simulator that runs in your terminal, written in Go with zero third-party dependencies.

Drop sand, water, fire, gas, gunpowder, acid, and brick walls with the mouse and watch them pile, sink, burn, rise, and dissolve.

## Requirements

- Go 1.27.1 (see `go.mod`; the code itself only needs Go 1.21+ for `min`/`max`)
- An interactive terminal with 24-bit color and SGR mouse reporting
  - **Windows:** Windows Terminal (recommended) or a modern console on Windows 10+ with VT output support
  - **Linux / macOS:** any xterm-compatible terminal (kitty, Alacritty, iTerm2, GNOME Terminal, …)
- Any-event mouse tracking (DEC mode 1003) for the brush outline to follow the mouse without holding a button. Terminals without it still work; the outline updates while dragging.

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
| `5` | Select **Fire** |
| `6` | Select **Gas** |
| `7` | Select **Gunpowder** |
| `8` | Select **Acid** |
| Mouse move | Move the visible brush outline |
| Left mouse drag | Paint with the selected element |
| Right mouse drag | Erase |
| `-` | Shrink the brush (diameter 1–17 cells) |
| `+` or `=` | Grow the brush (diameter 1–17 cells) |
| `Space` or `P` | Pause / resume |
| `C` | Clear the world |
| `Q` or `Ctrl+C` | Quit |

Row 1 is the toolbar. Each tool is a compact chip showing its hotkey, an icon, and its name (`1∴Sand`, `5▲Fire`, `7◆Powder` for gunpowder, …); the active chip uses that element's color. While paused, the pause section turns amber and reads `PAUSED space resume` in place of `space pause` and `c clear`. On very narrow terminals the toolbar is truncated from the right without splitting a UTF-8 character.

## How it runs

1. **Startup** — `cmd/sand/main.go` calls `term.Open()`, which switches to the alternate screen, hides the cursor, turns off line buffering/echo, and enables mouse reporting, including any-event tracking for hover. It then creates a `game.Game` (a `sim.Grid` sized `width × (height−1)`) and a `render.Renderer`.
2. **Event loop** — the loop selects on three sources:
   - **Input events** from the terminal goroutine. Keys select tools, toggle pause, clear, resize the brush, or quit. Mouse down/drag edits grid cells immediately; mouse move only updates the visible brush position. `q`/`Ctrl+C` leaves the loop.
   - **A 60 Hz ticker** (`time.Second / 60`). Each tick polls the terminal size, resizes the grid and renderer if needed, calls `game.Step()` (a no-op while paused), snapshots the UI state, and writes the frame returned by `render.Frame`.
   - **OS signals** (`SIGINT`, `SIGTERM`) for a clean exit.
3. **Each frame** — simulation advances one step, then rendering produces either a small ANSI byte slice containing only the cells and toolbar parts that changed, or `nil` when nothing changed (so a paused, idle screen with a still mouse writes zero bytes).
4. **Shutdown** — `term.Close()` writes the leave-screen sequence (restores the main screen and cursor, disables mouse reporting) and restores the original terminal modes. Read/write/restore errors are always reported to stderr; they are not swallowed.
5. **Resizing** — a terminal resize changes the grid dimensions; existing content is re-anchored to the **bottom-left**, so the floor stays under your sand, and the renderer forces one full redraw. If the window is too small to hold the toolbar plus one canvas row, nothing is drawn until it grows.

## How it works

### Simulation — `internal/sim`

Pure logic with no I/O. `Grid` stores a flat `[]Element` slice, a per-cell `life` slice (fire lifetime and acid potency), a per-frame `moved` mask, and a seeded `math/rand` source.

- **Elements:** `Empty`, `Sand`, `Water`, `Wall`, `Fire`, `Gas`, `Gunpowder`, `Acid`.
- Rows are scanned **bottom-up**; the horizontal direction alternates every frame to avoid bias. The `moved` mask prevents a particle that was pushed or swapped into a not-yet-scanned cell from advancing a second time in the same frame.
- `tryMove` swaps source and destination and marks both cells; per-element `life` stays with fire and acid instead of leaking into the element that displaces it. `flow` slides a liquid or gas sideways through passable cells and carries its life along.
- **Sand:** fall straight down, then the two diagonals in random order. Sinks through empty cells, water, fire, gas, and acid.
- **Gunpowder:** falls like sand, but catches fire when adjacent to fire.
- **Water:** fall straight down, then the two diagonals, then slide sideways up to 4 cells in a random direction, falling back to the opposite direction. Water only moves into empty cells.
- **Gas:** rise straight up through empty cells, water, or acid, then diagonally up, then drift sideways up to 3 cells. Gas bubbles up through liquids and collects under ceilings.
- **Fire:** burns for a random 16–35 frames, drifts upward, ignites adjacent gas and gunpowder, and is put out when it touches water.
- **Acid:** moves like water and corrodes one adjacent sand, gunpowder, or wall cell per frame with element-specific odds. Each dissolve spends one point of its 24-point potency; at zero potency the acid disappears. It does not dissolve water, gas, fire, or other acid.
- Because particles only swap with each other or move into empty cells, counts of inert particles are conserved (covered by tests). Fire and acid are intentionally consumed by their reactions.
- `NewGrid(w, h, seed)` is deterministic for a fixed seed, which makes tests reproducible.
- `Resize` copies the overlapping region from the bottom-left corner of the old grid into the new one.

### Game state — `internal/game`

Turns terminal events into world edits and brush state. Keys map to tools, pause, clear, and brush radius (0–8, i.e. diameter 1–17). `-` shrinks, `+` or `=` grows.

Mouse coordinates are converted from terminal cells to canvas cells (`y − 1`, because row 0 is the toolbar). A left press starts a stroke, drags are joined with Bresenham line interpolation so fast mouse movement leaves no gaps, and the right button paints `Empty`. The brush is a circle (`dx² + dy² ≤ r²`) clamped to the grid. Mouse presses outside the canvas are ignored; drags are clamped so a stroke continues along the edge.

Hover moves are tracked separately from painting: the game stores the last canvas cell under the mouse and whether it is inside the canvas. Hovering the toolbar or moving outside the grid hides the brush outline. `Cursor()` exposes that state to the renderer.

### Rendering — `internal/render`

Each cell is drawn as a single space with a **24-bit background color** escape. Colors come from `cellColor(element, x, y)`, which hashes the position for a stable shade so texture never flickers between frames:

- four sand tones, three water tones, and a baked brick pattern for walls (rows of bricks with mortar joints)
- four fire tones, four pale-cyan gas tones, four violet-grey gunpowder tones, and four lime acid tones

The brush is drawn as a **tinted outline ring** along the edge of the brush circle: ring cells mix their underlying color 60% toward white, so the ring stays visible without hiding the element inside it. The ring follows the cursor cell and changes shape when the brush radius changes, so you can see exactly what will be painted. Interior cells keep their normal element colors.

`Renderer.Frame` keeps the previous frame's **displayed colors**, the previous toolbar bytes, and the canvas size:

- First frame and every frame after a resize: emit `\x1b[2J`, draw the toolbar at row 1, and paint every cell.
- Later frames: the toolbar row is rewritten only when its bytes change. For the canvas, unchanged displayed colors end a run; each run of changed cells gets one cursor-position escape, a background-color escape whenever the color changes, then spaces for the cells. Every non-empty frame ends with `\x1b[0m`.
- Because the diff compares displayed colors rather than raw elements, moving the brush outline automatically repaints the cells the ring left and the cells it entered.
- No visible change anywhere → returns `nil`.

The toolbar is built from styled text segments and padded/truncated to the terminal width; clipping counts runes so a multi-byte icon is never cut in half. The active tool chip uses the element's own color as its background.

### Terminal layer — `internal/term`

Shared code defines `Event` (key, mouse down/drag/move/up with button and cell coordinates) and the `Terminal` interface (`Size`, `Events`, `Err`, `Close`), plus the enter/leave screen sequences. Each platform fills in `open()`:

- **Unix (`term_unix.go`, `term_linux.go`, `term_darwin.go`):** raw mode via termios `ioctl` (constants differ per OS). A reader goroutine feeds stdin bytes into `parser.go`, which decodes UTF-8 keys and SGR mouse reports (`ESC [ < code ; col ; row M/m`) across arbitrary read chunk boundaries. Button drags set bit 32; buttonless motion (`code 35`) becomes a hover event; wheel events are ignored. Mouse modes 1000/1002/1003 are enabled so both dragging and hover work. Terminal size comes from `TIOCGWINSZ`.
- **Windows (`term_windows.go`, `winapi_windows.go`):** console modes are switched to disable line input, echo, processed input, and Quick Edit, and to enable window/mouse input; stdout gets `ENABLE_VIRTUAL_TERMINAL_PROCESSING`. A reader goroutine calls `ReadConsoleInputW` and decodes the 20-byte `INPUT_RECORD` structs with `encoding/binary`. Key-down Unicode chars become key events; mouse button state, movement flags, and viewport origin become down/drag/move/up events. Terminal size comes from `GetConsoleScreenBufferInfo`.
- Event channels are buffered (64); if the game loop falls behind, fresh events are dropped rather than blocking the reader. Fatal read errors are stored and surfaced through `Err()` when the channel closes.

### Dependency direction

`cmd/sand` → `game`, `render`, `term`; `game` → `sim`, `term`; `render` → `sim`; `sim` imports only the standard library. Nothing imports `game` except the entry point, and `sim`/`render` contain no terminal I/O, so they are testable headlessly.

## File structure

```text
sand/
├── cmd/sand/
│   ├── main.go            # term.Open, run loop, tick(), canvasSize
│   └── main_test.go       # headless loop tests using a fake Terminal
├── internal/
│   ├── sim/               # pure world simulation (no I/O)
│   │   ├── element.go     # Element enum + String()
│   │   ├── grid.go        # Grid, NewGrid, At/Set, Clear, Count, Resize, Step, tryMove, flow
│   │   ├── powder.go      # sand/gunpowder falling rules
│   │   ├── liquid.go      # water/acid movement, acid corrosion and potency
│   │   ├── fire.go        # fire lifetime, ignition, water extinguishing
│   │   ├── gas.go         # gas rising, bubbling, ceiling spread
│   │   ├── grid_test.go   # falling, piles, displacement, spread, conservation, seed, resize
│   │   └── rules_test.go  # fire, gas, gunpowder, acid, element names
│   ├── game/
│   │   ├── game.go        # tool state, HandleEvent, cursor tracking, hotkeys
│   │   ├── brush.go       # brush circle, Bresenham line, clamping
│   │   ├── game_test.go   # pause, clear, quit, painting, drag, erase, resize
│   │   └── controls_test.go # hotkeys, brush limits, cursor hover/drag
│   ├── render/
│   │   ├── palette.go     # element colors, brick pattern, outline tint
│   │   ├── toolbar.go     # UIState, compact icon chips, UTF-8-safe clipping
│   │   ├── renderer.go    # Renderer, Resize, Frame() diffing, brush overlay
│   │   ├── renderer_test.go # diff-only redraw, resize, palette, toolbar
│   │   ├── toolbar_test.go  # all chips fit, rune-safe clipping
│   │   └── brush_test.go    # outline ring shape and hover redraw
│   └── term/
│       ├── term.go        # Event/Terminal types, Open(), Err holder, screen sequences
│       ├── parser.go      # key + SGR mouse byte-stream parser (used by Unix)
│       ├── parser_test.go # key, mouse, hover, split-sequence, UTF-8 tests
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
- Reactions are deliberately simple: gunpowder burns instead of exploding, and there is no heat, pressure, steam, or smoke simulation.
- No save/load.
- Truecolor is assumed; 256-color-only terminals will show wrong colors.
- The hover outline needs any-event mouse tracking (DEC 1003); without it the ring only updates while dragging.
- Toolbar icons are single-cell Unicode glyphs; a font without one will use a fallback glyph.
- Linux and macOS code paths are compile-checked; runtime testing so far has been on Windows.
