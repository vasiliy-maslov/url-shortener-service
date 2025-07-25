package http

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"
	"url-shortener/internal/adapters/storage/in_memory" // Нам нужны ошибки этого пакета
	"url-shortener/internal/core/ports"
)

// URLHandler - это наш HTTP адаптер.
type URLHandler struct {
	// Он зависит от ИНТЕРФЕЙСА сервиса, а не от конкретной реализации.
	service   ports.URLService
	publisher ports.AnalyticsPublisher
}

// NewURLHandler - конструктор для хендлера.
func NewURLHandler(service ports.URLService, publisher ports.AnalyticsPublisher) *URLHandler {
	return &URLHandler{
		service:   service,
		publisher: publisher,
	}
}

// CreateShortURL - метод для обработки POST-запросов на создание короткой ссылки.
func (h *URLHandler) CreateShortURL(w http.ResponseWriter, r *http.Request) {
	log.Printf("Received request on CreateShortURL: Method=%s, Path=%s", r.Method, r.URL.Path)

	// Определяем структуру для декодирования входящего JSON.
	var requestBody struct {
		URL string `json:"url"`
	}

	// Декодируем тело запроса в нашу структуру.
	if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Вызываем метод ядра для создания URL.
	url, err := h.service.Create(r.Context(), requestBody.URL)
	if err != nil {
		// Здесь мы могли бы проверять конкретные типы ошибок, но пока просто вернем 500.
		http.Error(w, "Failed to create short URL", http.StatusInternalServerError)
		return
	}

	// Отправляем успешный ответ.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(url) // Кодируем созданный объект URL в JSON
}

// Redirect - метод для обработки GET-запросов и редиректа на оригинальный URL.
func (h *URLHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	// Получаем алиас из пути запроса.
	alias := r.PathValue("alias")
	log.Printf("Extracted alias: '%s'", alias)

	// Вызываем метод ядра для получения URL.
	url, err := h.service.Get(r.Context(), alias)
	if err != nil {
		// Здесь важно обработать ошибку "не найдено" по-особому.
		if errors.Is(err, in_memory.ErrNotFound) {
			http.Error(w, "URL not found", http.StatusNotFound)
		} else {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	go func() {
		event := ports.ClickEvent{
			Alias:     alias,
			Timestamp: time.Now().UTC(),
		}

		if err := h.publisher.PublishClickEvent(context.Background(), event); err != nil {
			log.Printf("ERROR: Failed to publish click event: %v", err)
		}
	}()

	// Выполняем редирект.
	http.Redirect(w, r, url.Original, http.StatusFound)
}
