# SisFlow AI — Stage 6: Proactivity Engine

## Scope

Adds autonomous, telemetry-driven initiation independently of chat requests and connects resulting proposals to the existing Notifications package supplied in `notifications06.zip`.

## Integration discovered in source

- Stage 5 `cmd/server/main.go` already initializes `notifications.InitService`, `PolicyEngine`, `PolicyOutboxWorker`, and notification retry worker.
- Stage 5 runtime event persistence already enqueues LearningRuntime events into `notification_policy_outbox` transactionally.
- The supplied `notifications` package includes In-App, Email, Telegram, Push, Windows Toast, durable policy outbox and delivery retry.
- Stage 5 `ai_interventions` are currently created from chat flow and require a conversation id. Stage 6 adds a separate telemetry-originated proposal path with `conversation_id = NULL`.

## Added

- `internal/ai/proactivity_worker.go`: periodic scan of active learning sessions, bounded recent answer evidence, BehaviorAnalyzer + InitiationEngine, durable single-user per-trigger cooldown, intervention persistence and In-App notification.
- `internal/ai/proactivity_worker_test.go`: evidence threshold and missing-correctness tests.
- `db/migrations/20261206_ai_proactivity_state.sql`: persistent cooldown and provenance.
- `notifications/`: exact package contents merged from the user-provided `notifications06.zip`.
- `cmd/server/main.go`: starts the proactivity worker alongside existing notification workers.

## Trigger semantics

- Uses only recent `learning_answer_evaluated`, `learning_answer_submitted`, and `exercise_answer_changed` records from `telemetry_events`.
- A candidate is produced only by the existing conservative InitiationEngine threshold: at least 3 evaluated answers, at least 3 incorrect, and incorrect rate >= 60%, with explicit boolean `correct`.
- Current role is Trainer.
- Default scan lookback is 30 minutes; polling is every 30 seconds; cooldown is 24 hours per session/trigger.
- Sample is bounded to 40 events per session; scan is bounded to 50 active sessions per cycle.

## Delivery safety

- Autonomous notifications are In-App only in this stage. Email, Telegram, Push and Windows Toast remain available in the existing Notifications package but are not automatically used for AI proactive outreach until explicitly configured in a later stage.
- Notification delivery is idempotent by `ai-intervention:<intervention_id>`.
- The worker does not send message contents to external channels.
- The worker does not modify learning routes, skill profiles, or course progress.
- No LLM-generated diagnosis or emotion inference is used.

## Migration

Apply `db/migrations/20261206_ai_proactivity_state.sql` after `db/migrations/20261206_ai_interventions.sql`.

The existing notification package migrations 001–003 remain separate and must be applied in their documented order if not already applied.

## Verification

- `gofmt` and `git diff --check` run.
- Pure proactivity tests added.
- Full Go test suite and live PostgreSQL/notification delivery tests were not run in this environment.
