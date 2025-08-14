package cached_repo

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"url-shortener/internal/adapters/cache" // Нам нужна ошибка из нашего кэша
	"url-shortener/internal/core/domain"
	"url-shortener/internal/core/ports"
)

// CachingRepository - это декоратор, который добавляет кэширование
// к любой другой реализации URLRepository.
type CachingRepository struct {
	// "Оборачиваемый" репозиторий (например, PostgresRepository)
	next ports.URLRepository
	// Репозиторий кэша (например, RedisCache)
	cache ports.URLCache
	// Время жизни записи в кэше
	ttl    time.Duration
	logger *slog.Logger
}

// NewCachingRepository создает новый экземпляр декоратора.
func NewCachingRepository(next ports.URLRepository, cache ports.URLCache, ttl time.Duration, logger *slog.Logger) *CachingRepository {
	return &CachingRepository{
		next:   next,
		cache:  cache,
		ttl:    ttl,
		logger: logger,
	}
}

// Save просто делегирует вызов следующему репозиторию.
// Мы не кэшируем при записи, чтобы не усложнять логику инвалидации кэша.
func (r *CachingRepository) Save(ctx context.Context, url domain.URL) error {
	r.logger.Info("Bypassing cache for Save, calling next repository")
	return r.next.Save(ctx, url)
}

// FindByAlias реализует логику паттерна "Cache-Aside".
func (r *CachingRepository) FindByAlias(ctx context.Context, alias string) (*domain.URL, error) {
	// 1. Пытаемся получить данные из кэша
	r.logger.Info("Trying to get alias from cache", slog.String("alias", alias))
	cachedURL, err := r.cache.Get(ctx, alias)

	// 2. Анализируем ошибку от кэша
	if err == nil {
		// Cache Hit! Данные в кэше есть. Возвращаем их.
		r.logger.Info("Cache HIT for alias", slog.String("alias", alias))
		return cachedURL, nil
	}

	// Если ошибка - это НЕ "промах кэша", значит, с Redis что-то не так.
	// В этом случае мы просто логируем ошибку и идем дальше в основную БД.
	// Мы не хотим, чтобы падение Redis полностью ломало наше приложение.
	if !errors.Is(err, cache.ErrCacheMiss) {
		r.logger.Error("Redis error on Get. Falling back to main DB.", slog.Any("error", err))
	}

	r.logger.Info("Cache MISS for alias. Calling next repository.", slog.String("alias", alias))
	originalURL, err := r.next.FindByAlias(ctx, alias)
	if err != nil {
		// Если и основная БД вернула ошибку, то мы ничего не можем сделать.
		return nil, err
	}

	// 4. Сохраняем полученные данные в кэш на будущее.
	r.logger.Info("Setting cache for alias", slog.String("alias", alias))
	// Мы запускаем это в горутине, чтобы не замедлять основной ответ пользователю.
	// Ошибку кэширования просто логируем, но не возвращаем, т.к. основная операция удалась.
	go func() {
		if err := r.cache.Set(context.Background(), *originalURL, r.ttl); err != nil {
			r.logger.Info("Failed to set cache for alias",
				slog.String("alias", alias),
				slog.Any("error", err))
		}
	}()

	// 5. Возвращаем результат из основной БД.
	return originalURL, nil
}
