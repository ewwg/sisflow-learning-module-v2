-- SisFlow: separate app activity sessions from learning sessions.
-- Run once against the target PostgreSQL database before deploying this build.
BEGIN;

ALTER TABLE public.sessions
    ADD COLUMN IF NOT EXISTS parent_session_id text NULL;

DO $$
DECLARE c record;
BEGIN
    FOR c IN
        SELECT conname
        FROM pg_constraint
        WHERE conrelid = 'public.sessions'::regclass
          AND contype = 'c'
          AND pg_get_constraintdef(oid) ILIKE '%session_type%'
    LOOP
        EXECUTE format('ALTER TABLE public.sessions DROP CONSTRAINT %I', c.conname);
    END LOOP;
END $$;

ALTER TABLE public.sessions
    ADD CONSTRAINT sessions_session_type_check
    CHECK (session_type IN ('diagnostic', 'learning', 'practice', 'assessment', 'activity'));

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conrelid = 'public.sessions'::regclass
          AND conname = 'sessions_parent_session_id_fkey'
    ) THEN
        ALTER TABLE public.sessions
            ADD CONSTRAINT sessions_parent_session_id_fkey
            FOREIGN KEY (parent_session_id) REFERENCES public.sessions(id)
            ON DELETE SET NULL;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_sessions_parent_session_id
    ON public.sessions(parent_session_id);

COMMIT;
