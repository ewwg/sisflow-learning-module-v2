-- Speeds up chronological reads for one activity session.
-- Session History reads the existing telemetry_events table; no event copy
-- or additional history table is created.
CREATE INDEX IF NOT EXISTS telemetry_events_session_created_at_idx
    ON public.telemetry_events (session_id, created_at DESC);

-- Speeds up listing activity sessions while excluding learning/practice rows.
CREATE INDEX IF NOT EXISTS sessions_activity_type_idx
    ON public.sessions (id)
    WHERE session_type = 'activity';
