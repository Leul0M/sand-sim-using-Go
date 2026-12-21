# API Design Standards

> **Applies when:** Designing, adding, or modifying REST endpoints, RPC procedures, request/response schemas, pagination, or error envelopes.
> **Keywords:** REST, RPC, API, endpoints, validation, status codes, error envelope, pagination, IDOR, idempotency, OpenAPI, webhooks.

Follow these rules whenever designing, adding, or modifying REST or RPC endpoints. If the project already has an OpenAPI specification, schema contract (tRPC, GraphQL, Protobuf), or established API conventions, follow the project's existing contract first.

## Before You Design
- Inspect existing endpoints, validators, auth middleware, error handlers, and serialization helpers before creating new ones (`rules/code-search-navigation.md`).
- Keep naming, casing, pagination, and error formats consistent across the entire API surface.
- Never break existing consumers silently. Version breaking changes or introduce additive fields instead, and update OpenAPI specs / generated client types in the same change.

## Naming & Endpoints

### REST Endpoints
- Use plural nouns for resource collections (`/users`, `/invoices`, `/projects/:id/members`), never verbs (`/getUsers`, `/createInvoice`).
- Use lowercase `kebab-case` for multi-word path segments (`/billing-accounts`, `/audit-logs`).
- Keep nesting shallow: at most two resource levels (`/projects/:projectId/tasks`). Use top-level resources with filters when deeper nesting is tempting.
- Reserve action sub-paths (`POST /orders/:id/cancel`) strictly for non-CRUD state transitions that do not map cleanly to `PATCH` or `DELETE`.
- Use query parameters for filtering, sorting, and pagination (`?status=active&sort=-createdAt&limit=25`). Never put actions or filter state into separate endpoints.
- Prefix API routes consistently when versioning is used (`/api/v1/...`).

### RPC Procedures (tRPC, gRPC, JSON-RPC)
- Name procedures with `domain.verbNoun` or `verbNoun` (`users.getById`, `invoices.create`, `orders.cancel`).
- Separate read procedures (`get`, `list`, `search`) from write procedures (`create`, `update`, `delete`, `submit`).
- Do not overload a single procedure with an `action` flag to do unrelated mutations.

## Request & Response Validation
- Validate every incoming boundary (`params`, `query`, `headers`, `body`) with a strict schema (e.g., Zod, Pydantic, Valibot, JSON Schema) before running business logic.
- Reject or strip unknown input fields explicitly; never pass raw request bodies straight into ORM `create`/`update` calls (`rules/security-rules.md`).
- Return explicit response DTOs. Never serialize raw database models or expose internal columns (`passwordHash`, `salt`, internal tokens, or private metadata).
- Pick one JSON key casing convention per project (`camelCase` or `snake_case`) and apply it everywhere.
- Format all timestamps as ISO-8601 UTC strings (`2026-12-20T10:15:00Z`) and monetary amounts as integer minor units (cents) or explicit `{ amount, currency }` objects, never floating-point numbers.
- Wrap collection responses in a consistent pagination envelope with deterministic tie-breaker sorting (e.g., `createdAt DESC, id DESC`) so cursor pages never skip or duplicate items:
  ```json
  {
    "items": [],
    "pagination": {
      "limit": 25,
      "nextCursor": "cur_abc123",
      "hasMore": true
    }
  }
  ```

## HTTP Status Codes
Use status codes consistently rather than returning `200` for failures or `500` for user mistakes:

| Status | Meaning | When to Use |
| :--- | :--- | :--- |
| `200 OK` | Success with body | Successful `GET`, `PUT`, `PATCH`, or action returning a resource |
| `201 Created` | Resource created | Successful `POST` creating a new resource (include `Location` header when applicable) |
| `204 No Content` | Success without body | Successful `DELETE` or action with no response payload |
| `400 Bad Request` | Malformed request | Invalid JSON, missing required header, wrong parameter type |
| `401 Unauthorized` | Unauthenticated | Missing, expired, or invalid credentials/token |
| `403 Forbidden` | Unauthorized | Authenticated caller lacks permission for this resource or action |
| `404 Not Found` | Missing resource | Resource does not exist (or hidden to avoid existence leaks) |
| `409 Conflict` | State conflict | Duplicate unique key, `ETag`/version mismatch, or invalid state transition |
| `422 Unprocessable Content` | Semantic validation error | Valid JSON syntax that fails domain or field validation rules |
| `429 Too Many Requests` | Rate limited | Caller exceeded quota (include `Retry-After` header when known) |
| `500 Internal Server Error` | Unexpected server failure | Unhandled bug or internal fault |
| `503 Service Unavailable` | Temporary unavailability | Downstream dependency outage or maintenance window |

## Standard Error Envelope
Every non-2xx JSON response must use one predictable envelope so clients and UI error states can parse it uniformly:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "One or more fields are invalid.",
    "details": [
      {
        "field": "email",
        "issue": "Must be a valid email address."
      }
    ],
    "requestId": "req_01J9XYZ"
  }
}
```

- **`code`:** Stable, uppercase `SNAKE_CASE` machine-readable identifier (`RESOURCE_NOT_FOUND`, `INSUFFICIENT_PERMISSIONS`, `EMAIL_ALREADY_EXISTS`).
- **`message`:** Plain-language summary safe to display or adapt in UI error states.
- **`details`:** Optional array of field-level or rule-level issues for `400`/`422` errors.
- **`requestId`:** Correlation ID linking client errors to server logs (`observability/logging-errors.md`).
- **Never leak internals:** Do not include stack traces, SQL errors, file paths, or secret values in error responses. Log technical details server-side with `requestId`.

## Security, Concurrency & Boundaries
- **Enforce authn + object-level authz (IDOR/BOLA):** Verify caller identity (`401`) and scope every resource read/write to the authenticated user/tenant (`403`/`404`) before executing domain logic (`rules/security-rules.md`).
- **Support idempotency & concurrency safety:** Accept an `Idempotency-Key` header on non-idempotent mutations where retries can duplicate side effects (payments, order creation). Use `ETag`/`If-Match` or version checks (`409 Conflict`) when concurrent updates can overwrite each other.
- **Verify webhooks:** Validate cryptographic signatures on raw request bodies and enforce replay timestamps before processing webhook events.
- **Enforce explicit limits:** Cap request body sizes, cap pagination `limit` (e.g., max `100`), apply upstream request timeouts, and keep route handlers thin (`validate -> auth -> service -> DTO`).

## Before You Ship an Endpoint
- Endpoint path, HTTP method, and casing match existing project conventions (and OpenAPI/client types are updated if present).
- Input schema rejects invalid types, unknown fields, and unbounded limits.
- Both authn (`401`) and object-level authz (`403`/`404`) are enforced and tested.
- Error paths return the standard error envelope with `requestId` and zero internal leakage.
- Automated tests cover happy path, validation failure, auth/ownership failure, and conflict/not-found cases (`rules/debugging-and-testing.md`).
