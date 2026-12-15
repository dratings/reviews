package app

import (
	"context"
	"fmt"
	"reviews/internal/modules/review"

	"github.com/jackc/pgx/v5/pgxpool"

	"reviews/config"
)

type Container interface {
	ReviewService() review.Service
	Close()
}

type container struct {
	db            *pgxpool.Pool
	reviewService review.Service
}

func NewContainer(ctx context.Context, cfg config.Config) (Container, error) {
	db, err := dbConnect(ctx, cfg)
	if err != nil {
		return nil, err
	}

	reviewStorage := review.NewStorage(db)

	reviewService := review.NewService(reviewStorage)

	return &container{
		db:            db,
		reviewService: reviewService,
	}, nil
}

func dbConnect(ctx context.Context, cfg config.Config) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, cfg.DbURI())
	if err != nil {
		return nil, fmt.Errorf("ошибка при подключении к базе данных: %v", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("база данных недоступна: %v", err)
	}

	return pool, nil
}

func (c *container) ReviewService() review.Service {
	return c.reviewService
}

func (c *container) Close() {
	c.db.Close()
}
