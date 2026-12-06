# SisFlow Governance — Executor & Dispatch Engine v1

## Purpose and boundary

This stage adds a durable dispatch mechanism for Governance Assignments and a server-side executor adapter contract. It does not invent an executor for any domain. Learning Runtime, Practice, Reflection, and other domain components remain independent; an adapter must be explicitly registered by trusted server code before an Organization participant can receive work.

The existing `/api/v1/assignments/execute` endpoint is the Core-to-LearningRuntime hand-off for its own assignment-item contract. It is not silently treated as a Governance Assignment adapter: Governance Assignment instructions do not currently define the required `assignment_item_id`, `user_id`, `session_id`, `course_id`, and `course_version` mapping. A future adapter must define and validate that mapping explicitly.

## Components

- `ExecutorRegistry`: maps an Organization participant ID to a server-registered `Executor` implementation. Registration is code/configuration only; there is no client registration endpoint.
- `Executor`: accepts an `ExecutionRequest` containing a stable `execution_id` and immutable Assignment snapshot.
- `ExecutionOutcome`: exactly one of `result`, `blocked_reason`, or `clarification_question`.
- `DispatchEngine`: claims eligible outbox rows, starts execution, and records the outcome through the existing Assignment Lifecycle service.
- PostgreSQL outbox: one dispatch row per newly created Assignment, created by a trigger in the same transaction.
- Dispatch audit: append-only events for retries and dispatch outcomes.

## Dispatch lifecycle

`assignment created → pending → processing → awaiting_review | waiting_resolution | failed`

1. Assignment creation inserts a durable dispatch row in the same database transaction.
2. The worker claims only rows whose `assigned_to` has an Executor registered by trusted server code. Claims use `FOR UPDATE SKIP LOCKED` and a lease.
3. The worker accepts an `assigned` Assignment as the assigned participant, after the normal pinned Organization/Policy authorization checks.
4. The Executor receives the stable `execution_id`. Repeated calls with the same ID are possible after a crash/lease expiry; adapters MUST be idempotent for that ID.
5. A `result` is submitted through Assignment Lifecycle and becomes `result_submitted`; dispatch status becomes `awaiting_review`. The executor cannot approve its own result.
6. A `blocked_reason` or `clarification_question` moves the Assignment into the existing exception path and dispatch status becomes `waiting_resolution`.
7. Adapter errors and invalid outcomes use exponential retry backoff. After the configured maximum attempt count, dispatch is marked `failed` for operator review.

Crash recovery recognizes already-applied Assignment states (`result_submitted`, `blocked`, `clarification_requested`) and closes the dispatch record without rerunning the executor.

## API

- `GET /api/v1/governance/assignments/{id}/dispatch` — read dispatch status, attempts, stable execution ID, next availability, and last error.

Existing Assignment lifecycle endpoints remain the only public mutation interface. No public endpoint can register an Executor or impersonate an assigned agent.

## Runtime integration

The server constructs an empty `ExecutorRegistry` and starts the polling worker. With no registered adapters, the worker is intentionally inert: pending dispatch rows remain pending. This is not a claim that AI agents or domain engines are already executing Governance Assignments. A later integration stage must register explicit adapters and provide trusted identity/configuration for them.

## Migration

Apply `20261206_07_governance_dispatch_engine.sql` after `20261206_06_governance_assignments.sql`. The migration creates the outbox and append-only dispatch audit, then adds a trigger for newly created assignments. Existing assignments are not backfilled automatically.

## Deliberate limits

- No default AI executor or LLM tool execution.
- No automatic mapping from Governance Assignment text to Learning Runtime course/task parameters.
- No notification delivery, SLA/deadline engine, or human approval automation.
- No changes to CourseGraph, Learning Runtime, Practice, Reflection, or course JSON.
- No new role data-access matrix and no multi-user/tenant architecture.
- The current HTTP actor remains server-configured `local-user`; this stage does not create an authenticated external agent callback channel.

## Verification

- Isolated Go 1.23 tests for Governance and HTTP API packages pass.
- `gofmt` passes for changed Go files.
- Full project tests/build are not run because `go.mod` requires Go 1.26 and the available local toolchain is Go 1.23.2.
- PostgreSQL migration execution/integration is not run in this environment.
