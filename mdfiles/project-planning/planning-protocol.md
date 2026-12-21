# Project Planning Protocol

> **Applies when:** Starting multi-file features, refactors, schema/API changes, or tasks with unclear requirements.
> **Keywords:** planning, spec-first, ambiguity, clarification, task breakdown, adversarial self-review, scope control, verification plan, assumptions.

Follow this protocol before writing code on non-trivial work. For small, clear, single-file fixes (such as a localized bug fix or copy edit), inspect the relevant files and execute directly without unnecessary ceremony.

## When to Plan First
Write a brief plan before modifying code whenever a task involves any of the following:
- Changes across more than 2 files or multiple modules.
- New features, pages, API endpoints, or database schema changes.
- Refactors that alter module boundaries, shared types, or public interfaces.
- Requirements with multiple valid interpretations or unclear edge cases.

## Inspect Before Planning
- **Never plan from memory:** Use [`rules/code-search-navigation.md`](../rules/code-search-navigation.md) to locate and read the actual files, types, scripts, and sibling implementations before proposing file paths, symbols, or steps.
- **Distinguish root cause vs. workaround:** For bug fixes, identify the root cause (`rules/debugging-and-testing.md`) before outlining code changes—do not plan speculative symptom patches.

## Ambiguity & Clarification Rules
- **Ask before guessing:** If a requirement is ambiguous in a way that affects user-visible behavior, data models, API contracts, permissions, or backwards compatibility, stop and ask concise, targeted questions before writing code (`rules/code-rules.md`).
- **Offer concrete options:** When asking for clarification, present 2–3 clear choices and highlight the recommended default rather than asking open-ended questions.
- **State explicit assumptions:** If the user asks you to decide or proceed without clarifying minor details, state every assumption explicitly in your plan and final summary.
- **Surface rule conflicts early:** If a requested change conflicts with `rules/code-rules.md`, `rules/security-rules.md`, `designs/design-system.md`, `api-design-rules/api-standards.md`, or existing repo tests/configs, raise the conflict instead of silently bending a rule.

## Spec-First Workflow
1. **Inspect existing context:** Read the relevant modules, types, configs, and tests first. Reuse existing patterns rather than inventing parallel ones.
2. **Define goal, scope & non-goals:** State in 2–4 sentences what success looks like, what is in scope, and what is explicitly out of scope.
3. **Lock down contracts & edge cases:** Before editing implementation files, settle:
   - Data shapes, migrations, and rollback safety (`database/database-migrations.md`).
   - API request/response/error contracts and auth scoping (`api-design-rules/api-standards.md`, `rules/security-rules.md`).
   - UI states (`empty`, `loading`, `error`, `disabled`) and responsive breakpoints (`designs/design-system.md`).
4. **Break down into verifiable steps:** Sequence the work so each step builds cleanly on the last and maps to a concrete check.
5. **Confirm when high-risk:** If the task is destructive, touches production schemas, or has major architectural tradeoffs, get user confirmation on the plan before implementing.

## Task Breakdown Rules
- **Keep slices small and ordered:** Break large work into steps of 1–3 related files (for example: schema/types -> backend logic/tests -> UI integration -> verification).
- **Map acceptance criteria to verification:** Every step must state the target files, expected outcome, and exact verification command or assertion (unit test, type-check, lint, API check, or `audit:ui`).
- **Identify risks up front:** Note any migrations, breaking changes, or external dependencies before touching files.

## Scope Control, Re-planning & Adversarial Self-Review
- **No silent scope creep:** Do not bundle unrelated refactors, formatting sweeps, or "nice-to-have" cleanups into the current task. Note separate issues briefly in your final summary so the user can prioritize them.
- **Re-plan on surprise:** If implementation reveals a wrong assumption, missing dependency, or hidden coupling, pause, update the plan, and adjust before pushing forward.
- **Pre-finish adversarial self-review (for multi-file or high-risk work):** Before declaring done on auth, billing, migrations, or multi-module changes, audit your own `git diff` from three critical angles:
  1. **Security & Boundaries:** Could any input bypass validation, leak secrets/PII, or violate IDOR/tenant scoping (`rules/security-rules.md`)?
  2. **Failure & Concurrency:** What breaks on empty/null inputs, retries, network timeouts, or concurrent writes?
  3. **Simplification & Slop:** Can anything be simplified, duplicated logic merged, or dead code/unneeded comments stripped (`rules/code-rules.md`)?
