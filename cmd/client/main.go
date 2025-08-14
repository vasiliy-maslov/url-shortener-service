package main

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure" // Для отключения TLS
	shortener_v1 "url-shortener/internal/gen/shortener/v1"
)

func main() {
	// Устанавливаем соединение с нашим gRPC-сервером.
	// Используем insecure.NewCredentials() для отключения TLS, так как у нас нет сертификатов.
	conn, err := grpc.NewClient("localhost:8081", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	// Создаем gRPC-клиента из нашего соединения.
	// Этот клиент был сгенерирован автоматически из .proto файла.
	c := shortener_v1.NewURLShortenerClient(conn)

	// Создаем контекст с таймаутом.
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	// --- Тестируем метод Create ---
	log.Println("--- Calling Create RPC ---")
	createResp, err := c.Create(ctx, &shortener_v1.CreateRequest{
		OriginalUrl: "https://habr.com/ru/companies/ozontech/articles/763294/",
	})
	if err != nil {
		log.Fatalf("Could not create URL: %v", err)
	}
	log.Printf("Create Response: Alias='%s', OriginalURL='%s'", createResp.GetAlias(), createResp.GetOriginalUrl())

	// --- Тестируем метод Get ---
	log.Println("\n--- Calling Get RPC ---")
	getResp, err := c.Get(ctx, &shortener_v1.GetRequest{
		Alias: createResp.GetAlias(),
	})
	if err != nil {
		log.Fatalf("Could not get URL: %v", err)
	}
	log.Printf("Get Response: OriginalURL='%s'", getResp.GetOriginalUrl())
}
