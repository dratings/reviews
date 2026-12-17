package app

import (
	"context"
	"fmt"
	"reviews/internal/clients/roster"
	"reviews/internal/kafka"
	"reviews/internal/services"
	"reviews/internal/storages"

	"github.com/jackc/pgx/v5/pgxpool"

	"reviews/config"
)

type Container interface {
	ReviewService() services.ReviewService
	ModerationService() services.ModerationService
	Close()
}

type container struct {
	db                *pgxpool.Pool
	rosterClient      roster.Client
	reviewProducer    *kafka.ReviewProducer
	reviewService     services.ReviewService
	moderationService services.ModerationService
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

	reviewStorage := storages.NewReviewStorage(db)
	moderationStorage := storages.NewModerationStorage(db)

	reviewService := services.NewReviewService(reviewStorage, rosterClient, reviewProducer)
	moderationService := services.NewModerationService(moderationStorage, rosterClient)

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

func (c *container) ReviewService() services.ReviewService {
	return c.reviewService
}

func (c *container) ModerationService() services.ModerationService {
	return c.moderationService
}

func (c *container) Close() {
	_ = c.reviewProducer.Close()
	_ = c.rosterClient.Close()
	c.db.Close()
}
