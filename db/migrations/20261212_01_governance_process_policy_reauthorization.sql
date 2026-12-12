-- Permit a running Governance Process to move only to a newer version of
-- the same Policy Graph, and only when a matching immutable audit event has
-- already been written in the same transaction. The event stores the
-- PostgreSQL transaction ID, which the trigger verifies. Workflow and
-- Organization pins remain immutable.
--
-- The application must insert process_policy_reauthorized before updating
-- policy_version. A failed UPDATE aborts the transaction and rolls the event
-- back with it.

ALTER TABLE public.governance_process_events
    DROP CONSTRAINT IF EXISTS governance_process_events_event_type_check;

ALTER TABLE public.governance_process_events
    ADD CONSTRAINT governance_process_events_event_type_check
    CHECK (event_type IN (
        'process_started',
        'transition_resolved',
        'process_completed',
        'process_blocked',
        'clarification_requested',
        'result_submitted',
        'process_policy_reauthorized'
    ));

CREATE OR REPLACE FUNCTION public.governance_process_graph_version_immutable()
RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
    has_matching_reauthorization_event BOOLEAN;
BEGIN
    -- Workflow and Organization references, creator and creation time are
    -- immutable for the entire lifetime of the process.
    IF OLD.graph_type IS DISTINCT FROM NEW.graph_type
       OR OLD.graph_id IS DISTINCT FROM NEW.graph_id
       OR OLD.graph_version IS DISTINCT FROM NEW.graph_version
       OR OLD.organization_graph_type IS DISTINCT FROM NEW.organization_graph_type
       OR OLD.organization_graph_id IS DISTINCT FROM NEW.organization_graph_id
       OR OLD.organization_version IS DISTINCT FROM NEW.organization_version
       OR OLD.created_by IS DISTINCT FROM NEW.created_by
       OR OLD.created_at IS DISTINCT FROM NEW.created_at THEN
        RAISE EXCEPTION 'governance process graph identity/version is immutable';
    END IF;

    -- Policy pin changes are allowed only as a forward version move of the
    -- same graph identity on a running process.
    IF OLD.policy_graph_type IS DISTINCT FROM NEW.policy_graph_type
       OR OLD.policy_graph_id IS DISTINCT FROM NEW.policy_graph_id THEN
        RAISE EXCEPTION 'governance process Policy graph identity is immutable';
    END IF;

    IF OLD.policy_version IS DISTINCT FROM NEW.policy_version THEN
        IF OLD.status <> 'running'
           OR NEW.status <> 'running'
           OR OLD.policy_graph_id IS NULL
           OR NEW.policy_version IS NULL
           OR NEW.policy_version <= OLD.policy_version THEN
            RAISE EXCEPTION 'governance process Policy version may only advance on a running process';
        END IF;

        SELECT EXISTS (
            SELECT 1
            FROM public.governance_process_events e
            WHERE e.process_id = OLD.id
              AND e.event_type = 'process_policy_reauthorized'
              AND e.command = 'process.policy.reauthorize'
              AND e.metadata->>'transaction_id' = txid_current()::text
              AND NULLIF(BTRIM(e.actor_id), '') IS NOT NULL
              AND e.metadata->>'from_policy_graph_id' = OLD.policy_graph_id
              AND e.metadata->>'from_policy_version' = OLD.policy_version::text
              AND e.metadata->>'to_policy_graph_id' = NEW.policy_graph_id
              AND e.metadata->>'to_policy_version' = NEW.policy_version::text
              AND e.metadata->>'organization_graph_id' = OLD.organization_graph_id
              AND e.metadata->>'organization_version' = OLD.organization_version::text
              AND NULLIF(BTRIM(e.metadata->>'reason'), '') IS NOT NULL
              AND NULLIF(BTRIM(e.metadata->>'authorization_rule'), '') IS NOT NULL
        )
        INTO has_matching_reauthorization_event;

        IF NOT has_matching_reauthorization_event THEN
            RAISE EXCEPTION 'Policy pin update requires a matching process_policy_reauthorized audit event';
        END IF;
    END IF;

    IF OLD.status IN ('completed','cancelled') AND NEW.status IS DISTINCT FROM OLD.status THEN
        RAISE EXCEPTION 'completed/cancelled governance process cannot be reopened';
    END IF;

    RETURN NEW;
END;
$$;
