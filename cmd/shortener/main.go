package main

import (
	"log"
	"net" // Пакет для работы с сетью (net.Listen)
	"net/http"
	"os"
	"time"
	"url-shortener/internal/adapters/broker"
	"url-shortener/internal/adapters/cache"
	grpcadapter "url-shortener/internal/adapters/grpc" // Наш gRPC адаптер
	httpadapter "url-shortener/internal/adapters/http"
	"url-shortener/internal/adapters/storage/cached_repo"
	"url-shortener/internal/adapters/storage/postgres"
	"url-shortener/internal/core/services"
	shortener_v1 "url-shortener/internal/gen/shortener/v1" // Сгенерированный код

	"google.golang.org/grpc" // Пакет gRPC
)

func main() {
	// =========== СБОРКА ПРИЛОЖЕНИЯ (Dependency Injection) ===========

	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" {
		log.Fatal("POSTGRES_DSN environment variable is not set")
	}

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		log.Fatal("REDIS_ADDR environment variable is not set")
	}

	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		log.Fatal("NATS_URL environment variable is not set")
	}

	postgresRepo, err := postgres.NewPostgresRepository(dsn)
	if err != nil {
		log.Fatalf("Failed to initialize postgres repository: %v", err)
	}
	defer postgresRepo.Close()

	redisCache, err := cache.NewRedisCache(redisAddr)
	if err != nil {
		log.Fatalf("Failed to initialize redis cache: %v", err)
	}
	defer redisCache.Close()

	cachingRepo := cached_repo.NewCachingRepository(postgresRepo, redisCache, 5*time.Minute) // Кэш на 5 минут

	publisher, err := broker.NewNatsPublisher(natsURL)
	if err != nil {
		log.Fatalf("Failed to initialize nats broker: %v", err)
	}
	defer publisher.Close()

	service := services.NewURLService(cachingRepo)
	handler := httpadapter.NewURLHandler(service, publisher) // Создаем хендлер
	// --- Инициализация gRPC-адаптера ---
	grpcServer := grpcadapter.NewGrpcServer(service)

	// =========== НАСТРОЙКА HTTP-СЕРВЕРА ===========

	go func() {
		// Создаем TCP-слушатель на порту 8081
		lis, err := net.Listen("tcp", ":8081")
		if err != nil {
			log.Fatalf("Failed to listen for gRPC: %v", err)
		}

		// Создаем новый gRPC-сервер.
		s := grpc.NewServer()

		// Регистрируем наш адаптер как реализацию сервиса.
		shortener_v1.RegisterURLShortenerServer(s, grpcServer)

		log.Println("Starting gRPC server on :8081")
		// Запускаем gRPC-сервер на нашем слушателе.
		// Это блокирующая операция.
		if err := s.Serve(lis); err != nil {
			log.Fatalf("Failed to serve gRPC: %v", err)
		}
	}()

	// Создаем новый роутер (mux).
	// Использование http.NewServeMux() вместо http.DefaultServeMux - хорошая практика.
	mux := http.NewServeMux()

	// Регистрируем наши обработчики.
	mux.HandleFunc("POST /create", handler.CreateShortURL)
	mux.HandleFunc("GET /redirect/{alias}", handler.Redirect) // Go 1.22+
	// Для старых версий Go: mux.HandleFunc("/redirect/", handler.Redirect)

	log.Println("Starting server on :8080")

	// Запускаем сервер.
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
