# Codebase Search & Navigation Protocol

> **Applies when:** Exploring an unfamiliar repo, tracing how/why code works before editing, finding definitions/callers, or scanning documentation.
> **Keywords:** code search, ripgrep, rg, ast-grep, sg, callers, how, why, trace, read-only, navigation, discovery, context budget, @tag.

Use targeted, hypothesis-driven searches to find exact files and symbols without wasting context tokens on blind directory dumps or full-file reads.

## 1. Know What You Are Looking For (Hypothesis-First)
Before running a search, pick a concrete entry anchor instead of grepping generic words (`data`, `user`, `handle`, `index`, `config`):
- **HTTP / API task:** Search the route path string (`/invoices`, `POST /orders`), router registration, or OpenAPI operation ID.
- **UI task:** Search visible label/copy, component name, test ID, or route file path.
- **Bug / error task:** Search the exact error code (`ERR_...`, HTTP status, SQL state), log event key, or bottom-most application frame in the stack trace.
- **Schema / model task:** Search the table/model/type name or migration symbol.

Trace changes along the execution chain:
```text
Entrypoint (route / UI / CLI) -> Validation / Schema -> Domain Service -> DB / External Client -> Tests
```

## 2. Tiered Search Tool Hierarchy
Use the narrowest tool that answers the question:

1. **Broad File Discovery (Glob / Shallow Listing):**
   - Check root configs (`package.json`, `pyproject.toml`, `Cargo.toml`, `AGENTS.md`) and use targeted filename globs (`**/*invoice*`) instead of recursive `ls`/`tree` dumps across huge repos.
2. **Exact Text & Symbol Search (`ripgrep` / `rg`, or `Select-String` / `grep` fallback):**
   - Best for error strings, env variable names (`process.env.`), config keys, route paths, and unique identifiers.
   - Always scope by file type or folder and exclude noise on initial discovery (if `rg` is unavailable in the environment, use `grep -rn` on POSIX or `Select-String` in PowerShell):
     ```bash
     rg -n "verifySession" src/ -g '!*.test.*' -g '!*.spec.*'
     ```
   - Use `-w` (whole word) or `-F` (fixed literal string) when searching symbols containing punctuation or short names.
3. **Structural / Syntax Search (`ast-grep` / `sg` or Language Server References):**
   - Use when plain text search drowns in comments, docs, strings, or mocks (e.g., finding all call sites of `createClient(...)`, async handlers lacking `try/catch`, or hooks used inside components):
     ```bash
     sg -p 'useAuth($$$ARGS)' src/
     ```
   - Use IDE/LSP "Go to Definition" and "Find All References" when available before renaming or changing signatures.
4. **Bounded Line-Range Reads:**
   - Jump directly to the matching line window (`StartLine`–`EndLine`, ~100–150 lines) around a search hit.
   - Do not read entire large files (>200 lines) unless you are refactoring the whole file or the match requires full context.

## 3. Mandatory Pre-Edit Checks (Read-Only "How & Why" Trace)
- **Understand *how* and *why* before changing:** Before modifying unfamiliar logic or deleting an apparent quirk, perform a brief read-only trace: confirm *how* data/control currently reaches that line and *why* existing guards, ordering, or types exist (check sibling implementations, tests, or `git log -S` / `git blame` when intent is unclear).
- **Trace all callers before changing a contract:** Whenever you change function parameters, return shapes, exported types, env vars, or API payloads, search the whole repo (including `tests/` and scripts) for every caller and reference.
- **Check sibling implementations:** Before writing a new endpoint, migration, test, or UI component, read one existing sibling in the same folder to match imports, error handling, and conventions.

## 4. Making Large Codebases & Rule Docs Searchable
- **Cross-cutting concept anchors (`@tag:slug`):** For multi-file flows that span folders (e.g., `@tag:auth-session`, `@tag:webhook-verify`), place consistent `@tag:<slug>` comments only where genuinely non-obvious so one `rg "@tag:"` locates the full flow.
- **Searching `mdfiles/` rules:** Every rule file includes a `Keywords:` line at the top, and [`INDEX.md`](../INDEX.md) maps task intent to exact documents and headings. Search `Keywords:` or read `INDEX.md` instead of scanning every doc sequentially.
