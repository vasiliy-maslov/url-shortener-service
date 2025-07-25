package in_memory

import (
	"context"
	"errors"
	"sync"
	"url-shortener/internal/core/domain"
)

// Определяем ошибки, специфичные для этого репозитория.
var (
	ErrNotFound    = errors.New("url not found")
	ErrAliasExists = errors.New("alias already exists")
)

// InMemoryRepository - это реализация порта URLRepository,
// которая хранит данные в памяти.
type InMemoryRepository struct {
	// sync.RWMutex нужен для защиты мапы от конкурентного доступа.
	mu   sync.RWMutex
	urls map[string]domain.URL
}

// NewInMemoryRepository создает новый экземпляр репозитория.
func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		urls: make(map[string]domain.URL),
	}
}

// Save реализует метод интерфейса ports.URLRepository.
func (r *InMemoryRepository) Save(ctx context.Context, url domain.URL) error {
	// Блокируем мьютекс для записи.
	// Другие операции записи или чтения будут ждать, пока мы не закончим.
	r.mu.Lock()
	defer r.mu.Unlock()

	// Проверяем, не существует ли уже такой алиас.
	if _, ok := r.urls[url.Alias]; ok {
		return ErrAliasExists
	}

	r.urls[url.Alias] = url
	return nil
}

// FindByAlias реализует метод интерфейса ports.URLRepository.
func (r *InMemoryRepository) FindByAlias(ctx context.Context, alias string) (*domain.URL, error) {
	// Блокируем мьютекс только для чтения.
	// Это позволяет множеству горутин читать данные одновременно,
	// но блокирует запись на время чтения.
	r.mu.RLock()
	defer r.mu.RUnlock()

	url, ok := r.urls[alias]
	if !ok {
		return nil, ErrNotFound
	}

	return &url, nil
}
