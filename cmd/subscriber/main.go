package main

import (
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"syscall"
	"url-shortener/internal/core/ports" // Нам нужна структура ClickEvent

	"github.com/nats-io/nats.go"
)

const (
	// Та же самая тема, на которую мы подписываемся.
	clickEventsSubject = "clicks.events"
)

func main() {
	// --- Подключение к NATS ---
	natsURL := "nats://localhost:4222"
	conn, err := nats.Connect(natsURL)
	if err != nil {
		log.Fatalf("Failed to connect to NATS: %v", err)
	}
	defer conn.Close()
	log.Printf("Successfully connected to NATS at %s", natsURL)

	// --- Подписка на тему ---

	// Subscribe - это асинхронная операция.
	// Мы передаем ей функцию (callback), которая будет вызвана
	// для каждого полученного сообщения.
	_, err = conn.Subscribe(clickEventsSubject, func(msg *nats.Msg) {
		var event ports.ClickEvent

		// Десериализуем данные сообщения в нашу структуру.
		if err := json.Unmarshal(msg.Data, &event); err != nil {
			log.Printf("ERROR: Failed to unmarshal event: %v", err)
			return // Просто логируем и выходим, чтобы не сломать подписчика.
		}

		// Выводим полученное событие.
		log.Printf("Received Click Event: Alias=%s, Timestamp=%s", event.Alias, event.Timestamp.Format("2006-01-02 15:04:05"))
	})
	if err != nil {
		log.Fatalf("Failed to subscribe to subject '%s': %v", clickEventsSubject, err)
	}

	log.Printf("Subscribed to subject: %s", clickEventsSubject)
	log.Println("Waiting for click events... (Press Ctrl+C to exit)")

	// --- Ожидание сигнала завершения ---

	// Этот код нужен, чтобы наша программа не завершилась сразу после подписки,
	// а ждала, пока мы не нажмем Ctrl+C.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit // Блокируем выполнение здесь, пока не придет сигнал.

	log.Println("Shutting down subscriber...")
}
