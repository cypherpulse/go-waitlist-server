package handlers

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

type HealthHandler struct {
	client *mongo.Client
	logger *slog.Logger
}

type healthResponse struct {
	Status string `json:"status"`
	DB     string `json:"db"`
}

func NewHealthHandler(client *mongo.Client, logger *slog.Logger) *HealthHandler {
	return &HealthHandler{client: client, logger: logger}
}

func (h *HealthHandler) Handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	status := "ok"
	dbStatus := "ok"
	if err := h.client.Ping(ctx, nil); err != nil {
		h.logger.Error("health check failed", slog.String("error", err.Error()))
		status = "degraded"
		dbStatus = "down"
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	writeJSON(w, healthResponse{Status: status, DB: dbStatus})
}
