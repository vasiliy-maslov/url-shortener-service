package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"url-shortener/internal/adapters/storage/in_memory"
	"url-shortener/internal/core/domain"

	// Анонимный импорт драйвера.
	// Он нужен, чтобы зарегистрировать драйвер "pgx" в пакете database/sql.
	_ "github.com/jackc/pgx/v5/stdlib"
)

// PostgresRepository - это реализация порта URLRepository для PostgreSQL.
type PostgresRepository struct {
	db *sql.DB
}

// NewPostgresRepository создает новый экземпляр репозитория и подключается к БД.
func NewPostgresRepository(dsn string) (*PostgresRepository, error) {
	// DSN (Data Source Name) - это строка, содержащая все параметры для подключения.
	// Пример: "postgres://user:password@localhost:5432/shortener?sslmode=disable"

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Проверяем, что соединение действительно установлено.
	if err := db.Ping(); err != nil {
		db.Close() // Закрываем соединение в случае ошибки.
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &PostgresRepository{db: db}, nil
}

// Close закрывает соединение с базой данных.
// Это хороший тон - иметь метод для освобождения ресурсов.
func (r *PostgresRepository) Close() error {
	return r.db.Close()
}

// --- Методы интерфейса URLRepository (пока заглушки) ---

func (r *PostgresRepository) Save(ctx context.Context, url domain.URL) error {
	// Готовим SQL-запрос с плейсхолдерами ($1, $2, $3) для защиты от SQL-инъекций.
	query := "INSERT INTO urls (alias, original, created_at) VALUES ($1, $2, $3)"

	// Выполняем запрос. ExecContext предпочтительнее для запросов, не возвращающих строки.
	// Он также поддерживает отмену через context.
	_, err := r.db.ExecContext(ctx, query, url.Alias, url.Original, url.CreatedAt)
	if err != nil {
		// Здесь можно было бы проверить на конкретную ошибку (например, нарушение UNIQUE ключа),
		// но для простоты мы просто оборачиваем ошибку.
		return fmt.Errorf("failed to save url: %w", err)
	}

	return nil
}

func (r *PostgresRepository) FindByAlias(ctx context.Context, alias string) (*domain.URL, error) {
	// Готовим SQL-запрос для выбора одной строки.
	query := "SELECT alias, original, created_at FROM urls WHERE alias = $1"

	// Выполняем запрос с помощью QueryRowContext.
	// Этот метод идеально подходит, когда мы ожидаем получить не более одной строки.
	row := r.db.QueryRowContext(ctx, query, alias)

	var url domain.URL
	// Сканируем результат.
	// Важно передавать указатели на поля структуры, чтобы Scan мог записать в них данные.
	// Порядок полей в Scan должен точно соответствовать порядку колонок в SELECT.
	err := row.Scan(&url.Alias, &url.Original, &url.CreatedAt)
	if err != nil {
		// Проверяем на стандартную ошибку "нет строк".
		// Это позволяет нам вернуть кастомную, более понятную ошибку.
		if errors.Is(err, sql.ErrNoRows) {
			// Возвращаем ту же ошибку, что и в InMemoryRepository для консистентности.
			// В более сложных системах здесь могла бы быть ошибка, определенная в портах.
			return nil, in_memory.ErrNotFound
		}
		return nil, fmt.Errorf("failed to find url by alias: %w", err)
	}

	return &url, nil
}
