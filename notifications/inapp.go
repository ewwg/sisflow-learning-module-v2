package notifications

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type InAppSender struct {
	db *sql.DB
}

func NewInAppSender(db *sql.DB) *InAppSender {
	return &InAppSender{db: db}
}

func (i *InAppSender) Channel() Channel {
	return ChannelInApp
}

func (i *InAppSender) Send(ctx context.Context, msg Message) error {
	query := `
        INSERT INTO notifications (user_id, title, body, channel, status, created_at)
        VALUES ($1, $2, $3, $4, $5, $6)
    `

	_, err := i.db.ExecContext(ctx, query,
		msg.UserID,
		msg.Title,
		msg.Body,
		"inapp",
		"sent",
		time.Now().UTC(),
	)

	if err != nil {
		return fmt.Errorf("inapp save failed: %w", err)
	}

	return nil
}
