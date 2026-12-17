package services

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"reviews/internal/clients/roster"
	"reviews/internal/kafka"
	"reviews/internal/models"
	"reviews/internal/storages"
)

const (
	minRating = 1
	maxRating = 5
)

var (
	ErrInvalidRating = errors.New("Оценка должна быть в промежутке от 1 до 5")
	ErrReviewExists  = errors.New("Отзыв уже оставлен")
	ErrDriverBlocked = errors.New("Водитель заблокирован")
)

type ReviewService interface {
	CreateReview(ctx context.Context, review models.Review) (*models.Review, error)
}

type reviewService struct {
	storage  storages.ReviewStorage
	roster   roster.Client
	producer *kafka.ReviewProducer
}

func NewReviewService(storage storages.ReviewStorage, roster roster.Client, producer *kafka.ReviewProducer) ReviewService {
	return &reviewService{storage: storage, roster: roster, producer: producer}
}

func (s *reviewService) CreateReview(ctx context.Context, review models.Review) (*models.Review, error) {
	if review.Rating < minRating || review.Rating > maxRating {
		return nil, ErrInvalidRating
	}

	driver, err := s.roster.GetDriver(ctx, review.DriverID)
	if err != nil {
		return nil, err
	}
	if driver.IsBlocked {
		return nil, ErrDriverBlocked
	}

	existedReview, err := s.storage.GetReview(ctx, review.DriverID, review.AuthorID, review.OrderID)
	if err != nil {
		return nil, err
	}
	if existedReview != nil {
		return nil, ErrReviewExists
	}

	review.ID = uuid.New()
	review.CreatedAt = time.Now().UTC()

	err = s.storage.CreateReview(ctx, review)
	if err != nil {
		return nil, err
	}

	err = s.producer.SendReview(ctx, kafka.ReviewEvent{
		ReviewID:  review.ID,
		DriverID:  review.DriverID,
		Rating:    review.Rating,
		CreatedAt: review.CreatedAt,
	})
	if err != nil {
		return nil, err
	}

	return &review, nil
}
