-- =========================================
-- LESSONS
-- =========================================

CREATE TABLE IF NOT EXISTS lessons (

    id bigserial PRIMARY KEY,

    code text NOT NULL UNIQUE,

    title text NOT NULL,

    body jsonb NOT NULL DEFAULT '{}'::jsonb,

    version int NOT NULL DEFAULT 1,

    created_at timestamptz DEFAULT now()

);


CREATE INDEX IF NOT EXISTS idx_lessons_code
ON lessons(code);



-- =========================================
-- EXERCISES
-- =========================================

CREATE TABLE IF NOT EXISTS exercises (

    id bigserial PRIMARY KEY,

    code text NOT NULL UNIQUE,

    type text NOT NULL,

    config jsonb NOT NULL DEFAULT '{}'::jsonb,

    version int NOT NULL DEFAULT 1,

    created_at timestamptz DEFAULT now()

);


CREATE INDEX IF NOT EXISTS idx_exercises_code
ON exercises(code);



-- =========================================
-- TELEMETRY
-- =========================================

CREATE TABLE IF NOT EXISTS telemetry_events (

    id bigserial PRIMARY KEY,

    session_id text NOT NULL,

    task_id text,

    event_type text NOT NULL,

    payload jsonb NOT NULL DEFAULT '{}'::jsonb,

    created_at timestamptz DEFAULT now()

);


CREATE INDEX IF NOT EXISTS idx_telemetry_session
ON telemetry_events(session_id);


CREATE INDEX IF NOT EXISTS idx_telemetry_type
ON telemetry_events(event_type);