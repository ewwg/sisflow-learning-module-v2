package notifications

import (
	"context"
	"fmt"
	"html"
	"math"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type TelegramSender struct {
	bot *tgbotapi.BotAPI
}

func NewTelegramSender(token string) (*TelegramSender, error) {
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, fmt.Errorf("telegram bot init failed: %w", err)
	}

	return &TelegramSender{bot: bot}, nil
}

func (t *TelegramSender) Channel() Channel {
	return ChannelTelegram
}

// telegramIDFromMetadata достаёт telegram_id вне зависимости от типа:
// int64/int приходят при явной сборке Message, float64 — после JSON-сериализации
// (например, если сообщение прошло через очередь в JSON).
func telegramIDFromMetadata(meta map[string]interface{}) (int64, bool) {
	switch v := meta["telegram_id"].(type) {
	case int64:
		return v, v != 0
	case int:
		return int64(v), v != 0
	case float64:
		if v == math.Trunc(v) {
			return int64(v), v != 0
		}
	}
	return 0, false
}

func (t *TelegramSender) Send(ctx context.Context, msg Message) error {
	telegramID, ok := telegramIDFromMetadata(msg.Metadata)
	if !ok {
		return fmt.Errorf("telegram_id not found in metadata")
	}

	// ParseMode HTML: экранируем текст, иначе <, >, & в теле уведомления
	// дадут ошибку API 400 "can't parse entities"
	text := fmt.Sprintf("<b>%s</b>\n\n%s", html.EscapeString(msg.Title), html.EscapeString(msg.Body))

	tgMsg := tgbotapi.NewMessage(telegramID, text)
	tgMsg.ParseMode = "HTML"

	_, err := t.bot.Send(tgMsg)
	if err != nil {
		return fmt.Errorf("telegram send failed: %w", err)
	}

	return nil
}
