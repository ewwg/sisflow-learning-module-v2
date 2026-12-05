# SisFlow AI Orchestrator — Stage 2

## Purpose
Connect the existing provider-neutral AI Service to the read-only Data Access Layer from Stage 1. This stage introduces bounded, model-planned retrieval; it does not add autonomous writes or change learning state.

## Request flow
1. Existing chat request, role instruction, conversation history, retrieved memories, and Context Builder output are assembled by the existing handler.
2. The Orchestrator asks the configured LLM for a JSON read plan using only the currently `available` Data Access registry entries.
3. The plan is validated server-side. Only registered/available source IDs and filters declared by that source are accepted.
4. At most 3 read operations are executed per chat request, with a maximum of 20 records per read.
5. Retrieved records are passed to the final LLM call as explicitly untrusted evidence. Evidence is capped to 24 KB while preserving valid JSON.
6. The final answer, used sources, record count, and planning status are returned and persisted in assistant-message metadata.

## Safety and scope
- Read-only only. No write, delete, notification, route-change, profile-update, or other action tools are exposed.
- User scope remains server-resolved `local-user`; the model cannot choose a user ID.
- Unavailable sources (`notifications`, `journal`) are not callable.
- Unsupported filters, invalid timestamps, overlong values, unknown sources, and unavailable sources are rejected.
- A malformed plan or planner failure falls back to ordinary chat without performing data reads.
- A source read failure is reported to the final model as a warning; it does not silently become evidence of absence.
- This stage does not define role-specific data permissions. The existing shared data-access scope remains unchanged pending the agreed data inventory/access-design phase.

## API response additions
`POST /api/v1/ai/chat` now includes:
- `data_sources_used`
- `data_records_read`
- `planning_used`
- `planning_skipped` (when planner fallback was used)

These fields are also stored in assistant-message metadata.

## Tests and verification
- Added unit tests for JSON plan parsing, unavailable-source rejection, supported-filter enforcement, read limits, evidence handoff, and direct-chat fallback.
- `gofmt` completed.
- The production `internal/ai` package compiled with the locally available Go 1.23.2 in an isolated minimal module.
- The four new Orchestrator tests passed in that isolated module.
- Full project tests were not run: repository `go.mod` requires Go 1.26.0, while the available local toolchain is Go 1.23.2 and downloading Go 1.26.0 is unavailable in this environment.
- No live PostgreSQL or OpenRouter integration test was run.

## Baseline
Patch is based exactly on `sisflow-learning-module-v20312-ai-data-access-stage1.zip`.
