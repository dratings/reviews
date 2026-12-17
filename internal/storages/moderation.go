package storages

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"reviews/internal/models"
)

type ModerationStorage interface {
	CreateModeration(ctx context.Context, moderation models.Moderation) error
}

type moderationStorage struct {
	db *pgxpool.Pool
}

func NewModerationStorage(db *pgxpool.Pool) ModerationStorage {
	return &moderationStorage{db: db}
}

const moderationTable string = "moderation"

func (s *moderationStorage) CreateModeration(ctx context.Context, moderation models.Moderation) error {
	query, args, err := psql.
		Insert(moderationTable).
		SetMap(map[string]any{
			"id":           moderation.ID,
			"driver_id":    moderation.DriverID,
			"moderator_id": moderation.ModeratorID,
			"is_blocked":   moderation.IsBlocked,
			"reason":       moderation.Reason,
			"created_at":   moderation.CreatedAt,
		}).
		ToSql()
	if err != nil {
		return fmt.Errorf("ошибка при сборке запроса на создание модерации: %w", err)
	}

	if _, err := s.db.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("ошибка при сохранении модерации: %w", err)
	}

	return nil
}
