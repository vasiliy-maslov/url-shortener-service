package cached_repo

import (
	"context"
	"errors"
	"log"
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
	ttl time.Duration
}

// NewCachingRepository создает новый экземпляр декоратора.
func NewCachingRepository(next ports.URLRepository, cache ports.URLCache, ttl time.Duration) *CachingRepository {
	return &CachingRepository{
		next:  next,
		cache: cache,
		ttl:   ttl,
	}
}

// Save просто делегирует вызов следующему репозиторию.
// Мы не кэшируем при записи, чтобы не усложнять логику инвалидации кэша.
func (r *CachingRepository) Save(ctx context.Context, url domain.URL) error {
	log.Println("CachingRepo: Bypassing cache for Save, calling next repository")
	return r.next.Save(ctx, url)
}

// FindByAlias реализует логику паттерна "Cache-Aside".
func (r *CachingRepository) FindByAlias(ctx context.Context, alias string) (*domain.URL, error) {
	// 1. Пытаемся получить данные из кэша
	log.Printf("CachingRepo: Trying to get alias '%s' from cache", alias)
	cachedURL, err := r.cache.Get(ctx, alias)

	// 2. Анализируем ошибку от кэша
	if err == nil {
		// Cache Hit! Данные в кэше есть. Возвращаем их.
		log.Printf("CachingRepo: Cache HIT for alias '%s'", alias)
		return cachedURL, nil
	}

	// Если ошибка - это НЕ "промах кэша", значит, с Redis что-то не так.
	// В этом случае мы просто логируем ошибку и идем дальше в основную БД.
	// Мы не хотим, чтобы падение Redis полностью ломало наше приложение.
	if !errors.Is(err, cache.ErrCacheMiss) {
		log.Printf("CachingRepo: Redis error on Get: %v. Falling back to main DB.", err)
	}

	// 3. Cache Miss. Данных в кэше нет. Идем в основной репозиторий.
	log.Printf("CachingRepo: Cache MISS for alias '%s'. Calling next repository.", alias)
	originalURL, err := r.next.FindByAlias(ctx, alias)
	if err != nil {
		// Если и основная БД вернула ошибку, то мы ничего не можем сделать.
		return nil, err
	}

	// 4. Сохраняем полученные данные в кэш на будущее.
	log.Printf("CachingRepo: Setting cache for alias '%s'", alias)
	// Мы запускаем это в горутине, чтобы не замедлять основной ответ пользователю.
	// Ошибку кэширования просто логируем, но не возвращаем, т.к. основная операция удалась.
	go func() {
		if err := r.cache.Set(context.Background(), *originalURL, r.ttl); err != nil {
			log.Printf("CachingRepo: Failed to set cache for alias '%s': %v", alias, err)
		}
	}()

	// 5. Возвращаем результат из основной БД.
	return originalURL, nil
}
