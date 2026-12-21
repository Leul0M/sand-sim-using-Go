# Mechanical Guardrails & Hardening

> **Applies when:** Converting repeated agent mistakes into deterministic checks, enforcing module boundaries, or banning unsafe patterns in CI/linters.
> **Keywords:** mechanical guardrails, inverse trust pyramid, eslint, no-restricted-imports, boundaries, ruff, ast-grep, hardening, post-mortem, lint.

Prose rules in Markdown are probabilistic—models can rationalize past them under context pressure. Enforce rules in **code first** (types, linters, AST checks, tests), and reserve Markdown for rules tools cannot check yet.

## 1. The Post-Mistake Hardening Loop
Whenever an agent repeats a mistake, breaks an architectural boundary, or causes a reverted change:
1. **Fix the root cause** and verify with a test (`rules/debugging-and-testing.md`).
2. **Encode the constraint mechanically** if a machine can check it (strict TypeScript option, ESLint/Biome/Ruff rule, `ast-grep` CI check, schema check, or boundary rule).
3. **Prune redundant prose** once the linter or type-checker enforces the rule automatically—keeping `AGENTS.md` lean.

## 2. Enforce Module Boundaries Mechanically
Back [`folder-structure/project-layout.md`](../folder-structure/project-layout.md) with linter rules instead of hoping agents remember import rules.

### ESLint (`no-restricted-imports` / Feature Isolation Example)
```js
// eslint.config.mjs — enforce one-way dependencies: app -> features -> shared
export default [
  {
    files: ["src/components/**/*.{ts,tsx}", "src/lib/**/*.{ts,tsx}"],
    rules: {
      "no-restricted-imports": [
        "error",
        {
          patterns: [
            { group: ["**/features/**", "**/app/**"], message: "Shared code must stay domain-blind (cannot import features/ or app/)." }
          ]
        }
      ]
    }
  },
  {
    files: ["src/features/**/*.{ts,tsx}"],
    rules: {
      "no-restricted-imports": [
        "error",
        {
          patterns: [
            { group: ["../../*/internal/**", "@/features/*/*/*"], message: "Import only from a feature's public boundary, not internal files." }
          ]
        }
      ]
    }
  }
];
```

*(For larger TypeScript apps, `eslint-plugin-boundaries` enforces layered architectural rules declaratively across folders.)*

## 3. Block Unsafe Patterns & Noise Automatically

### TypeScript / JavaScript (ESLint)
```js
// Block common agent anti-patterns mechanically
{
  rules: {
    "no-console": ["error", { allow: ["warn", "error"] }],
    "no-empty": ["error", { allowEmptyCatch: false }],
    "no-warning-comments": ["warn", { terms: ["todo", "fixme", "hack", "workaround"], location: "start" }],
    "no-restricted-syntax": [
      "error",
      { selector: "CallExpression[callee.name='eval']", message: "Do not use eval()." },
      { selector: "JSXAttribute[name.name='dangerouslySetInnerHTML']", message: "Sanitize HTML explicitly instead of raw dangerouslySetInnerHTML." }
    ]
  }
}
```

### Python (Ruff `pyproject.toml`)
```toml
[tool.ruff.lint]
# E/F (pyflakes/errors), B (bugbear), S (bandit security), BLE001 (blind except), T20 (print), ERA001 (commented-out code)
select = ["E", "F", "B", "S", "BLE001", "T20", "ERA001"]
```

## 4. CI & `ast-grep` Pattern Gates
- Pair [`rules/design-linting.md`](design-linting.md) (`lint:design`) with code/security linters in one CI gate so agents get deterministic pass/fail signals before any human reviews a diff.
- For repo-specific banned patterns (e.g., banning post-fix workaround comments or un-scoped DB queries lacking `orgId`), add lightweight `ast-grep` (`sg scan`) or `rg` checks to CI scripts (`rules/code-search-navigation.md`).
