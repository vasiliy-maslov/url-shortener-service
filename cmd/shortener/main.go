package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"url-shortener/internal/adapters/broker"
	"url-shortener/internal/adapters/cache"
	grpcadapter "url-shortener/internal/adapters/grpc"
	httpadapter "url-shortener/internal/adapters/http"
	"url-shortener/internal/adapters/storage/cached_repo"
	"url-shortener/internal/adapters/storage/postgres"
	"url-shortener/internal/core/services"
	shortener_v1 "url-shortener/internal/gen/shortener/v1"

	"google.golang.org/grpc"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	slog.SetDefault(logger)

	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" {
		slog.Error("POSTGRES_DSN environment variable is not set")
		os.Exit(1)
	}

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		slog.Error("REDIS_ADDR environment variable is not set")
		os.Exit(1)
	}

	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		slog.Error("NATS_URL environment variable is not set")
		os.Exit(1)
	}

	httpAddr := os.Getenv("HTTP_ADDR")
	if httpAddr == "" {
		httpAddr = ":8080"
	}

	grpcAddr := os.Getenv("GRPC_ADDR")
	if grpcAddr == "" {
		grpcAddr = ":8081"
	}

	postgresRepo, err := postgres.NewPostgresRepository(dsn)
	if err != nil {
		slog.Error("Failed to initialize postgres repository", slog.Any("error", err))
		os.Exit(1)
	}
	defer postgresRepo.Close()

	redisCache, err := cache.NewRedisCache(redisAddr)
	if err != nil {
		slog.Error("Failed to initialize redis cache", slog.Any("error", err))
		os.Exit(1)
	}
	defer redisCache.Close()

	cachingRepoLogger := logger.With(slog.String("component", "caching_repo"))
	cachingRepo := cached_repo.NewCachingRepository(postgresRepo, redisCache, 5*time.Minute, cachingRepoLogger)

	natsLogger := logger.With(slog.String("component", "nats"))
	publisher, err := broker.NewNatsPublisher(natsURL, natsLogger)
	if err != nil {
		slog.Error("Failed to initialize nats broker", slog.Any("error", err))
	}
	defer publisher.Close()

	service := services.NewURLService(cachingRepo)

	httpHandlerLogger := logger.With(slog.String("component", "http_handler"))
	handler := httpadapter.NewURLHandler(service, publisher, httpHandlerLogger)

	// --- Создаем адаптер для gRPC ---
	grpcAdapter := grpcadapter.NewGrpcServer(service)

	// --- Создаем экземпляр gRPC сервера ---
	// Мы создаем его здесь, чтобы он был виден в main.
	grpcSrv := grpc.NewServer()

	// Регистрируем наш адаптер на этом сервере.
	shortener_v1.RegisterURLShortenerServer(grpcSrv, grpcAdapter)

	// --- Создаем HTTP сервер ---
	mux := http.NewServeMux()
	mux.HandleFunc("POST /create", handler.CreateShortURL)
	mux.HandleFunc("GET /redirect/{alias}", handler.Redirect)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	httpServer := &http.Server{
		Addr:    httpAddr,
		Handler: mux,
	}

	// --- Запускаем серверы в горутинах ---
	go func() {
		lis, err := net.Listen("tcp", grpcAddr)
		if err != nil {
			slog.Error("Failed to listen for gRPC", slog.Any("error", err))
			os.Exit(1)
		}
		slog.Info("Starting gRPC server", slog.String("addr", grpcAddr))
		if err := grpcSrv.Serve(lis); err != nil {
			slog.Error("gRPC server stopped with error", slog.Any("error", err))
		}
	}()

	go func() {
		slog.Info("Starting HTTP server", slog.String("addr", httpAddr))
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("HTTP server stopped with error", slog.Any("error", err))
			os.Exit(1)
		}
	}()

	// --- Логика Graceful Shutdown ---
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	<-ctx.Done() // Ждем сигнала

	slog.Info("Shutdown signal received, starting graceful shutdown")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	grpcSrv.GracefulStop()
	slog.Info("gRPC server stopped")

	// Останавливаем HTTP сервер
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		slog.Error("HTTP server shutdown failed", slog.Any("error", err))
	} else {
		slog.Info("HTTP server stopped gracefully")
	}

	slog.Info("Application shut down complete")
}
