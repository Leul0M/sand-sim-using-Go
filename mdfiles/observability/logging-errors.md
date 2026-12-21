# Structured Logging & Error Handling

> **Applies when:** Adding loggers, error handlers, catch blocks, API error serialization, or telemetry/tracing.
> **Keywords:** logging, errors, structured logs, requestId, traceId, PII, redaction, exception handling, observability.

## 1. Error Handling Discipline
- **Never swallow errors:** Empty `catch`/`except` blocks and silent `catch {}` fallbacks are forbidden (`rules/code-rules.md`). Either recover safely with explicit logging, wrap with operational context and rethrow, or map cleanly at a boundary.
- **Preserve cause chains:** When wrapping or rethrowing an error, attach the original error (`new Error("Failed to charge invoice", { cause: err })` or `raise ... from err`) so root causes stay traceable.
- **Translate at the boundary only:** Domain/service functions throw or return typed domain errors; HTTP/RPC controllers or UI boundaries map them to user-safe messages (`api-design-rules/api-standards.md`, `designs/design-system.md`).

## 2. Structured Logging Standards
- **Use the project logger, not ad-hoc `console.log`/`print`:** Remove temporary debug prints before finishing. Use structured JSON/key-value logs in backend services.
- **Include actionable context:** Every error/warning log should carry structured fields rather than concatenated prose:
  - `level` (`debug`, `info`, `warn`, `error`)
  - `event` / `action` (stable identifier like `invoice.charge_failed`)
  - `requestId` / `traceId` (correlation ID matching API error responses)
  - Non-sensitive entity identifiers (`invoiceId`, `orgId`) and `err` metadata (`name`, `message`, `code`)
- **Use accurate log levels:**
  - `error`: Unexpected failures, 5xx bugs, failed downstream dependencies requiring attention.
  - `warn`: Recoverable anomalies, retries, rate limits, or expected validation/auth rejections worth tracking.
  - `info`: Key lifecycle milestones (startup, job completion, high-level state transitions).
  - `debug`: Detailed diagnostics disabled by default in production.

## 3. Redaction & Privacy Rules (Never Leak Secrets or PII)
Never log or expose:
- Passwords, password hashes, API keys, OAuth/JWT tokens, session cookies, or `Authorization` headers.
- Full payment card numbers, government IDs, private keys, or signed URLs with secret query tokens.
- Raw unredacted request bodies on auth/payment endpoints.
- Stack traces, SQL queries, or internal filesystem paths in client-facing API responses or UI error banners (log them server-side with `requestId` instead).
