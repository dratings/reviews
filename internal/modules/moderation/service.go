package moderation

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrEmptyReason = errors.New("Причина модерации обязательна")
)

type Service interface {
	CreateModeration(ctx context.Context, moderation Moderation) (*Moderation, error)
}

type service struct {
	storage Storage
}

func NewService(storage Storage) Service {
	return &service{storage: storage}
}

func (s *service) CreateModeration(ctx context.Context, moderation Moderation) (*Moderation, error) {
	if strings.TrimSpace(moderation.Reason) == "" {
		return nil, ErrEmptyReason
	}

	moderation.ID = uuid.New()
	moderation.CreatedAt = time.Now().UTC()

	err := s.storage.CreateModeration(ctx, moderation)
	if err != nil {
		return nil, err
	}
	return &moderation, nil
}
