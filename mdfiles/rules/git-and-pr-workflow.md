# Git & Pull Request Workflow

> **Applies when:** Creating branches, staging files, writing commit messages, reviewing diffs, or preparing pull requests.
> **Keywords:** git, commit, branch, pull request, diff, conventional commits, anti-slop prose, plain-english summary, verification evidence, hooks, force push, staging.

## 1. Non-Negotiable Git Boundaries
- **Never rewrite or force-push shared history:** Never run `git push --force`, `git reset --hard`, or `git rebase` on `main`, `master`, `production`, or shared branches unless explicitly instructed by the user.
- **Never bypass safety hooks:** Do not pass `--no-verify` to `git commit` or `git push`. If a pre-commit hook fails, fix the underlying issue.
- **Never stage secrets or generated junk:** Check `git status` and `git diff --cached` before committing to ensure `.env*`, credentials, `.ui-audit/`, temporary debug scripts, or unintended build artifacts are excluded.
- **Respect local workspace state:** Do not discard or overwrite unrelated uncommitted changes made by the user or another process.

## 2. Branch & Commit Hygiene
- **Keep changes atomic and scoped:** One commit or PR should solve one cohesive task or bug fix. Do not mix formatting sweeps or unrelated refactors into feature or bugfix commits (`rules/code-rules.md`).
- **Use Conventional Commits (unless repo specifies another format):**
  - `feat: add cursor pagination to invoices list`
  - `fix: enforce orgId scoping in project lookup`
  - `refactor: extract token validator from auth middleware`
  - `test: add regression case for expired session refresh`
  - `docs: update API error envelope examples`
  - `chore: upgrade playwright audit script dependencies`
- **Explain *why* cleanly (Anti-Slop Prose):** Keep commit titles <= 72 chars (imperative mood). Strip AI hype, filler vocabulary (*"seamlessly", "robustly", "comprehensive", "leverage", "elevate"*), and hollow `-ing` trailing clauses (*"...ensuring optimal scalability"*) from commit bodies, PR descriptions, and final summaries. State plain facts: what changed, why, tradeoffs, and exact checks run.

## 3. Pre-Finish Diff Review & Verification Evidence
Before concluding any coding task or opening a PR:
1. Run `git status` and `git diff` to verify every modified/added file belongs strictly to the task.
2. Remove leftover `console.log`/`print` debug statements, commented-out code, post-fix narration comments, and any unnecessary or redundant comments inside your diff (keep only needed function docstrings and critical invariants per `rules/code-rules.md`).
3. Confirm generated files (lockfiles, OpenAPI/Prisma clients, compiled types) match source changes cleanly.
4. Re-run lint, type-check, and tests **after** the final cleanup edit.
5. **Show your work with concrete evidence:** Include exact commands executed, observed pass/fail outputs (and API/DB/UI verification artifacts where applicable), and any unrun checks or open assumptions honestly.

## 4. Plain-English Summary Format (For Final Responses)
Never wrap up with vague AI buzzwords. Explain what happened in plain, everyday English so anyone reading can follow and learn from the change:
- **Where it changed:** List the exact folders and files modified.
- **What the error or problem was:** State in plain terms what broke or was missing.
- **How and why you changed it:** Explain what the new code does, why that solves the root cause, and briefly explain any programming concept used (for example: *"added a **guard clause**—an early check that stops the function immediately if the user ID is missing"* or *"used a **parameterized query**—keeping user input separate from the SQL command so it cannot alter the query"*).
- **What checks proved it works:** List exact commands run and observed results.
