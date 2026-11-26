-- Таблица для in-app уведомлений (PostgreSQL)
CREATE TABLE IF NOT EXISTS notifications (
    id         BIGSERIAL   PRIMARY KEY,
    user_id    BIGINT      NOT NULL,
    title      TEXT        NOT NULL,
    body       TEXT        NOT NULL,
    channel    TEXT        NOT NULL DEFAULT 'inapp',
    status     TEXT        NOT NULL DEFAULT 'sent',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Лента уведомлений пользователя всегда читается «свежие сверху»
CREATE INDEX IF NOT EXISTS idx_notifications_user_created
    ON notifications (user_id, created_at DESC);

-- Для фоновой очистки старых уведомлений по дате
CREATE INDEX IF NOT EXISTS idx_notifications_created
    ON notifications (created_at);
