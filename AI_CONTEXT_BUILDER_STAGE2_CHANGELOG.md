# SisFlow AI Context Builder — Stage 2

## Purpose
Extend the existing read-only Context Builder so the external model receives a factual snapshot of SisFlow's learning structure and progress, not only recent activity and profile rows.

## Added context sources
- Progress overview aggregates from `telemetry_events` joined to activity `sessions` for `local-user`.
- Per-course progress for up to 12 recently active courses: event volume, starts/completion, distinct steps and exercises, answers, correctness, hints, retries, module/topic/lesson/material openings, and last activity.
- Canonical curriculum hierarchy from `modules`, `module_topics`, `module_skill_operations`, `skills`, and `operations`.
- Canonical skill/operation evidence from `session_skill_results`, using the same thresholds and integer accuracy calculation as `internal/httpapi/skill_progress.go`.
- Existing user skill profiles, recent activity sessions, and recent telemetry remain included.

## Progress fields
The aggregate includes event and activity-session counts, started/completed courses, practice topics, course topics, modules, steps, lessons, materials, observed skills, evaluated answers, correct/incorrect answers and accuracy, learning/practice exercise activity, hints, retries, skipped steps, visited pages, attempts, route decisions, mentoring events, last activity, and the most frequent event types.

## Safety and bounds
- Read-only; no learning records are changed.
- Uses the existing `local-user` scope.
- Telemetry payload remains allowlisted; free-form answer text and unknown fields are excluded.
- Individual context sources fail independently and are logged; a source failure does not disable chat.
- Maximum assembled context size is 36,000 characters.
- Context is trimmed by removing lower-priority recent detail/descriptions; JSON is never cut mid-document.

## Files changed
- `internal/ai/context_builder.go`
- `internal/ai/context_curriculum.go` (new)
- `internal/ai/context_builder_test.go`
- `AI_GATEWAY.md`

## Verification
- `GO111MODULE=off GOTOOLCHAIN=local go test -race ./internal/ai` — passed.
- `GO111MODULE=off GOTOOLCHAIN=local go vet ./internal/ai` — passed.
- Full application / HTTP API tests were not run: this environment has Go 1.23.2 while `go.mod` requires Go 1.26.0. No live PostgreSQL integration test was available.
