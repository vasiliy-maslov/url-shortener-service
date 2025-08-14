package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"url-shortener/internal/core/domain"
)

// Определяем специфичную для Redis ошибку
var ErrCacheMiss = errors.New("cache: key not found")

// RedisCache - это адаптер, реализующий порт URLCache для Redis.
type RedisCache struct {
	client *redis.Client
}

// NewRedisCache создает новый экземпляр адаптера.
func NewRedisCache(addr string) (*RedisCache, error) {
	// Создаем нового клиента Redis.
	client := redis.NewClient(&redis.Options{
		Addr: addr, // Адрес Redis, например, "localhost:6379"
	})

	// Проверяем соединение с помощью команды PING.
	if _, err := client.Ping(context.Background()).Result(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return &RedisCache{client: client}, nil
}

// Close закрывает соединение с Redis.
func (c *RedisCache) Close() error {
	return c.client.Close()
}

// Set реализует метод интерфейса ports.URLCache.
func (c *RedisCache) Set(ctx context.Context, url domain.URL, ttl time.Duration) error {
	// Redis не может хранить сложные структуры напрямую.
	// Самый простой способ - сериализовать структуру в JSON (строку).
	data, err := json.Marshal(url)
	if err != nil {
		return fmt.Errorf("failed to marshal url for cache: %w", err)
	}

	// Выполняем команду SET в Redis.
	// Ключом будет алиас, значением - JSON-строка, ttl - время жизни.
	if err := c.client.Set(ctx, url.Alias, data, ttl).Err(); err != nil {
		return fmt.Errorf("failed to set cache: %w", err)
	}
	return nil
}

// Get реализует метод интерфейса ports.URLCache.
func (c *RedisCache) Get(ctx context.Context, alias string) (*domain.URL, error) {
	// Выполняем команду GET.
	data, err := c.client.Get(ctx, alias).Result()
	if err != nil {
		// Проверяем на специфичную для Redis ошибку "ключ не найден".
		if errors.Is(err, redis.Nil) {
			return nil, ErrCacheMiss
		}
		return nil, fmt.Errorf("failed to get from cache: %w", err)
	}

	var url domain.URL
	// Десериализуем JSON-строку обратно в структуру.
	if err := json.Unmarshal([]byte(data), &url); err != nil {
		return nil, fmt.Errorf("failed to unmarshal url from cache: %w", err)
	}

	return &url, nil
}
