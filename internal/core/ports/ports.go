package ports

import (
	"context"
	"time"
	"url-shortener/internal/core/domain"
)

type URLService interface {
	Create(ctx context.Context, originalURL string) (*domain.URL, error)
	Get(ctx context.Context, alias string) (*domain.URL, error)
}

type URLRepository interface {
	Save(ctx context.Context, url domain.URL) error
	FindByAlias(ctx context.Context, alias string) (*domain.URL, error)
}

type URLCache interface {
	Set(ctx context.Context, url domain.URL, ttl time.Duration) error
	Get(ctx context.Context, alias string) (*domain.URL, error)
}

type ClickEvent struct {
	Alias     string    `json:"alias"`
	Timestamp time.Time `json:"timestamp"`
}

type AnalyticsPublisher interface {
	PublishClickEvent(ctx context.Context, event ClickEvent) error
}
