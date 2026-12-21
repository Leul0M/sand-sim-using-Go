# Project Layout & Module Boundaries

> **Applies when:** Creating new files or directories, structuring new modules, or refactoring imports and boundaries.
> **Keywords:** folder structure, directory, architecture, modules, boundaries, placement, barrels, imports, layout.

Use this structure when starting new projects or organizing new modules. If a repository already uses a framework-mandated structure (such as Next.js App Router, Django apps, or Go `cmd/`/`internal/`) or established project conventions, follow the existing repository layout first.

> **Important for `AGENTS.md`:** Never copy a generic directory tree into an existing repository's `AGENTS.md` if the layout is already standard and inspectable—only document non-obvious boundary rules or project exceptions.

## Standard Directory Map

```text
project-root/
├── AGENTS.md                  # Master agent router copied from template
├── .env.example               # Documented environment variable placeholders (no secrets)
├── src/
│   ├── app/                   # Entrypoints, routing, layouts, API handlers (thin layer)
│   ├── features/              # Vertical domain slices (e.g., auth/, billing/, tasks/)
│   │   └── <feature>/
│   │       ├── components/    # UI components private to this feature
│   │       ├── hooks/         # Feature-specific state/query hooks
│   │       ├── services/      # Business logic and API/data calls for this feature
│   │       └── types.ts       # Feature-local types and validation schemas
│   ├── components/            # Truly shared, domain-agnostic UI primitives (Button, Modal)
│   ├── lib/                   # Shared infrastructure adapters (db client, logger, config)
│   └── types/                 # Shared cross-feature domain types and contracts
├── prisma/ | migrations/      # Database schema definitions & committed migration files
├── tests/                     # Integration, E2E tests, and shared test fixtures
├── scripts/                   # Repo automation (e.g., ui-audit.mjs, seed scripts)
└── docs/                      # Architecture notes, ADRs, and API specs
```

## Placement Rules
- **Feature-first by default:** Put components, state, services, and schemas inside `src/features/<feature>/` when they serve one domain. Do not scatter a single feature across top-level `components/`, `hooks/`, and `services/`.
- **Promote to shared only on reuse:** Move a component or helper to `src/components/` or `src/lib/` only when two or more unrelated features genuinely need it—not speculatively.
- **Keep entrypoints thin:** Files in `src/app/` (routes, pages, controllers, CLI commands) should only handle routing, input parsing, auth guards, and delegating to `features/` or `services/`.
- **No catch-all folders:** Never create `utils/`, `helpers/`, `common/`, `misc/`, or `stuff/` directories (`rules/code-rules.md`). Group shared code by capability (`lib/date-format.ts`, `lib/http-client.ts`, `lib/validation.ts`).
- **Tests & fixtures:** Colocate unit tests beside the module they test (`invoice-totals.test.ts`) or mirror `src/` inside `tests/unit/`, following whichever pattern the repo already uses. Keep multi-module integration, Playwright E2E/audit tests, and shared test factories in `tests/`.

## Module Boundaries & Dependency Direction
Enforce a one-way dependency flow so changes stay localized and circular imports cannot form:

```text
app / routes  --->  features/* (public surface)  --->  shared (components, lib, types)
```

- **Enforce boundaries mechanically (avoid blind barrel sprawl):** Do not import across features' internal private files. Enforce feature and layer boundaries with linter rules (`no-restricted-imports` / `eslint-plugin-boundaries` in [`rules/mechanical-guardrails.md`](../rules/mechanical-guardrails.md)), and expose explicit top-level public modules (`features/billing/public-api.ts` or top-level `index.ts` only if the repo already uses barrels without tree-shaking/bundler issues). Never create nested `index.ts` barrels in every subfolder or put logic inside `index.ts`.
- **Shared stays domain-blind:** `src/components/` and `src/lib/` must never import from `src/features/` or `src/app/`.
- **Separate I/O from pure logic:** Keep pure business calculations and validation separate from database queries, HTTP calls, and DOM rendering so core logic stays easy to unit test.
- **Respect file limits:** Keep every file under ~200 lines (`rules/code-rules.md`). When a module grows past that, split it by sub-responsibility inside the same feature directory.

## Naming Conventions
- Use `kebab-case` for directories and module files (`billing-summary.ts`, `user-profile.tsx`) unless the framework or existing repo requires `PascalCase` for UI component files (`UserProfile.tsx`).
- Name every file after what it contains or exports (`create-invoice.ts`, `invoice-schema.ts`), never after generic categories (`index2.ts`, `helpers.ts`).
