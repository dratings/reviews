package v1

import (
	"context"
	"math"

	"google.golang.org/protobuf/types/known/timestamppb"

	"reviews/internal/models"
	"reviews/internal/services"
	reviewsv1 "reviews/pkg/api/reviews/v1"
)

func (h *Handler) CreateReview(ctx context.Context, req *reviewsv1.CreateReviewRequest) (*reviewsv1.CreateReviewResponse, error) {
	driverID, err := parseID(req.GetDriverId(), "водителя")
	if err != nil {
		return nil, err
	}
	authorID, err := parseID(req.GetAuthorId(), "автора")
	if err != nil {
		return nil, err
	}
	orderID, err := parseID(req.GetOrderId(), "заказа")
	if err != nil {
		return nil, err
	}
	if req.GetRating() < math.MinInt16 || req.GetRating() > math.MaxInt16 {
		return nil, toStatus(services.ErrInvalidRating)
	}

	review, err := h.review.CreateReview(ctx, models.Review{
		DriverID: driverID,
		AuthorID: authorID,
		OrderID:  orderID,
		Rating:   int16(req.GetRating()),
		Text:     req.Text,
	})
	if err != nil {
		return nil, toStatus(err)
	}

	return &reviewsv1.CreateReviewResponse{
		ReviewId:  review.ID.String(),
		DriverId:  review.DriverID.String(),
		CreatedAt: timestamppb.New(review.CreatedAt),
	}, nil
}
