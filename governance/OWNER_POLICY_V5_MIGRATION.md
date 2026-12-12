# Owner Policy v5 rollout

This change adds Owner lifecycle permissions and an audited, policy-checked way
to move an already-running process to a newer Policy Graph version. It does not
rewrite Policy v4 or mutate any process automatically.

## 1. Merge and publish Policy v5

1. Review and merge the Owner Policy v5 pull request.
2. The server default now selects Policy v5. An empty `config.json` (or a
   config without a `governance` override) uses that default. If the selected
   local config explicitly pins Policy v4, change only that Policy reference
   to version 5:

   ```json
   "policy": {
     "graph_id": "sisflow-ai-governance-policy",
     "version": 5
   }
   ```

   Keep the currently selected Organization and Workflow references unchanged.
3. Run the explicit bootstrap command:

   ```powershell
   go run ./cmd/governance-bootstrap
   ```

   Bootstrap publishes only the three graph versions selected in
   `config.json`. It locates Policy v5 by graph ID and version and reads
   `governance/examples/v1/policy-v5.example.json`.
4. Restart the server. Startup must report
   `policy=sisflow-ai-governance-policy@v5`.

## 2. Identify the existing test process

Do not call the Owner initiation test endpoint again. Find the process already
created by the one approved test run:

```sql
SELECT
    id,
    graph_id,
    graph_version,
    organization_graph_id,
    organization_version,
    policy_graph_id,
    policy_version,
    current_node,
    status,
    created_by,
    context,
    created_at
FROM public.governance_process_instances
WHERE context->>'purpose' = 'owner-governance-initiation-test'
ORDER BY created_at DESC;
```

Confirm that exactly the intended process is selected and that it is still
running with Policy v4. Do not infer the process ID from prior assistant text.

## 3. Reauthorize the existing process

After Policy v5 is published and active in the restarted server, invoke the
Governance operation from the Owner role:

```json
{
  "operation": "reauthorize_process_policy",
  "process_id": "<confirmed-existing-process-id>",
  "reason": "Owner approved migration of the existing test process from Policy v4 to Policy v5"
}
```

The target Policy ID and version are taken from the server's active graph
selection; they are not accepted from the model. The operation:

- locks the process row;
- requires a running Workflow process with complete pinned authority;
- keeps its Workflow and Organization pins unchanged;
- resolves the Owner against the process's pinned Organization version;
- requires an explicit allow rule in the newer published Policy;
- updates the Policy pin and writes
  `process_policy_reauthorized` in one transaction.

A non-Owner role, an unpublished Policy, a different Policy graph ID, an older
or equal version, a missing reason, or a Policy without the explicit allow rule
is rejected.

## 4. Verify the audit trail

```sql
SELECT
    id,
    policy_graph_id,
    policy_version,
    organization_graph_id,
    organization_version,
    current_node,
    status,
    updated_at
FROM public.governance_process_instances
WHERE id = '<confirmed-existing-process-id>'::uuid;

SELECT
    event_type,
    actor_id,
    command,
    metadata,
    created_at
FROM public.governance_process_events
WHERE process_id = '<confirmed-existing-process-id>'::uuid
  AND event_type = 'process_policy_reauthorized'
ORDER BY created_at DESC;
```

Expected: the same process ID, unchanged Workflow and Organization pins,
Policy v5, and one audit event containing the old/new Policy versions, reason,
actor, pinned Organization version, and authorization rule.

Only after verifying this should Owner continue advancing the existing process.
