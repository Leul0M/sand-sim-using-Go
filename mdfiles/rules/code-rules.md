# AI Coding Agent Rules

> **Applies when:** Every code edit, refactor, test update, or verification check.
> **Keywords:** modularity, exports, error handling, comments, docstrings, no post-fix comments, types, dependencies, linting, verification, code size, naming.

These rules apply to every codebase. If a project's own linter, formatter, or repo convention sets different limits, follow the project's config.

## Before You Start
- Discover the project's format, lint, type-check, and test commands (check `AGENTS.md`, `package.json`, `Makefile`, `pyproject.toml`, or CI config) before writing code.
- If no linter or type-checker is configured, note that in your summary. Do not invent tooling or add config files unless asked.
- Inspect existing callers, types, and neighboring patterns before changing any shared signature or behavior (`rules/code-search-navigation.md`).
- Only change what the task requires. Do not refactor, rename, or reformat unrelated code.
- If requirements are ambiguous or conflict with a rule, ask or surface the conflict instead of guessing (`project-planning/planning-protocol.md`).

## Code Shape & Modularity
- Aim to keep files under ~200 lines and functions under ~40 lines with shallow nesting (<= 2 levels via early returns/guard clauses) and <= 5 branches.
- **Pragmatic exception:** Do not split a cohesive linear pipeline, declarative schema/config, or lookup table into trivial micro-functions if doing so reduces readability. Never expand an existing file that already exceeds 200 lines—extract new logic into a separate focused module instead.
- Never duplicate non-trivial logic across files or patches; extract one shared helper or parameterize differences cleanly.

## Predictability & Grep-ability
- Prefer named exports over default exports wherever the language and framework allow it so symbols are easy to search and rename safely. Where a framework requires a default export (e.g., Next.js pages/routes), use it and move on.
- Use explicit, descriptive names for files, functions, and variables. Avoid generic catch-alls (`utils`, `helpers`, `common`, `data`, `temp`, `stuff`, `misc`); name files after what they contain.
- Put magic numbers and repeated configuration strings into named constants at the top of the file or in an existing constants module (excluding standard `0`, `1`, `-1`, empty strings, and human-readable log/error text).

## Safety, Errors, Secrets & Dependencies
- **Never swallow errors:** Empty `catch`/`except` blocks are forbidden. Handle, log with context, or rethrow every error (`observability/logging-errors.md`).
- **Fix root causes:** Never silence missing invariants with speculative null checks (`if (!x) return;`) when `x` should always exist—trace why `x` was missing (`rules/debugging-and-testing.md`).
- **Strict typing:** Do not silence type checks with `any`, `@ts-ignore`, `# type: ignore`, or unsafe casts. Fix the underlying types.
- **Basic security hygiene:** Never hardcode secrets/tokens, concatenate user input into SQL/shell commands, or trust unvalidated external inputs (`rules/security-rules.md`).
- **Minimal dependencies:** Do not add a third-party package when the standard library or an existing dependency solves the problem cleanly.
- **Harden repeated mistakes in code:** Whenever an agent repeats an error or breaks a boundary, encode the check into a type, linter rule, or test (`rules/mechanical-guardrails.md`) instead of relying only on more prose.

## Comment Discipline
- **Default to zero inline comments:** Do not add comments to code by default. Write self-documenting names and small functions instead.
- **Keep only what is genuinely needed or critical:**
  - Concise docstrings/JSDoc on public/exported functions, classes, or modules explaining **what** they do (contract, parameters, non-obvious side effects) when the signature alone isn't self-explanatory.
  - Critical non-obvious **invariants or external constraints** (for example, an ordering requirement or browser/API quirk) where removing the comment could break correctness.
- **Never add post-fix or patch-narration comments:** After fixing a bug or changing behavior, never leave comments like `// Fixed null check`, `// Added guard to avoid crash`, or `// Changed per issue #...`. Future AI sessions anchor on inline fix comments and use them to justify flawed patterns or stale workarounds. Record *why* a fix was made in the commit message and enforce the behavior with a regression test (`rules/debugging-and-testing.md`).
- **Remove noise in touched code:** When editing a file or function, delete dead commented-out code, redundant narration (`// loop through users`), stale comments that no longer match the code, and any post-fix comments—while leaving unrelated files untouched unless asked to clean them.

## Testing & Verification Protocol
- Write or update deterministic tests for any behavior you add or change. Never delete, skip, or weaken existing assertions to force a pass (`rules/debugging-and-testing.md`).
- Run scoped lint, formatter, and type-check commands on changed files after editing, and fix every error reported.
- Before finishing, run the full lint, type-check, and relevant test suites, and verify concrete observed output (not assumptions) before claiming pass. If a full suite is slow or times out, run targeted batches and report exactly what ran and what did not.
- Never add suppression comments (`eslint-disable`, `noqa`, `nolint`, `pylint: disable`, `@ts-ignore`) or loosen linter/compiler rules to pass a check. If a rule misfires, explain why in your summary and let the user decide.
