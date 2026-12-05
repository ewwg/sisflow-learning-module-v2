# SisFlow AI Context Builder — P0 extension

Base: `sisflow-learning-module-v20312-memory-retrieval-russian-fix.zip`

## Single-user deployment assumption

This implementation intentionally keeps the existing single-user identity `local-user` from `AIChatHandler`. The exercise-evidence API does not accept a `user_id` from the client. All added data reads are scoped to that one identity. No multi-user routing, tenant abstraction, or role-specific data permissions are introduced.

## Added to the AI context snapshot

- Learning History: total record count, event-type counts, and the latest 40 immutable history records ordered by `sequence`.
- Concept State: up to 30 most recently updated records.
- Concept Mechanic State: up to 30 most recently updated records.
- Evidence Review State: up to 30 most recently updated records.
- Detailed exercise evidence: latest 40 matching events across answer submission, answer evaluation, answer changes, and exercise interactions.
- Context diagnostics log now reports counts for these sources and preserves `unavailable_sources` behavior.

## Exercise answer detail

`compactTelemetryPayload` now retains the user answer and interaction fields when present, including `answer`, `answer_text`, `value`, `previous_value`, `next_value`, `answer_changes`, interaction type/index, task/attempt identifiers, and evaluation feedback fields. Values are bounded to avoid oversized payloads.

## On-demand read API

`GET /api/v1/ai/exercise-evidence`

Optional query parameters:
- `session_id`
- `course_id`
- `exercise_id`
- `limit` (default 50, maximum 200)

The endpoint returns only the configured `local-user` activity data. It is read-only and parameterized. It is an application/API retrieval surface; the current chat handler does not yet expose model tool-calling, so the LLM does not autonomously invoke this endpoint. The recent 40-item exercise window is included in the normal context snapshot.

Example:

```http
GET /api/v1/ai/exercise-evidence?course_id=skirt-silhouette-mvp&limit=100
```

## Data and safety limits

- No database schema changes or migrations.
- No changes to Learning Engine, Progress Engine, or telemetry event writing.
- All additions are read-only.
- Learning History payloads larger than 6 KB are represented by a truncation marker.
- Individual state JSON values larger than 8 KB are represented by a truncation marker.
- Exercise payload strings are capped at 2,000 characters; arrays and objects are bounded.
- The overall AI context remains bounded by the existing 36,000-character limit; low-priority detail is trimmed first.
- `occurred_at`/`created_at` synchronization semantics were not investigated or changed.

## Tests and verification

- `gofmt` completed successfully for all changed Go files.
- Unit tests were updated to verify that free-form answer content is retained and unknown telemetry fields are excluded.
- Full Go tests could not run in this environment: repository `go.mod` requires Go 1.26.0, while the available local toolchain is Go 1.23.2; downloading Go 1.26.0 was unavailable due network/DNS restrictions.
- No live PostgreSQL integration test was run. Apply the patch, run the migration-free read-only API smoke test against the deployed DB, and run `go test ./internal/ai ./internal/httpapi` with Go 1.26.0 before considering the implementation fully verified.
