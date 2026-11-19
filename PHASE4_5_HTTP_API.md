# Phase 4.5 — HTTP API integration (Slice 2)

This is an incremental overlay for the repository after applying Slice 1 (migration `005_learning_persistence.sql` and `internal/learningstore`). It wires the PostgreSQL repository into `cmd/server` and exposes the persistence API.

## Apply

Unpack this archive into the repository root, preserving directories and overwriting the included files. Then run:

```powershell
gofmt -w cmd/server/main.go internal/httpapi/learning_state_handler.go internal/httpapi/learning_state_handler_test.go internal/learningstore/postgres.go
go test ./internal/learningstore ./internal/httpapi ./cmd/server
```

The archive used to prepare this overlay did not include `go.mod`/`go.sum`; tests in the preparation environment were run with a temporary compile-only `lib/pq` shim. Run the commands above in the actual repository with its real dependencies. No PostgreSQL integration test was run here.

## Session ownership

Every request must include:

```http
X-Session-Id: <existing activity session id>
```

The repository resolves `user_id` from `public.sessions` where `id = X-Session-Id` and `session_type = 'activity'`. There is no `user_id` request field. Missing/invalid sessions return HTTP 400. PostgreSQL must be configured; otherwise these routes are not mounted and the server logs that persistence is disabled.

## Routes

- `GET /api/v1/learning-state/concepts/{concept_id}` — read ConceptState.
- `PUT|POST /api/v1/learning-state/concepts/{concept_id}` — upsert ConceptState.
- `PUT|POST /api/v1/learning-state/concepts/{concept_id}/mechanics/{mechanic_id}` — upsert ConceptMechanicState.
- `GET /api/v1/learning-state/concepts/{concept_id}/reviews/{evidence_id}` — read EvidenceReviewState.
- `PUT|POST /api/v1/learning-state/concepts/{concept_id}/reviews/{evidence_id}` — upsert EvidenceReviewState.
- `POST /api/v1/learning-state/history` — append an idempotent History event.
- `GET /api/v1/learning-state/history?after_sequence=0&limit=100` — read History after a sequence (limit 1–500).

State write body:

```json
{"state":{"level":1},"updated_at":"2026-11-18T12:00:00Z"}
```

`updated_at` is optional; the server supplies the current UTC time when omitted. `state` must be a JSON object. History append body:

```json
{
  "event_id":"evt-unique-id",
  "event_type":"evidence_selected",
  "occurred_at":"2026-11-18T12:00:00Z",
  "concept_id":"concept-id",
  "evidence_id":"evidence-id",
  "payload":{"requested_mode":"reinforce"}
}
```

`event_id` is idempotent per user. History sequence is assigned by PostgreSQL, not by the client. The API does not calculate mastery, SRS grades, or rotation decisions; it only persists the domain state supplied by the application layer.

## Required database step

Apply Slice 1 migration `migrations/005_learning_persistence.sql` before starting the server with the new routes. Do not apply it blindly to a production database; review it and back up the database first.
