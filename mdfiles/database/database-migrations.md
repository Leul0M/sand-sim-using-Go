# Database & Migration Safety Standards

> **Applies when:** Writing SQL/ORM queries, modifying database schemas, creating migrations, or tuning database performance.
> **Keywords:** database, sql, migration, prisma, drizzle, alembic, postgres, transactions, indexes, n+1, rollback.

Follow these rules whenever touching database schemas, migrations, or data-access layers. If the project defines its own ORM or migration workflow, follow that toolchain strictly.

## 1. Non-Negotiable Safety Boundaries
- **NEVER** execute `drop`, `reset`, `truncate`, or `migrate` commands against production or shared staging databases without explicit user confirmation.
- **ALWAYS** verify `DATABASE_URL` (or target connection string) points to a local, test, or ephemeral container before running migrations or seeds.
- **ASK FIRST** before dropping tables/columns, altering primary/foreign keys across existing tables, modifying migration history tables (`_prisma_migrations`, `alembic_version`), or rewriting an already-committed migration file.

## 2. Schema Design & Migration Hygiene
- **Never edit committed migrations:** If an already-shared or applied migration has a flaw, generate a new forward corrective migration instead of editing history.
- **Include rollback safety:** Write reversible migrations (`up` and `down`) where the toolchain supports them, or document the forward-recovery plan when a data migration is one-way.
- **Use expand-and-contract for breaking schema changes:** When renaming or dropping a column/table in a live system, add the new column -> backfill/dual-write -> update code -> drop the old column in a later deploy.
- **Avoid long table locks:** On large tables, create indexes non-blockingly (`CREATE INDEX CONCURRENTLY` in Postgres) and avoid adding `NOT NULL` columns with heavy rewrites or missing defaults in one lock-holding step.
- **Explicit constraints:** Enforce `NOT NULL`, foreign keys, unique constraints, and check constraints at the database level—not only in application code.

## 3. Query Safety & Performance
- **Parameterize everything:** Use parameterized queries, prepared statements, or ORM bindings. Never interpolate user inputs into raw SQL strings (`rules/security-rules.md`).
- **Enforce tenant/ownership filters:** Every query on user- or org-owned data must filter by authenticated `userId`/`orgId` (`rules/security-rules.md`).
- **Prevent N+1 queries:** Fetch related records with joins, eager loading, or batched `IN` queries rather than looping database queries per item.
- **Bound every list query:** Enforce explicit `LIMIT` caps and deterministic tie-breaker sorting (`ORDER BY created_at DESC, id DESC`) for cursor pagination.
- **Select only needed columns:** Avoid `SELECT *` on wide tables or public endpoints; omit secret/hash columns at the query boundary when possible.
- **Wrap dependent writes in transactions:** Any operation updating multiple records or tables atomically (e.g., creating an order and decrementing inventory) must run inside an explicit database transaction.

## 4. Migration Verification & Debugging Checklist
Before finishing a schema or migration task:
1. Run dry-run/schema validation (`prisma validate`, `drizzle-kit check`, `alembic check`, or SQL linter).
2. Apply the migration against a clean local/test DB and verify round-trip tests pass.
3. If a migration fails, capture the exact SQL state/error code (e.g., `42P01`, `23505`), check migration status/drift, and resolve the root cause cleanly without deleting history records blindly.
