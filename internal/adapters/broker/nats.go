package broker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"url-shortener/internal/core/ports"

	"github.com/nats-io/nats.go"
)

const (
	// Определим тему, в которую будем публиковать события.
	clickEventsSubject = "clicks.events"
	streamName         = "CLICKS"
)

// NatsPublisher - это адаптер, реализующий порт AnalyticsPublisher для NATS.
type NatsPublisher struct {
	conn *nats.Conn
	js   nats.JetStreamContext
	log  *slog.Logger
}

// NewNatsPublisher создает новый экземпляр адаптера.
func NewNatsPublisher(url string, log *slog.Logger) (*NatsPublisher, error) {
	// Подключаемся к NATS-серверу.
	conn, err := nats.Connect(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to nats: %w", err)
	}

	log.Info("Successfully connected to NATS server")

	time.Sleep(2 * time.Second)

	js, err := conn.JetStream()
	if err != nil {
		return nil, fmt.Errorf("failed to get jetstream context: %w", err)
	}

	stream, _ := js.StreamInfo(streamName)

	if stream == nil {
		log.Info("Creating NATS stream", slog.String("stream_name", streamName))
		_, err := js.AddStream(&nats.StreamConfig{
			Name:     streamName,
			Subjects: []string{clickEventsSubject},
		})
		if err != nil {
			return nil, fmt.Errorf("failed to create nats stream: %w", err)
		}
	}

	return &NatsPublisher{conn: conn, js: js, log: log}, nil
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
	_, err = p.js.Publish(clickEventsSubject, data)
	if err != nil {
		return fmt.Errorf("failed to publish click event to jetstream: %w", err)
	}

	// Для отладки
	p.log.Debug("Published click event for alias '%s' to subject '%s'", slog.String("alias", event.Alias), slog.String("subject", clickEventsSubject))

	return nil
}
