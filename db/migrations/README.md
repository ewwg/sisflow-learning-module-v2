# Database migration bundle

Source migrations `20261129_*`, `20261205_*` and `20261206_*` were supplied in Library as `db.zip`.
The intervention feedback migration has a foreign key to `ai_interventions`, so filenames are normalized to enforce lexical dependency order:

1. `20261129_telemetry_integrity.sql`
2. `20261129_telemetry_integrity_diagnostics.sql`
3. `20261205_ai_context_memory.sql`
4. `20261205_ai_memory_russian_search.sql`
5. `20261206_01_ai_interventions.sql`
6. `20261206_02_ai_intervention_feedback.sql`
7. `20261206_03_ai_proactivity_state.sql`
8. `20261206_04_governance_graph_foundation.sql`
9. `20261206_05_governance_authority_process_pinning.sql`
10. `20261206_06_governance_assignments.sql`
11. `20261206_07_governance_dispatch_engine.sql`
12. `20261206_08_assignment_acknowledgement.sql`
13. `20261206_09_governance_assignment_learning_runtime.sql`

The SQL statements of the supplied migrations are preserved; CRLF line endings were normalized to LF. The three AI intervention-related filenames are prefixed to guarantee the FK dependency order. Check the target database's migration ledger before applying; do not blindly rerun non-idempotent migrations.

The Authority Process Pinning migration adds nullable Organization/Policy graph-version references to existing process rows. New processes started through the Authority Engine require all three graphs to be published and pin their exact versions. Existing legacy process rows remain unbound and cannot be advanced through the Authority Engine path.


`20261206_07_governance_dispatch_engine.sql` adds the durable dispatch outbox, lease/retry state and append-only dispatch audit. A trigger enqueues new assignments transactionally. Existing assignments are not backfilled. The worker only claims assignments whose assignee has an Executor registered by trusted server code. The Learning Runtime adapter is registered under `execution-layer` in the server.
