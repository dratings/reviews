package app

import (
	"context"
	"fmt"
	"reviews/internal/clients/roster"
	"reviews/internal/kafka"
	"reviews/internal/modules/moderation"
	"reviews/internal/modules/review"

	"github.com/jackc/pgx/v5/pgxpool"

	"reviews/config"
)

type Container interface {
	ReviewService() review.Service
	ModerationService() moderation.Service
	Close()
}

type container struct {
	db                *pgxpool.Pool
	rosterClient      roster.Client
	reviewProducer    *kafka.ReviewProducer
	reviewService     review.Service
	moderationService moderation.Service
}

func NewContainer(ctx context.Context, cfg config.Config) (Container, error) {
	db, err := dbConnect(ctx, cfg)
	if err != nil {
		return nil, err
	}

	rosterClient, err := roster.NewClient(cfg.RosterAddress())
	if err != nil {
		db.Close()
		return nil, err
	}

	reviewProducer := kafka.NewReviewProducer(cfg.KafkaBrokers())

	reviewStorage := review.NewStorage(db)
	moderationStorage := moderation.NewStorage(db)

	reviewService := review.NewService(reviewStorage, rosterClient, reviewProducer)
	moderationService := moderation.NewService(moderationStorage, rosterClient)

	return &container{
		db:                db,
		rosterClient:      rosterClient,
		reviewProducer:    reviewProducer,
		reviewService:     reviewService,
		moderationService: moderationService,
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

func (c *container) ModerationService() moderation.Service {
	return c.moderationService
}

func (c *container) Close() {
	_ = c.reviewProducer.Close()
	_ = c.rosterClient.Close()
	c.db.Close()
}
