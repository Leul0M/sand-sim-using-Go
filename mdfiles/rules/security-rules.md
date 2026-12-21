# Security & AppSec Guardrails

> **Applies when:** Handling authentication, authorization, user input, secrets, file paths, external URLs, queries, HTML rendering, or dependencies.
> **Keywords:** security, secrets, env, auth, authz, IDOR, BOLA, SQLi, XSS, SSRF, path traversal, command injection, CSRF, OWASP.

Treat all external input (HTTP bodies, query params, headers, cookies, uploaded files, webhooks, CLI args, environment overrides) as untrusted until validated.

## 1. Secrets & Credential Hygiene
- **Zero hardcoded secrets:** Never put API keys, passwords, JWT secrets, private keys, or connection strings with credentials into source code, tests, fixtures, or markdown examples. Use environment variables or a secret manager.
- **Protect `.env` files:** Never commit `.env` or `.env.local` files. Keep `.env.example` updated with empty/dummy placeholders only (`DATABASE_URL=postgres://user:pass@localhost:5432/app`).
- **Keep secrets out of logs & errors:** Never log `Authorization` headers, cookies, session tokens, passwords, or raw request payloads containing credentials (`observability/logging-errors.md`).

## 2. Authentication & Object-Level Authorization (IDOR / BOLA)
- **Fail closed by default:** Deny access unless authentication and authorization succeed explicitly. Do not allow anonymous fallback paths on private endpoints.
- **Enforce object/tenant ownership server-side:** Checking "user is logged in" is not enough. Every read, update, or delete on a user- or org-owned record must scope by the authenticated caller's identity or tenant (`where: { id, orgId: session.orgId }`), never trusting a client-supplied `userId`/`orgId` alone.
- **Check role/permission server-side:** Never rely on hidden UI buttons or client-side flags to enforce admin or role restrictions.
- **Timing-safe comparisons & crypto:** Use vetted standard libraries (`crypto.timingSafeEqual`, Argon2/bcrypt/scrypt, Web Crypto / Node `crypto`)—never roll custom hashing, encryption, or token-generation logic (`Math.random()` is forbidden for security tokens).

## 3. Input Validation & Injection Prevention
- **SQL & NoSQL injection:** Always use parameterized queries, prepared statements, or safe ORM query builders. Never concatenate or template-interpolate untrusted strings into SQL or raw query filters.
- **Command injection:** Avoid spawning shells (`shell: true`, `sh -c`, string-interpolated `exec`). Pass commands and arguments as explicit arrays (`execFile`, `spawn` without shell, `subprocess.run([...], shell=False)`).
- **Path traversal:** When reading/writing files from user-supplied names or IDs, resolve the canonical path (`path.resolve`) and verify it stays strictly inside the intended base directory (`resolved.startsWith(baseDir + path.sep)`). Reject `..`, null bytes, and absolute paths.
- **XSS & unsafe HTML:** Never render raw user input into `dangerouslySetInnerHTML`, `innerHTML`, `v-html`, or unescaped templates. If rich HTML is explicitly required, sanitize with a strict allowlist library (e.g., DOMPurify) and enforce Content Security Policy headers.
- **SSRF (Server-Side Request Forgery):** When fetching user-supplied URLs from a backend or worker, validate the scheme (`https:` only unless explicitly needed), block localhost/loopback/link-local/private IP ranges (`127.0.0.0/8`, `10.0.0.0/8`, `169.254.169.254`, `::1`), and disable unsafe redirects.
- **Mass assignment:** Bind validated schema fields explicitly when creating or updating records (`{ name: input.name }`); never spread raw `req.body` into database models.

## 4. Sessions, Webhooks & File Uploads
- **Cookies & CSRF:** Set session cookies with `HttpOnly`, `Secure` (in production), and `SameSite=Lax` or `Strict`. Protect state-changing cookie-auth endpoints against CSRF.
- **Webhooks:** Verify cryptographic HMAC/webhook signatures against raw request bodies using constant-time comparison and enforce timestamp/nonce replay windows before processing events.
- **File uploads:** Validate maximum byte size, allowlisted file extensions/MIME types (inspecting magic bytes where possible), and store uploads with generated random keys outside executable/web-root directories.

## 5. Supply Chain & Verification
- Vet new packages before adding them; prefer standard library or existing project packages (`rules/code-rules.md`).
- Run existing security/audit checks (e.g., `npm audit`, `pip-audit`) when touching auth, parsing, or dependencies, and flag high-severity findings honestly.
