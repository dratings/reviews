package review

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

const (
	minRating = 1
	maxRating = 5
)

var (
	ErrInvalidRating = errors.New("Оценка должна быть в промежутке от 1 до 5")
	ErrReviewExists  = errors.New("Отзыв уже оставлен")
)

type Service interface {
	CreateReview(ctx context.Context, review Review) (*Review, error)
}

type service struct {
	storage Storage
}

func NewService(storage Storage) Service {
	return &service{storage: storage}
}

func (s *service) CreateReview(ctx context.Context, review Review) (*Review, error) {
	if review.Rating < minRating || review.Rating > maxRating {
		return nil, ErrInvalidRating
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
	return &review, nil
}
