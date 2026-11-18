# Phase 4.5 — PostgreSQL persistence slice 1

## Included

- `migrations/005_learning_persistence.sql` — creates durable ConceptState, ConceptMechanicState, EvidenceReviewState and append-only History tables.
- `internal/learningstore/postgres.go` — Go repository. Every operation resolves `user_id` from an existing `sessions` row with `session_type='activity'`; callers provide only `session_id`.
- History append is idempotent on `(user_id,event_id)` and assigns per-user sequence numbers under a transaction-scoped advisory lock.
- The History TypeScript comment no longer claims that SQLite is the Phase 4.5 adapter.

## Apply migration

Run against the SisFlow PostgreSQL database:

```powershell
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f .\migrations\005_learning_persistence.sql
```

The migration does not alter `telemetry_events`, `session_skill_results`, `user_skill_profiles`, or the Skills catalog.

## Go package check

From the repository root (which must contain the project's existing `go.mod`):

```powershell
go test ./internal/learningstore
```

The package uses only the Go standard library. The supplied archive did not contain `go.mod`, so the package was compiled independently during preparation with:

```bash
GO111MODULE=off go test ./internal/learningstore
```

## Scope boundary

This slice is the persistence layer only. It does not yet mount HTTP routes or add TypeScript HTTP adapters. Those are the next step after the repository contract is reviewed. No SQLite is introduced. Skill Mapping is not part of this migration.
