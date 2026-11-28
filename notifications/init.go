package notifications

import (
	"context"
	"database/sql"
)

type Config struct {
	Email    EmailConfig
	Telegram struct {
		Token string
	}
	Push struct {
		CredentialsPath string
	}
}

func InitService(ctx context.Context, cfg Config, db *sql.DB) (*MultiChannelService, error) {
	svc := NewService()
	svc.SetStore(db)

	// Email
	if cfg.Email.Host != "" {
		svc.Register(NewEmailSender(cfg.Email))
	}

	// Telegram
	if cfg.Telegram.Token != "" {
		tgSender, err := NewTelegramSender(cfg.Telegram.Token)
		if err != nil {
			return nil, err
		}
		svc.Register(tgSender)
	}

	// Push
	if cfg.Push.CredentialsPath != "" {
		pushSender, err := NewPushSender(ctx, cfg.Push.CredentialsPath)
		if err != nil {
			return nil, err
		}
		svc.Register(pushSender)
	}

	// In-App (всегда доступен)
	svc.Register(NewInAppSender(db))

	return svc, nil
}
