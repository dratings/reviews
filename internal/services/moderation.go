package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"reviews/internal/clients/roster"
	"reviews/internal/models"
	"reviews/internal/storages"
)

var (
	ErrEmptyReason = errors.New("Причина модерации обязательна")
)

type ModerationService interface {
	CreateModeration(ctx context.Context, moderation models.Moderation) (*models.Moderation, error)
}

type moderationService struct {
	storage storages.ModerationStorage
	roster  roster.Client
}

func NewModerationService(storage storages.ModerationStorage, roster roster.Client) ModerationService {
	return &moderationService{storage: storage, roster: roster}
}

func (s *moderationService) CreateModeration(ctx context.Context, moderation models.Moderation) (*models.Moderation, error) {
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
