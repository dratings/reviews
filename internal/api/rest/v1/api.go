package v1

import (
	"encoding/json"
	"errors"
	"net/http"
	"reviews/internal/clients/roster"
	"reviews/internal/modules/moderation"
	"reviews/internal/modules/review"
)

type Handler struct {
	review     review.Service
	moderation moderation.Service
}

func New(review review.Service, moderation moderation.Service) *Handler {
	return &Handler{review: review, moderation: moderation}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/driver/{id}/review", h.CreateReview)
	mux.HandleFunc("POST /v1/driver/{id}/moderate", h.CreateModeration)
	mux.HandleFunc("GET /swagger", h.SwaggerUI)
	mux.HandleFunc("GET /swagger/openapi.yaml", h.SwaggerSpec)
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorResponse struct {
	Error errorBody `json:"error"`
}

func writeRosterError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, roster.ErrDriverNotFound):
		writeError(w, http.StatusNotFound, "driver_not_found", err.Error())
	case errors.Is(err, roster.ErrRosterUnavailable):
		writeError(w, http.StatusServiceUnavailable, "roster_unavailable", roster.ErrRosterUnavailable.Error())
	default:
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	err := json.NewEncoder(w).Encode(body)
	if err != nil {
		return
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorResponse{Error: errorBody{Code: code, Message: message}})
}
