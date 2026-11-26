package notifications

import (
	"context"
	"fmt"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"google.golang.org/api/option"
)

type PushSender struct {
	client *messaging.Client
}

func NewPushSender(ctx context.Context, credentialsPath string) (*PushSender, error) {
	opt := option.WithCredentialsFile(credentialsPath)
	app, err := firebase.NewApp(ctx, nil, opt)
	if err != nil {
		return nil, fmt.Errorf("firebase init failed: %w", err)
	}

	client, err := app.Messaging(ctx)
	if err != nil {
		return nil, fmt.Errorf("firebase messaging init failed: %w", err)
	}

	return &PushSender{client: client}, nil
}

func (p *PushSender) Channel() Channel {
	return ChannelPush
}

func (p *PushSender) Send(ctx context.Context, msg Message) error {
	// Получаем push-токен пользователя
	token, ok := msg.Metadata["push_token"].(string)
	if !ok || token == "" {
		return fmt.Errorf("push_token not found in metadata")
	}

	message := &messaging.Message{
		Token: token,
		Notification: &messaging.Notification{
			Title: msg.Title,
			Body:  msg.Body,
		},
	}

	_, err := p.client.Send(ctx, message)
	if err != nil {
		return fmt.Errorf("push send failed: %w", err)
	}

	return nil
}
