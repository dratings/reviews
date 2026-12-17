package v1

import (
	"encoding/json"
	"errors"
	"net/http"
	"reviews/internal/models"
	"reviews/internal/services"
	"time"

	"github.com/google/uuid"
)

type createModerationRequest struct {
	ModeratorID uuid.UUID `json:"moderator_id"`
	IsBlocked   *bool     `json:"is_blocked"`
	Reason      string    `json:"reason"`
}

type createModerationResponse struct {
	ModerationID uuid.UUID `json:"moderation_id"`
	DriverID     uuid.UUID `json:"driver_id"`
	IsBlocked    bool      `json:"is_blocked"`
	CreatedAt    time.Time `json:"created_at"`
}

func (h *Handler) CreateModeration(w http.ResponseWriter, r *http.Request) {
	driverID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "Некорректный идентификатор водителя")
		return
	}

	var req createModerationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "Некорректное тело запроса")
		return
	}
	if req.ModeratorID == uuid.Nil {
		writeError(w, http.StatusBadRequest, "validation_error", "Идентификатор модератора обязателен")
		return
	}
	if req.IsBlocked == nil {
		writeError(w, http.StatusBadRequest, "validation_error", "Поле is_blocked обязательно")
		return
	}

	createdModeration, err := h.moderation.CreateModeration(r.Context(), models.Moderation{
		DriverID:    driverID,
		ModeratorID: req.ModeratorID,
		IsBlocked:   *req.IsBlocked,
		Reason:      req.Reason,
	})

	switch {
	case errors.Is(err, services.ErrEmptyReason):
		writeError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	case writeRosterError(w, err):
		return
	case err != nil:
		writeError(w, http.StatusInternalServerError, "internal", "Внутренняя ошибка сервера")
		return
	}

	writeJSON(w, http.StatusCreated, createModerationResponse{
		ModerationID: createdModeration.ID,
		DriverID:     createdModeration.DriverID,
		IsBlocked:    createdModeration.IsBlocked,
		CreatedAt:    createdModeration.CreatedAt,
	})
}
