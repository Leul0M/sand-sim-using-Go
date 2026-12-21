# AGENTS.md

Copy this template (and the rule folders your project uses) into a project root (`AGENTS.md` must sit at the repo root). Keep the project-level `AGENTS.md` lean (<150 lines): **prune unused rule modules** for your stack, specialize commands and landmines for that repo, and keep the golden master folder untouched as your baseline template. If a repository already defines stricter rules, framework conventions, or tooling configs, follow the repository first and report any conflict.

> **Tool Compatibility:** For Claude Code alongside `AGENTS.md`, add a 1-line `CLAUDE.md` at the repo root containing `@AGENTS.md`.
> **Code Over Prose:** Whenever an agent repeats a mistake, convert the rule into a deterministic check (type, lint rule, or test via [`rules/mechanical-guardrails.md`](rules/mechanical-guardrails.md)) rather than piling up Markdown prose.

## Project Profile (Customize Per Repo)

- **Project Name:** `<project-name>`
- **Stack / Package Manager:** `<e.g., Next.js, TypeScript, Postgres | pnpm>`
- **Fast Scoped Commands (Prefer During Iteration):**
  - Test single file: `<e.g., pnpm vitest run path/to/file.test.ts>`
  - Lint single file: `<e.g., pnpm eslint path/to/file.ts>`
  - Type-check: `<e.g., pnpm tsc --noEmit>`
- **Full Verification Commands (Run Before Finishing):**
  - Dev server: `<e.g., pnpm dev>`
  - Full lint & format: `<e.g., pnpm lint>`
  - Full test suite: `<e.g., pnpm test>`
  - Design lint / UI audit: `<e.g., pnpm lint:design && pnpm audit:ui>`
- **Project Landmines & Overrides:** `<e.g., Use uv instead of pip; never edit generated files in src/gen/>`

## Hard Boundaries

- **Always:** Inspect existing code and scripts before editing; run targeted checks after edits and full verification with observed evidence before reporting done; state unverified gaps honestly.
- **Ask First:** Before adding third-party dependencies, changing database schemas or public API contracts, deleting data/tests, or making large multi-module architectural changes.
- **Never:** Hardcode or commit secrets/credentials, force-push or bypass git hooks (`--no-verify`), silence type errors or linter rules to pass checks, leave post-fix comments, or run destructive DB commands outside local ephemeral containers.

## Rule Router & Non-Negotiable Invariants

Read the matching document before editing. Check [INDEX.md](INDEX.md) for keyword lookups and the Golden Master -> Project workflow.

| Trigger / Scope | Document | Key Invariant (Always Active) |
| :--- | :--- | :--- |
| **Any code edit, lint, or test** | [`rules/code-rules.md`](rules/code-rules.md) | No swallowed errors, no type escapes, no suppression/post-fix/unneeded comments |
| **Finding symbols, callers, how/why** | [`rules/code-search-navigation.md`](rules/code-search-navigation.md) | Read-only how/why trace from entry points using `rg`/AST & bounded reads |
| **Auth, secrets, input, files, URLs** | [`rules/security-rules.md`](rules/security-rules.md) | Parameterize queries, sanitize paths/HTML/URLs, enforce object-level authz (`orgId`/`userId`) |
| **Bugs, test failures, new tests** | [`rules/debugging-and-testing.md`](rules/debugging-and-testing.md) | Reproduce first, write failing test first (TDD), fix root cause, leave zero fix comments |
| **Commits, branches, diffs, PRs** | [`rules/git-and-pr-workflow.md`](rules/git-and-pr-workflow.md) | Atomic scoped commits, anti-slop prose, verified command evidence, inspect `git diff` |
| **Repeated mistakes or CI rules** | [`rules/mechanical-guardrails.md`](rules/mechanical-guardrails.md) | Convert recurring agent mistakes into deterministic lint/type/AST checks over prose |
| **>2 files, schemas, or unclear specs** | [`project-planning/planning-protocol.md`](project-planning/planning-protocol.md) | Inspect files first, clarify ambiguities, run adversarial self-review on high-risk diffs |
| **New files, folders, or imports** | [`folder-structure/project-layout.md`](folder-structure/project-layout.md) | Feature-first placement, one-way dependencies, no generic `utils/` or `helpers/` folders |
| **REST/RPC endpoints, DTOs, errors** | [`api-design-rules/api-standards.md`](api-design-rules/api-standards.md) | Validate input schemas at boundary, enforce IDOR checks, return standard error envelope |
| **SQL, ORMs, schemas, migrations** | [`database/database-migrations.md`](database/database-migrations.md) | Parameterized queries, transactions for multi-step writes, reversible safe migrations |
| **Logs, error boundaries, telemetry** | [`observability/logging-errors.md`](observability/logging-errors.md) | Structured logs with `requestId`; never log secrets/PII or leak stack traces to clients |
| **UI components, CSS, tokens, copy** | [`designs/design-system.md`](designs/design-system.md) | No AI-slop clichés, curated palettes/depth in `designs/examples/`, 4.5:1 contrast |
| **CSS/Tailwind/a11y linter configs** | [`rules/design-linting.md`](rules/design-linting.md) | Pick ESLint+Stylelint OR Biome to mechanically block raw hex/arbitrary values |
| **Browser/contrast/overflow audit** | [`designs/visual-verification.md`](designs/visual-verification.md) | Run multi-viewport (`375/768/1280`) Axe + runtime error checks before UI sign-off |
| **Final UI visual & a11y review** | [`designs/review-ui-checklist.md`](designs/review-ui-checklist.md) | Inspect rendered screenshots, keyboard Tab/`:focus-visible`, and report verified routes |

## Standard Execution Loop

1. **Locate & Trace Read-Only:** Use `rules/code-search-navigation.md` to trace entry points, callers, and how/why the code behaves today.
2. **Clarify & Plan:** For non-trivial or ambiguous tasks, follow `project-planning/planning-protocol.md` before writing code.
3. **Implement Scoped Changes:** Keep diffs minimal; follow `rules/code-rules.md` and domain rules above.
4. **Verify With Evidence:** Run lint, type-check, tests (TDD for bugfixes), and UI audits after final edits; harden repeated failures via `rules/mechanical-guardrails.md`.
5. **Explain Clearly in Plain English:** Avoid opaque AI jargon. Point to the folders/files changed, state what the error or goal was, explain *how* and *why* you changed it using simple English with brief programming-concept explanations attached, and list only verified commands/outputs (`rules/git-and-pr-workflow.md`).
