# AGENTS.md

Baseline rules live untouched in [`mdfiles/`](mdfiles/INDEX.md). This file specializes them for this repository.

## Project Profile (Customize Per Repo)

- **Project Name:** `sand` — a terminal falling-sand simulator
- **Stack / Package Manager:** Go 1.27 (module `sand`), standard library only, zero third-party dependencies
- **Fast Scoped Commands (Prefer During Iteration):**
  - Test single package: `go test ./internal/sim -count=1`
  - Vet single package: `go vet ./internal/game`
  - Format check: `gofmt -l .`
  - Cross-compile check: `$env:GOOS='linux'; go vet ./...` and `$env:GOOS='darwin'; go vet ./...`
- **Full Verification Commands (Run Before Finishing):**
  - Build: `go build ./...`
  - Vet: `go vet ./...`
  - Full test suite: `go test ./... -count=1`
  - Interactive run (needs a real terminal): `go run ./cmd/sand`
- **Project Landmines & Overrides:**
  - No third-party modules; ask before adding one. Standard library only.
  - OS-specific terminal code sits behind build tags in `internal/term/`: `term_windows.go` + `winapi_windows.go`, `term_unix.go`, `term_linux.go`, `term_darwin.go`. Any edit there must vet cleanly for windows, linux, and darwin.
  - The app refuses redirected stdin/stdout on purpose; interactive features cannot be verified by piping input.
  - `bin/` is local build output and gitignored.

## Hard Boundaries

- **Always:** Inspect existing code before editing; run targeted checks after edits and full verification with observed evidence before reporting done; state unverified gaps honestly.
- **Ask First:** Before adding third-party dependencies, changing the `term.Event`/`term.Terminal` contract, or changing element simulation rules that existing tests lock in.
- **Never:** Hardcode secrets, silence type errors or vet warnings, or leave post-fix comments.

## Rule Router & Non-Negotiable Invariants

| Trigger / Scope | Document | Key Invariant (Always Active) |
| :--- | :--- | :--- |
| **Any code edit, lint, or test** | [`mdfiles/rules/code-rules.md`](mdfiles/rules/code-rules.md) | No swallowed errors, no suppression, files ~200 lines, functions ~40 lines, comments only for non-obvious contracts |
| **Finding symbols, callers, how/why** | [`mdfiles/rules/code-search-navigation.md`](mdfiles/rules/code-search-navigation.md) | Read-only trace from entry points with bounded reads |
| **Bugs, test failures, new tests** | [`mdfiles/rules/debugging-and-testing.md`](mdfiles/rules/debugging-and-testing.md) | Reproduce first, fix root cause, deterministic tests |
| **New files, folders, imports** | [`mdfiles/folder-structure/project-layout.md`](mdfiles/folder-structure/project-layout.md) | Feature-first packages under `internal/`; one-way deps: `cmd` → `game`/`render`/`term` → `sim`; no `utils/` |
| **>2 files or unclear specs** | [`mdfiles/project-planning/planning-protocol.md`](mdfiles/project-planning/planning-protocol.md) | Inspect, clarify, small slices, adversarial self-review |
| **Trust-boundary input** | [`mdfiles/rules/security-rules.md`](mdfiles/rules/security-rules.md) | Validate terminal input sizes/coords; never index out of bounds |
| **Repeated mistakes** | [`mdfiles/rules/mechanical-guardrails.md`](mdfiles/rules/mechanical-guardrails.md) | Convert recurring slips into tests |

## Standard Execution Loop

1. Locate and read the relevant files first.
2. Plan small slices when a change spans more than two files or the spec is unclear.
3. Implement minimally; keep simulation pure logic separate from I/O.
4. Verify with `gofmt -l .`, `go vet ./...` across GOOS targets, and `go test ./... -count=1`.
5. Report changed files, how and why, and only commands actually run.
