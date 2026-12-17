package v1

import (
	"context"
	"errors"
	"log"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"reviews/internal/clients/roster"
	"reviews/internal/services"
	reviewsv1 "reviews/pkg/api/reviews/v1"
)

type Handler struct {
	reviewsv1.UnimplementedReviewsServiceServer
	review     services.ReviewService
	moderation services.ModerationService
}

func New(review services.ReviewService, moderation services.ModerationService) *Handler {
	return &Handler{review: review, moderation: moderation}
}

func (h *Handler) Register(s *grpc.Server) {
	reviewsv1.RegisterReviewsServiceServer(s, h)
}

func parseID(value, field string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, status.Errorf(codes.InvalidArgument, "Некорректный идентификатор %s", field)
	}
	return id, nil
}

func toStatus(err error) error {
	switch {
	case errors.Is(err, services.ErrEmptyReason), errors.Is(err, services.ErrInvalidRating):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, services.ErrReviewExists):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, services.ErrDriverBlocked):
		return status.Error(codes.Aborted, err.Error())
	case errors.Is(err, roster.ErrDriverNotFound):
		return status.Error(codes.NotFound, roster.ErrDriverNotFound.Error())
	case errors.Is(err, roster.ErrRosterUnavailable):
		return status.Error(codes.Unavailable, roster.ErrRosterUnavailable.Error())
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(err).Err()
	default:
		log.Printf("ошибка сервиса отзывов: %v", err)
		return status.Error(codes.Internal, "Внутренняя ошибка сервера")
	}
}
