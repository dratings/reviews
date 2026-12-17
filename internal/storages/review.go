package storages

import (
	"context"
	"errors"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"reviews/internal/models"
)

type ReviewStorage interface {
	CreateReview(ctx context.Context, review models.Review) error
	GetReview(ctx context.Context, driverId uuid.UUID, authorId uuid.UUID, orderID uuid.UUID) (*models.Review, error)
}

type reviewStorage struct {
	db *pgxpool.Pool
}

func NewReviewStorage(db *pgxpool.Pool) ReviewStorage {
	return &reviewStorage{db: db}
}

const reviewTable string = "review"

var psql = sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

func (s *reviewStorage) CreateReview(ctx context.Context, review models.Review) error {
	query, args, err := psql.
		Insert(reviewTable).
		SetMap(map[string]any{
			"id":         review.ID,
			"driver_id":  review.DriverID,
			"author_id":  review.AuthorID,
			"order_id":   review.OrderID,
			"rating":     review.Rating,
			"text":       review.Text,
			"created_at": review.CreatedAt,
		}).
		ToSql()
	if err != nil {
		return fmt.Errorf("ошибка при сборке запроса на создание отзыва: %w", err)
	}

	if _, err := s.db.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("ошибка при сохранении отзыва: %w", err)
	}

	return nil
}

func (s *reviewStorage) GetReview(ctx context.Context, driverId uuid.UUID, authorId uuid.UUID, orderId uuid.UUID) (*models.Review, error) {
	query, args, err := psql.
		Select(
			"id", "driver_id", "author_id", "order_id", "rating", "text",
			"created_at",
		).
		From(reviewTable).
		Where(sq.Eq{"driver_id": driverId, "author_id": authorId, "order_id": orderId}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("ошибка при сборке запроса на получение отзыва: %w", err)
	}

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("ошибка при получении отзыва: %w", err)
	}

	review, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Review])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ошибка при чтении отзыва: %w", err)
	}

	return &review, nil
}
