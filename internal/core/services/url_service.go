package services

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"io"
	"time"
	"url-shortener/internal/core/domain"
	"url-shortener/internal/core/ports"
)

type urlService struct {
	repo ports.URLRepository
}

func NewURLService(repo ports.URLRepository) *urlService {
	return &urlService{
		repo: repo,
	}
}

func (s *urlService) Create(ctx context.Context, originalURL string) (*domain.URL, error) {
	alias, err := s.generateAlias(8)
	if err != nil {
		return nil, err
	}

	url := domain.URL{
		Alias:     alias,
		Original:  originalURL,
		CreatedAt: time.Now().UTC(),
	}

	if err := s.repo.Save(ctx, url); err != nil {
		return nil, err
	}

	return &url, nil
}

func (s *urlService) Get(ctx context.Context, alias string) (*domain.URL, error) {
	return s.repo.FindByAlias(ctx, alias)
}

func (s *urlService) generateAlias(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := io.ReadFull(rand.Reader, bytes); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}
