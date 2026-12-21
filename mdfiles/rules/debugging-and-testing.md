# Root-Cause Debugging & Testing Standards

> **Applies when:** Investigating bugs, fixing failing tests/builds, or writing new unit, integration, or end-to-end tests.
> **Keywords:** debugging, root cause, TDD, failing test first, stack trace, reproduce, testing, verification evidence, mocking, assertions, regression.

## Part 1: Root-Cause Debugging Protocol
Never patch symptoms blindly (such as wrapping failures in empty `try/catch` blocks or adding speculative `if (!x) return;` guards around broken invariants). Follow this sequence:

1. **State Expected vs. Actual Behavior:** Write down exactly what failed, where it failed, and under what inputs/environment.
2. **Reproduce Deterministically First:** Run the narrowest failing test or minimal reproduction script before editing any source file, and capture the exact error output.
3. **Read the Full Error & Trace Bottom-Up:** Start from the lowest frame inside your application code (not just the top-level wrapper message or framework stack noise) and inspect the actual values flowing into that call.
4. **Trace Backward to Origin:** Find where the invalid state, `null`, wrong type, or race condition was introduced—do not stop at the line that threw.
5. **Test Competing Hypotheses:** If the cause is not obvious, list 2–3 plausible causes and inspect code, `git log -p` (recent changes), or targeted logs/assertions to prove which hypothesis holds before editing.
6. **Write Failing Regression Test First (TDD-First):** When a fast local test path exists, write the minimal regression test that captures the bug and run it to confirm it **fails** for the expected reason before editing production code.
7. **Fix Root Cause & Re-Verify:** Apply the minimal root-cause fix, run the regression test to confirm it passes, then run surrounding tests.
8. **No Post-Fix Comments:** Never add inline comments describing the fix (`// Fixed...`, `// Added fallback for...`) in the codebase (`rules/code-rules.md`). Future AI agents can treat patch narration as an architectural rule and justify repeating a bad pattern from it. Let the regression test and commit message carry that history.

---

## Part 2: Testing Standards

### What to Test
- **Behavior and contracts over implementation details:** Assert observable outputs, state transitions, HTTP status codes/error envelopes, and side effects—avoid brittle assertions on private helper call counts or internal styling classes.
- **Cover failure and boundary paths:** For every new feature or endpoint, test the happy path plus invalid input, missing/unauthorized access (`401`/`403`), not-found/conflict states (`404`/`409`), and empty/boundary cases (`0`, empty arrays, max lengths).
- **Bug fixes require regression tests:** Every bug fix must add or update at least one test that would catch the bug if reintroduced.

### Test Quality & Isolation
- **Deterministic and order-independent:** Tests must pass in any order and in parallel. Never share mutable global state, fixed temp filenames, or hardcoded ports across tests.
- **No arbitrary timing sleeps:** Avoid `sleep(500)` or fixed timeouts to wait for async work. Await promises/events, poll with bounded conditions, or inject fake timers.
- **Mock at external boundaries only:** Mock third-party APIs, clocks, queues, or email senders—avoid mocking the unit under test or mocking everything so heavily that the test only verifies your mocks.
- **Keep test setup clear:** Use small local factories/builders (`makeUser({ role: "admin" })`) rather than opaque shared fixture blobs that hide why a test passes.

### Integrity & Verification Artifacts
- **Never weaken tests to go green:** Do not delete failing tests, relax assertions, or mark broken tests `.skip` unless explicitly asked by the user for a documented reason.
- **Prove behavior with concrete evidence:** Do not just say "tests pass." Report exact command(s) run after your final edit and observed output (test counts, curl/API status & JSON shape, migration dry-run output, or `.ui-audit/` screenshots). For critical multi-step user journeys in mature projects, maintain reproducible verification checklists or scripts (e.g., `docs/verification/`).
