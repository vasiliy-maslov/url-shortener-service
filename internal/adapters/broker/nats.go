package broker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"url-shortener/internal/core/ports"

	"github.com/nats-io/nats.go"
)

const (
	// Определим тему, в которую будем публиковать события.
	clickEventsSubject = "clicks.events"
)

// NatsPublisher - это адаптер, реализующий порт AnalyticsPublisher для NATS.
type NatsPublisher struct {
	conn   *nats.Conn
	logger *slog.Logger
}

// NewNatsPublisher создает новый экземпляр адаптера.
func NewNatsPublisher(url string, logger *slog.Logger) (*NatsPublisher, error) {
	// Подключаемся к NATS-серверу.
	conn, err := nats.Connect(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to nats: %w", err)
	}

	logger.Info("Successfully connected to NATS server")
	return &NatsPublisher{conn: conn}, nil
}

// Close закрывает соединение с NATS.
func (p *NatsPublisher) Close() {
	if p.conn != nil {
		p.conn.Close()
	}
}

// PublishClickEvent реализует метод интерфейса ports.AnalyticsPublisher.
func (p *NatsPublisher) PublishClickEvent(ctx context.Context, event ports.ClickEvent) error {
	// Сериализуем наше событие в JSON.
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal click event: %w", err)
	}

	// Публикуем сообщение в NATS.
	// Publish - это операция "fire and forget" (отправил и забыл).
	// Она не ждет подтверждения от сервера, поэтому очень быстрая.
	if err := p.conn.Publish(clickEventsSubject, data); err != nil {
		return fmt.Errorf("failed to publish click event to nats: %w", err)
	}

	// Для отладки
	p.logger.Debug("Published click event for alias '%s' to subject '%s'", slog.String("alias", event.Alias), slog.String("subject", clickEventsSubject))

	return nil
}
