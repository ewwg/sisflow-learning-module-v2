# SisFlow AI — Initiation Engine + Intervention Manager (Stage 5)

## What changed
- Added a conservative `InitiationEngine` that evaluates only explicit telemetry-derived `BehaviorAnalysis` values.
- Added `InterventionManager` with PostgreSQL persistence, listing, status transitions, and pending-proposal deduplication.
- Added migration `db/migrations/20261206_ai_interventions.sql`.
- AI chat evaluates initiation candidates after the Orchestrator returns behavior evidence. Candidates are persisted as `pending` and returned in the chat response and assistant-message metadata.
- Added `GET /api/v1/ai/interventions` and `PATCH /api/v1/ai/interventions/{id}`. Supported transitions are `accepted`, `dismissed`, and `completed`.
- Wired the manager to the existing PostgreSQL connection.

## Trigger policy in Stage 5
A support proposal is created only when the selected evidence sample has:
- at least 3 evaluated answers with explicit boolean `correct`;
- at least 3 incorrect answers;
- an incorrect-answer ratio of at least 60%.

The candidate offers help with the exercise. It does not claim that the user is distressed, unmotivated, incapable, or has a stable trait.

## Safety and current limitations
- `pending` means proposal awaiting user decision, not a delivered notification.
- This stage does not send push/email/in-app notifications, initiate an unsolicited dialogue, change learning routes, or execute actions.
- The notification package source/schema was absent from the inspected source archive, although main imports it. No assumptions were made about its internal APIs or tables.
- There is no global cooldown across conversations yet. Pending proposals are deduplicated by conversation + role + trigger.
- The migration must be applied before persistence endpoints become available.
- User scope remains the existing single-user `local-user` deployment.

## Verification
- Go formatting applied.
- ZIP integrity and patch applicability checked against the exact Stage 4 archive.
- Full Go tests and live PostgreSQL integration were not run in this environment; the project's go.mod requires Go 1.26.0 while the available local toolchain is older.
