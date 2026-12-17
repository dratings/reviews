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

type createReviewRequest struct {
	AuthorID uuid.UUID `json:"author_id"`
	OrderID  uuid.UUID `json:"order_id"`
	Rating   int16     `json:"rating"`
	Text     *string   `json:"text"`
}

type createReviewResponse struct {
	ReviewID  uuid.UUID `json:"review_id"`
	DriverID  uuid.UUID `json:"driver_id"`
	CreatedAt time.Time `json:"created_at"`
}

func (h *Handler) CreateReview(w http.ResponseWriter, r *http.Request) {
	driverID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "Некорректный идентификатор водителя")
		return
	}

	var req createReviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "Некорректное тело запроса")
		return
	}
	if req.AuthorID == uuid.Nil {
		writeError(w, http.StatusBadRequest, "validation_error", "Идентификатор автора обязателен")
		return
	}
	if req.OrderID == uuid.Nil {
		writeError(w, http.StatusBadRequest, "validation_error", "Идентификатор заказа обязателен")
		return
	}

	createdReview, err := h.review.CreateReview(r.Context(), models.Review{
		DriverID: driverID,
		AuthorID: req.AuthorID,
		OrderID:  req.OrderID,
		Rating:   req.Rating,
		Text:     req.Text,
	})

	switch {
	case errors.Is(err, services.ErrInvalidRating):
		writeError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	case errors.Is(err, services.ErrReviewExists):
		writeError(w, http.StatusConflict, "review_exists", err.Error())
		return
	case errors.Is(err, services.ErrDriverBlocked):
		writeError(w, http.StatusConflict, "driver_blocked", err.Error())
		return
	case writeRosterError(w, err):
		return
	case err != nil:
		writeError(w, http.StatusInternalServerError, "internal", "Внутренняя ошибка сервера")
		return
	}

	writeJSON(w, http.StatusCreated, createReviewResponse{
		ReviewID:  createdReview.ID,
		DriverID:  createdReview.DriverID,
		CreatedAt: createdReview.CreatedAt,
	})
}
