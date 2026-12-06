# SisFlow AI — Stage 7: Intervention Feedback Loop

## Scope

Adds an auditable feedback loop around AI proposals created by chat initiation and the autonomous Proactivity Worker.

## Added

- Migration `db/migrations/20261206_ai_intervention_feedback.sql` creates immutable `ai_intervention_events` records for proposal creation, status changes, and user feedback.
- `InterventionManager.SetStatus` now records the previous and next status in the same transaction as the state update.
- `InterventionManager.RecordFeedback` stores an optional usefulness score (1–5) and/or a comment (up to 1000 characters).
- `InterventionManager.ListEvents` exposes a bounded lifecycle history.
- API:
  - `GET /api/v1/ai/interventions/{id}/events`
  - `POST /api/v1/ai/interventions/{id}/feedback` with `{ "usefulness": 1..5, "comment": "..." }`; either field may be supplied.
  - Existing `PATCH /api/v1/ai/interventions/{id}` remains the status transition endpoint.
- Chat-created and autonomous proposals both write a `proposal_created` event.
- AI chat displays recent proposals and lets the user accept, dismiss, complete, and submit optional usefulness feedback.

## Behavior and safety

- User identity remains the existing single-user `local-user` scope.
- Feedback is explicit and user-submitted; no sentiment or psychological interpretation is inferred.
- Status changes and their audit records are atomic.
- Dismissed and completed proposals are terminal in this stage.
- Feedback does not automatically alter learning routes, skill levels, notifications channels, or AI policy thresholds.
- Existing proposal evidence remains unchanged and is not copied into feedback records.

## Migration

Apply `db/migrations/20261206_ai_intervention_feedback.sql` after `db/migrations/20261206_ai_interventions.sql`. It is independent of `20261206_ai_proactivity_state.sql` and may be applied after Stage 6 migrations are present.

## Verification

- Go formatting and frontend build/lint checks are run where available.
- Full Go tests require Go 1.26.0; this environment cannot download the toolchain, so the complete Go test suite and live PostgreSQL integration are not claimed as passed.
