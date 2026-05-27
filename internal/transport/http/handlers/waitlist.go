package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"waitlistbackend/internal/service"
)

type WaitlistHandler struct {
	svc    *service.WaitlistService
	logger *slog.Logger
}

type waitlistRequest struct {
	Email       string `json:"email"`
	UseCase     string `json:"useCase"`
	Frustration string `json:"frustration"`
	ExtraInfo   string `json:"extraInfo"`
	Source      string `json:"source"`
}

func NewWaitlistHandler(svc *service.WaitlistService, logger *slog.Logger) *WaitlistHandler {
	return &WaitlistHandler{svc: svc, logger: logger}
}

func (h *WaitlistHandler) Handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req waitlistRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		var maxErr *http.MaxBytesError
		switch {
		case errors.As(err, &maxErr):
			writeError(w, http.StatusRequestEntityTooLarge, "Request too large")
		case errors.Is(err, io.EOF):
			writeError(w, http.StatusBadRequest, "Invalid JSON")
		default:
			writeError(w, http.StatusBadRequest, "Invalid JSON")
		}
		return
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		writeError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	res, err := h.svc.AddToWaitlist(r.Context(), service.WaitlistInput{
		Email:       req.Email,
		UseCase:     req.UseCase,
		Frustration: req.Frustration,
		ExtraInfo:   req.ExtraInfo,
		Source:      req.Source,
	})
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidEmail):
			writeError(w, http.StatusBadRequest, "Invalid email")
		case errors.Is(err, service.ErrMissingFields):
			writeError(w, http.StatusBadRequest, "Missing required fields")
		case errors.Is(err, service.ErrDuplicateEmail):
			writeError(w, http.StatusConflict, "Email already added")
		case errors.Is(err, context.DeadlineExceeded):
			writeError(w, http.StatusRequestTimeout, "Request timed out")
		default:
			h.logger.Error("waitlist add failed", slog.String("error", err.Error()))
			writeError(w, http.StatusInternalServerError, "Internal error")
		}
		return
	}

	writeJSON(w, response{Status: "ok", Message: res})
}
