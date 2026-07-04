package handler

import (
	"net/http"

	"edge_pulse_be/internal/dto"
	"edge_pulse_be/internal/transport/http/response"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	response.WriteSuccess(w, http.StatusOK, "EdgePulse API is running", dto.HealthResponse{
		Service: "edge_pulse_be",
		Status:  "healthy",
		Version: "0.1.0",
	})
}

func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	response.WriteSuccess(w, http.StatusOK, "EdgePulse API is ready", dto.HealthResponse{
		Service: "edge_pulse_be",
		Status:  "ready",
	})
}
