package v1

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"reviews/internal/models"
	reviewsv1 "reviews/pkg/api/reviews/v1"
)

func (h *Handler) CreateModeration(ctx context.Context, req *reviewsv1.CreateModerationRequest) (*reviewsv1.CreateModerationResponse, error) {
	driverID, err := parseID(req.GetDriverId(), "водителя")
	if err != nil {
		return nil, err
	}
	moderatorID, err := parseID(req.GetModeratorId(), "модератора")
	if err != nil {
		return nil, err
	}
	if req.IsBlocked == nil {
		return nil, status.Error(codes.InvalidArgument, "Поле is_blocked обязательно")
	}

	moderation, err := h.moderation.CreateModeration(ctx, models.Moderation{
		DriverID:    driverID,
		ModeratorID: moderatorID,
		IsBlocked:   req.GetIsBlocked(),
		Reason:      req.GetReason(),
	})
	if err != nil {
		return nil, toStatus(err)
	}

	return &reviewsv1.CreateModerationResponse{
		ModerationId: moderation.ID.String(),
		DriverId:     moderation.DriverID.String(),
		IsBlocked:    moderation.IsBlocked,
		CreatedAt:    timestamppb.New(moderation.CreatedAt),
	}, nil
}
