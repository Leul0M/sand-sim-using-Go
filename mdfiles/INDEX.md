# Rule Index & Keyword Map

Use this index to jump straight to the rule document matching your task without loading every file into context.

## Quick Search Across `mdfiles/`
```bash
rg -n "^> \*\*Keywords:" .
```
PowerShell fallback:
```powershell
Select-String -Path (Get-ChildItem -Recurse -Filter *.md).FullName -Pattern "^\> \*\*Keywords:"
```

## Golden Master -> Project Copy Workflow
Keep this original `mdfiles/` folder untouched as your universal baseline. When starting a new project:
1. **Copy to project root:** Copy `AGENTS.md` (and `CLAUDE.md` if using Claude Code) to the project root, along with the rule folders relevant to that project.
2. **Prune unused modules on Day 1:** Delete folders/docs the project does not use (e.g., remove `designs/` and `rules/design-linting.md` on a CLI/backend-only repo) and delete their rows from that project's `AGENTS.md`.
3. **Specialize the project copy over time:** Fill in `AGENTS.md` commands and project landmines, keep core universal invariants intact, and convert recurring project mistakes into mechanical lint/type checks (`rules/mechanical-guardrails.md`).
4. **Promote universal wins intentionally:** Only copy genuinely project-agnostic improvements back into the untouched master `mdfiles/` folder—never project-specific quirks.

## Task-to-Rule Lookup

| If You Are Searching For... | Read Document | Key Sections |
| :--- | :--- | :--- |
| Root template, commands, boundaries, triggers | [`AGENTS.md`](AGENTS.md) | `Project Profile`, `Hard Boundaries`, `Rule Router` |
| Claude Code compatibility import | [`CLAUDE.md`](CLAUDE.md) | `@AGENTS.md` 1-line bridge |
| File/function limits, exports, comments, types, deps, lint | [`rules/code-rules.md`](rules/code-rules.md) | `Code Shape`, `Comment Discipline`, `Safety`, `Verification` |
| `ripgrep`, `ast-grep`, how/why trace, callers, `@tag` | [`rules/code-search-navigation.md`](rules/code-search-navigation.md) | `Hypothesis-First`, `Tiered Search`, `How & Why Trace` |
| Secrets, `.env`, IDOR/BOLA, SQLi, XSS, SSRF, path traversal | [`rules/security-rules.md`](rules/security-rules.md) | `Secrets`, `Authz`, `Injection`, `Uploads` |
| Stack traces, root-cause debug, TDD-first, tests, evidence | [`rules/debugging-and-testing.md`](rules/debugging-and-testing.md) | `Debugging Protocol`, `Test Quality`, `Verification Artifacts` |
| Commits, Conventional Commits, anti-slop prose, plain-English summary | [`rules/git-and-pr-workflow.md`](rules/git-and-pr-workflow.md) | `Git Boundaries`, `Anti-Slop Prose`, `Plain-English Summary` |
| Post-mistake hardening, ESLint boundaries, Ruff, `ast-grep` | [`rules/mechanical-guardrails.md`](rules/mechanical-guardrails.md) | `Hardening Loop`, `Module Boundaries`, `Pattern Gates` |
| Stylelint, ESLint (`jsx-a11y`, Tailwind), Biome, `lint:design` | [`rules/design-linting.md`](rules/design-linting.md) | `Stylelint`, `ESLint`, `Biome`, `CI Wiring` |
| Multi-file plans, ambiguities, adversarial self-review | [`project-planning/planning-protocol.md`](project-planning/planning-protocol.md) | `Inspect First`, `Clarification`, `Adversarial Self-Review` |
| Feature folders, shared `lib/`, barrels, import direction | [`folder-structure/project-layout.md`](folder-structure/project-layout.md) | `Directory Map`, `Placement Rules`, `Boundaries` |
| REST/RPC names, status codes, DTOs, error JSON, pagination | [`api-design-rules/api-standards.md`](api-design-rules/api-standards.md) | `Validation`, `Status Codes`, `Error Envelope` |
| Migrations, rollback, N+1, transactions, `CONCURRENTLY` | [`database/database-migrations.md`](database/database-migrations.md) | `Safety Boundaries`, `Migration Hygiene`, `Queries` |
| Structured logs, `requestId`, PII/secret redaction, error wrapping | [`observability/logging-errors.md`](observability/logging-errors.md) | `Error Discipline`, `Structured Logs`, `Redaction` |
| Anti-AI-slop UI, tokens, contrast, spacing, typography, states | [`designs/design-system.md`](designs/design-system.md) | `AI Slop`, `Color & Tokens`, `Components`, `States` |
| Curated WCAG color palettes, surface ladders, non-flat examples | [`designs/examples/color-palettes.md`](designs/examples/color-palettes.md) | `Warm Paper`, `Cool Slate`, `Sage`, `Sandstone`, `Graphite` |
| Non-flat backgrounds, 3-tier surfaces, subtle grids, hero layouts | [`designs/examples/depth-and-layouts.md`](designs/examples/depth-and-layouts.md) | `Surface Ladder`, `Background Craft`, `Layout Structures` |
| Playwright MCP, `ui-audit.mjs`, Axe WCAG, console/5xx gates | [`designs/visual-verification.md`](designs/visual-verification.md) | `Playwright MCP`, `Audit Script` |
| Final UI review checklist, screenshots, Tab/`:focus-visible` | [`designs/review-ui-checklist.md`](designs/review-ui-checklist.md) | `Runtime Health`, `Keyboard`, `Evidence` |
