package notifications

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrNotificationNotFound = errors.New("notification not found")

type Notification struct {
	ID            int64      `json:"id"`
	UserID        string     `json:"user_id"`
	Type          string     `json:"type"`
	Title         string     `json:"title"`
	Body          string     `json:"body"`
	SourceEventID *string    `json:"source_event_id,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	ReadAt        *time.Time `json:"read_at,omitempty"`
}

type Delivery struct {
	ID             int64      `json:"id"`
	NotificationID int64      `json:"notification_id"`
	Channel        Channel    `json:"channel"`
	Status         string     `json:"status"`
	AttemptCount   int        `json:"attempt_count"`
	LastError      *string    `json:"last_error,omitempty"`
	SentAt         *time.Time `json:"sent_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type Store struct{ db *sql.DB }

func NewStore(db *sql.DB) *Store { return &Store{db: db} }

// Create stores a notification. A non-empty source_event_id makes creation
// idempotent for a recipient; retries return the already persisted row.
func (s *Store) Create(ctx context.Context, n Notification) (Notification, bool, error) {
	if s == nil || s.db == nil {
		return Notification{}, false, errors.New("notification store: database is nil")
	}
	n.UserID = strings.TrimSpace(n.UserID)
	n.Type = strings.TrimSpace(n.Type)
	n.Title = strings.TrimSpace(n.Title)
	if n.UserID == "" || n.Title == "" {
		return Notification{}, false, errors.New("notification user_id and title are required")
	}
	if n.Type == "" {
		n.Type = "general"
	}
	if n.CreatedAt.IsZero() {
		n.CreatedAt = time.Now().UTC()
	}

	const insert = `
		INSERT INTO public.notifications
			(recipient_key, notification_type, title, body, source_event_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (recipient_key, source_event_id)
		WHERE recipient_key IS NOT NULL AND source_event_id IS NOT NULL
		DO NOTHING
		RETURNING id, COALESCE(recipient_key, user_id::text), notification_type, title, body, source_event_id, created_at, read_at`

	created, err := scanNotification(s.db.QueryRowContext(ctx, insert,
		n.UserID, n.Type, n.Title, n.Body, nullableString(n.SourceEventID), n.CreatedAt))
	if err == nil {
		return created, true, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Notification{}, false, fmt.Errorf("create notification: %w", err)
	}
	if n.SourceEventID == nil || strings.TrimSpace(*n.SourceEventID) == "" {
		return Notification{}, false, errors.New("create notification: insert returned no row without an idempotency key")
	}
	const selectExisting = `SELECT id, COALESCE(recipient_key, user_id::text), notification_type, title, body, source_event_id, created_at, read_at
		FROM public.notifications WHERE recipient_key = $1 AND source_event_id = $2`
	existing, err := scanNotification(s.db.QueryRowContext(ctx, selectExisting, n.UserID, *n.SourceEventID))
	if err != nil {
		return Notification{}, false, fmt.Errorf("load existing notification: %w", err)
	}
	return existing, false, nil
}

func (s *Store) List(ctx context.Context, userID string, limit, offset int, unreadOnly bool) ([]Notification, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("notification store: database is nil")
	}
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return nil, errors.New("notification user_id is required")
	}
	if limit < 1 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	query := `SELECT id, COALESCE(recipient_key, user_id::text), notification_type, title, body, source_event_id, created_at, read_at
		FROM public.notifications WHERE (recipient_key = $1 OR (recipient_key IS NULL AND user_id::text = $1))`
	if unreadOnly {
		query += ` AND read_at IS NULL`
	}
	query += ` ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`
	rows, err := s.db.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}
	defer rows.Close()
	items := make([]Notification, 0)
	for rows.Next() {
		item, scanErr := scanNotification(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("scan notification: %w", scanErr)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate notifications: %w", err)
	}
	return items, nil
}

func (s *Store) MarkRead(ctx context.Context, userID string, id int64) error {
	if s == nil || s.db == nil {
		return errors.New("notification store: database is nil")
	}
	if strings.TrimSpace(userID) == "" || id <= 0 {
		return ErrNotificationNotFound
	}
	result, err := s.db.ExecContext(ctx, `UPDATE public.notifications SET read_at = COALESCE(read_at, now()) WHERE id = $1 AND (recipient_key = $2 OR (recipient_key IS NULL AND user_id::text = $2))`, id, userID)
	if err != nil {
		return fmt.Errorf("mark notification read: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("mark notification read rows: %w", err)
	}
	if affected == 0 {
		return ErrNotificationNotFound
	}
	return nil
}

func (s *Store) UpsertDelivery(ctx context.Context, d Delivery) (Delivery, error) {
	if s == nil || s.db == nil {
		return Delivery{}, errors.New("notification store: database is nil")
	}
	if d.NotificationID <= 0 || strings.TrimSpace(string(d.Channel)) == "" {
		return Delivery{}, errors.New("notification_id and channel are required")
	}
	if d.Status == "" {
		d.Status = "pending"
	}
	const query = `INSERT INTO public.notification_deliveries
		(notification_id, channel, status, attempt_count, last_error, sent_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,now())
		ON CONFLICT (notification_id, channel) DO UPDATE SET
			status=EXCLUDED.status, attempt_count=EXCLUDED.attempt_count,
			last_error=EXCLUDED.last_error, sent_at=EXCLUDED.sent_at, updated_at=now()
		RETURNING id, notification_id, channel, status, attempt_count, last_error, sent_at, created_at, updated_at`
	var out Delivery
	var lastErr sql.NullString
	var sentAt sql.NullTime
	err := s.db.QueryRowContext(ctx, query, d.NotificationID, string(d.Channel), d.Status, d.AttemptCount, nullableString(d.LastError), d.SentAt).
		Scan(&out.ID, &out.NotificationID, &out.Channel, &out.Status, &out.AttemptCount, &lastErr, &sentAt, &out.CreatedAt, &out.UpdatedAt)
	if err != nil {
		return Delivery{}, fmt.Errorf("upsert notification delivery: %w", err)
	}
	if lastErr.Valid {
		out.LastError = &lastErr.String
	}
	if sentAt.Valid {
		out.SentAt = &sentAt.Time
	}
	return out, nil
}

type rowScanner interface{ Scan(dest ...any) error }

func scanNotification(row rowScanner) (Notification, error) {
	var n Notification
	var source sql.NullString
	var readAt sql.NullTime
	err := row.Scan(&n.ID, &n.UserID, &n.Type, &n.Title, &n.Body, &source, &n.CreatedAt, &readAt)
	if source.Valid {
		n.SourceEventID = &source.String
	}
	if readAt.Valid {
		n.ReadAt = &readAt.Time
	}
	return n, err
}
func nullableString(value *string) any {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil
	}
	return *value
}

// BeginDelivery atomically creates a pending delivery or increments the attempt
// counter for an existing (notification, channel) pair.
func (s *Store) BeginDelivery(ctx context.Context, notificationID int64, channel Channel) (Delivery, error) {
	if s == nil || s.db == nil {
		return Delivery{}, errors.New("notification store: database is nil")
	}
	if notificationID <= 0 || strings.TrimSpace(string(channel)) == "" {
		return Delivery{}, errors.New("notification_id and channel are required")
	}
	const query = `INSERT INTO public.notification_deliveries
		(notification_id, channel, status, attempt_count, updated_at)
		VALUES ($1, $2, 'pending', 1, now())
		ON CONFLICT (notification_id, channel) DO UPDATE SET
			status='pending', attempt_count=public.notification_deliveries.attempt_count + 1,
			last_error=NULL, sent_at=NULL, updated_at=now()
		RETURNING id, notification_id, channel, status, attempt_count, last_error, sent_at, created_at, updated_at`
	var out Delivery
	var lastErr sql.NullString
	var sentAt sql.NullTime
	err := s.db.QueryRowContext(ctx, query, notificationID, string(channel)).Scan(
		&out.ID, &out.NotificationID, &out.Channel, &out.Status, &out.AttemptCount, &lastErr, &sentAt, &out.CreatedAt, &out.UpdatedAt)
	if err != nil {
		return Delivery{}, fmt.Errorf("begin notification delivery: %w", err)
	}
	if lastErr.Valid {
		out.LastError = &lastErr.String
	}
	if sentAt.Valid {
		out.SentAt = &sentAt.Time
	}
	return out, nil
}

// FinishDelivery records the outcome of the attempt started by BeginDelivery.
func (s *Store) FinishDelivery(ctx context.Context, d Delivery) error {
	if s == nil || s.db == nil {
		return errors.New("notification store: database is nil")
	}
	if d.NotificationID <= 0 || strings.TrimSpace(string(d.Channel)) == "" {
		return errors.New("notification_id and channel are required")
	}
	if d.Status == "" {
		return errors.New("delivery status is required")
	}
	_, err := s.db.ExecContext(ctx, `UPDATE public.notification_deliveries
		SET status=$3, last_error=$4, sent_at=$5, updated_at=now()
		WHERE notification_id=$1 AND channel=$2`, d.NotificationID, string(d.Channel), d.Status, nullableString(d.LastError), d.SentAt)
	if err != nil {
		return fmt.Errorf("finish notification delivery: %w", err)
	}
	return nil
}
