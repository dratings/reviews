package moderation

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage interface {
	CreateModeration(ctx context.Context, moderation Moderation) error
}

type storage struct {
	db *pgxpool.Pool
}

func NewStorage(db *pgxpool.Pool) Storage {
	return &storage{db: db}
}

const moderationTable string = "moderation"

var psql = sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

func (s *storage) CreateModeration(ctx context.Context, moderation Moderation) error {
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
