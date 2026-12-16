package moderation

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"reviews/internal/clients/roster"
)

var (
	ErrEmptyReason = errors.New("Причина модерации обязательна")
)

type Service interface {
	CreateModeration(ctx context.Context, moderation Moderation) (*Moderation, error)
}

type service struct {
	storage Storage
	roster  roster.Client
}

func NewService(storage Storage, roster roster.Client) Service {
	return &service{storage: storage, roster: roster}
}

func (s *service) CreateModeration(ctx context.Context, moderation Moderation) (*Moderation, error) {
	if strings.TrimSpace(moderation.Reason) == "" {
		return nil, ErrEmptyReason
	}

	if moderation.IsBlocked {
		if _, err := s.roster.BlockDriver(ctx, moderation.DriverID); err != nil {
			return nil, err
		}
	} else {
		if _, err := s.roster.GetDriver(ctx, moderation.DriverID); err != nil {
			return nil, err
		}
	}

	moderation.ID = uuid.New()
	moderation.CreatedAt = time.Now().UTC()

	err := s.storage.CreateModeration(ctx, moderation)
	if err != nil {
		return nil, err
	}
	return &moderation, nil
}
