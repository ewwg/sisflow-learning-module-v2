-- Idempotency key for Course Runtime events mirrored into the shared telemetry stream.
-- Existing frontend events are unaffected because they do not have runtime_event_id.
CREATE UNIQUE INDEX IF NOT EXISTS telemetry_events_runtime_event_id_uidx
    ON public.telemetry_events (session_id, (payload->>'runtime_event_id'))
    WHERE payload ? 'runtime_event_id';
