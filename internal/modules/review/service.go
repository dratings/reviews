package review

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"reviews/internal/clients/roster"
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

type Service interface {
	CreateReview(ctx context.Context, review Review) (*Review, error)
}

type service struct {
	storage Storage
	roster  roster.Client
}

func NewService(storage Storage, roster roster.Client) Service {
	return &service{storage: storage, roster: roster}
}

func (s *service) CreateReview(ctx context.Context, review Review) (*Review, error) {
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
	return &review, nil
}
