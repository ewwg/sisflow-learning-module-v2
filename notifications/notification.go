package notifications

import "context"

// Типы каналов
type Channel string

const (
	ChannelEmail    Channel = "email"
	ChannelPush     Channel = "push"
	ChannelTelegram Channel = "telegram"
	ChannelInApp    Channel = "inapp"
)

// Сообщение для отправки
type Message struct {
	UserID   int64
	Title    string
	Body     string
	Channels []Channel // приоритет: первый успешный канал
	Metadata map[string]interface{}
}

// Интерфейс отправителя
type Sender interface {
	Send(ctx context.Context, msg Message) error
	Channel() Channel
}

// Интерфейс сервиса уведомлений
type Service interface {
	Send(ctx context.Context, msg Message) error
}
