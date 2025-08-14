package grpc

import (
	"context"

	"url-shortener/internal/core/ports"
	// Импортируем наш сгенерированный пакет
	shortener_v1 "url-shortener/internal/gen/shortener/v1"
)

// GrpcServer - это наш gRPC адаптер.
type GrpcServer struct {
	// Обязательно для прямой совместимости.
	shortener_v1.UnimplementedURLShortenerServer

	// Он зависит от ИНТЕРФЕЙСА сервиса ядра.
	service ports.URLService
}

// NewGrpcServer создает новый экземпляр gRPC-сервера.
func NewGrpcServer(service ports.URLService) *GrpcServer {
	return &GrpcServer{
		service: service,
	}
}

// Create реализует метод из сгенерированного gRPC интерфейса.
func (s *GrpcServer) Create(ctx context.Context, req *shortener_v1.CreateRequest) (*shortener_v1.CreateResponse, error) {
	// Вызываем метод нашего ядра.
	// Обрати внимание, как мы преобразуем типы:
	// из gRPC-запроса -> в параметры для сервиса
	createdURL, err := s.service.Create(ctx, req.GetOriginalUrl())
	if err != nil {
		// TODO: Преобразовывать ошибки нашего домена в gRPC-ошибки.
		return nil, err
	}

	// Преобразуем результат из доменной модели -> в gRPC-ответ.
	return &shortener_v1.CreateResponse{
		Alias:       createdURL.Alias,
		OriginalUrl: createdURL.Original,
	}, nil
}

// Get реализует метод из сгенерированного gRPC интерфейса.
func (s *GrpcServer) Get(ctx context.Context, req *shortener_v1.GetRequest) (*shortener_v1.GetResponse, error) {
	// Вызываем метод ядра.
	url, err := s.service.Get(ctx, req.GetAlias())
	if err != nil {
		// TODO: Преобразовывать ошибки нашего домена в gRPC-ошибки.
		return nil, err
	}

	return &shortener_v1.GetResponse{
		OriginalUrl: url.Original,
	}, nil
}
