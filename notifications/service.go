package notifications

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"
)

type MultiChannelService struct {
	senders map[Channel]Sender
	store   *Store
}

func NewService() *MultiChannelService {
	return &MultiChannelService{
		senders: make(map[Channel]Sender),
	}
}

func (s *MultiChannelService) SetStore(db *sql.DB) {
	if db == nil {
		s.store = nil
		return
	}
	s.store = NewStore(db)
}

// Регистрация отправителя
func (s *MultiChannelService) Register(sender Sender) {
	s.senders[sender.Channel()] = sender
}

// Отправка с приоритетами каналов
func (s *MultiChannelService) Send(ctx context.Context, msg Message) error {
	if len(msg.Channels) == 0 {
		return fmt.Errorf("no channels specified")
	}
	if s.store != nil {
		userKey := strings.TrimSpace(msg.UserKey)
		if userKey == "" {
			userKey = fmt.Sprintf("%d", msg.UserID)
		}
		var sourceEventID *string
		if value := strings.TrimSpace(msg.SourceEventID); value != "" {
			sourceEventID = &value
		}
		notification, inserted, err := s.store.Create(ctx, Notification{
			UserID: userKey, Type: msg.Type, Title: msg.Title, Body: msg.Body,
			SourceEventID: sourceEventID, CreatedAt: time.Now().UTC(), Metadata: msg.Metadata,
		})
		if err != nil {
			return fmt.Errorf("persist notification: %w", err)
		}
		// A repeated source event must not dispatch the same notification again.
		// Failed deliveries will be retried by the durable delivery worker.
		if !inserted {
			return nil
		}
		msg.NotificationID = notification.ID
	}

	var lastErr error
	for _, channel := range msg.Channels {
		sender, ok := s.senders[channel]
		if !ok {
			log.Printf("notification: channel %s not registered, skipping", channel)
			continue
		}
		var attempt Delivery
		if s.store != nil {
			var err error
			attempt, err = s.store.BeginDelivery(ctx, msg.NotificationID, channel)
			if err != nil {
				return fmt.Errorf("begin %s delivery: %w", channel, err)
			}
		}
		sendErr := sender.Send(ctx, msg)
		if s.store != nil {
			attempt.Status = "sent"
			if sendErr != nil {
				attempt.Status = "failed"
				message := sendErr.Error()
				attempt.LastError = &message
			} else {
				attempt.SentAt = timePtr(time.Now().UTC())
			}
			if err := s.store.FinishDelivery(ctx, attempt); err != nil {
				return fmt.Errorf("finish %s delivery: %w", channel, err)
			}
		}
		if sendErr != nil {
			log.Printf("notification: channel %s failed: %v", channel, sendErr)
			lastErr = sendErr
			continue
		}
		if s.store != nil {
			if err := s.store.SuppressOtherDeliveries(ctx, msg.NotificationID, channel); err != nil {
				return fmt.Errorf("suppress fallback deliveries: %w", err)
			}
		}
		log.Printf("notification: sent via %s to recipient %s", channel, msg.UserKey)
		return nil
	}
	if lastErr != nil {
		return fmt.Errorf("all channels failed: %w", lastErr)
	}
	return fmt.Errorf("all channels failed: no registered channel delivered the message")
}

// NewRetryWorker creates a worker using the service's registered channel senders.
// The caller owns its lifecycle and should run it with a cancellable context.
func (s *MultiChannelService) NewRetryWorker(workerID string) *RetryWorker {
	if s == nil {
		return NewRetryWorker(nil, nil, workerID)
	}
	return NewRetryWorker(s.store, s.senders, workerID)
}
