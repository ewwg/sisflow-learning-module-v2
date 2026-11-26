package notifications

import (
	"context"
	"fmt"
	"log"
)

type MultiChannelService struct {
	senders map[Channel]Sender
}

func NewService() *MultiChannelService {
	return &MultiChannelService{
		senders: make(map[Channel]Sender),
	}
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

	var lastErr error

	// Пробуем каналы по порядку
	for _, channel := range msg.Channels {
		sender, ok := s.senders[channel]
		if !ok {
			log.Printf("notification: channel %s not registered, skipping", channel)
			continue
		}

		if err := sender.Send(ctx, msg); err != nil {
			log.Printf("notification: channel %s failed: %v", channel, err)
			lastErr = err
			continue // пробуем следующий канал
		}

		// Успешно отправили
		log.Printf("notification: sent via %s to user %d", channel, msg.UserID)
		return nil
	}

	if lastErr != nil {
		return fmt.Errorf("all channels failed for user %d: %w", msg.UserID, lastErr)
	}
	// ни один канал не был зарегистрирован — %w от nil дал бы "%!w(<nil>)"
	return fmt.Errorf("all channels failed for user %d: no registered channel delivered the message", msg.UserID)
}
