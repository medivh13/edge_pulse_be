package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"edge_pulse_be/internal/dto"
	"edge_pulse_be/internal/transport/http/response"
	"edge_pulse_be/internal/usecase"
)

type SimulationHandler struct {
	useCase usecase.SimulationUseCase
}

func NewSimulationHandler(useCase usecase.SimulationUseCase) *SimulationHandler {
	return &SimulationHandler{
		useCase: useCase,
	}
}

func (h *SimulationHandler) ListScenarios(w http.ResponseWriter, r *http.Request) {
	scenarios, err := h.useCase.ListScenarios(r.Context())
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, "Failed to list scenarios", "INTERNAL_ERROR", err.Error())
		return
	}

	response.WriteSuccess(w, http.StatusOK, "Simulation scenarios retrieved", scenarios)
}

func (h *SimulationHandler) StartSimulation(w http.ResponseWriter, r *http.Request) {
	var req dto.StartSimulationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteError(w, http.StatusBadRequest, "Invalid request body", "INVALID_JSON", err.Error())
		return
	}

	simulation, err := h.useCase.StartSimulation(r.Context(), req)
	if err != nil {
		if errors.Is(err, usecase.ErrInvalidSimulationRequest) {
			response.WriteError(w, http.StatusBadRequest, "Invalid simulation request", "VALIDATION_ERROR", err.Error())
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "Failed to start simulation", "INTERNAL_ERROR", err.Error())
		return
	}

	response.WriteSuccess(w, http.StatusCreated, "Simulation completed", simulation)
}

func (h *SimulationHandler) CompareSimulation(w http.ResponseWriter, r *http.Request) {
	var req dto.CompareSimulationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteError(w, http.StatusBadRequest, "Invalid request body", "INVALID_JSON", err.Error())
		return
	}

	comparison, err := h.useCase.CompareSimulation(r.Context(), req)
	if err != nil {
		if errors.Is(err, usecase.ErrInvalidSimulationRequest) {
			response.WriteError(w, http.StatusBadRequest, "Invalid simulation comparison request", "VALIDATION_ERROR", err.Error())
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "Failed to compare simulations", "INTERNAL_ERROR", err.Error())
		return
	}

	response.WriteSuccess(w, http.StatusOK, "Simulation comparison completed", comparison)
}

func (h *SimulationHandler) GetSimulation(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.WriteError(w, http.StatusBadRequest, "Simulation id is required", "VALIDATION_ERROR", "id path parameter cannot be empty")
		return
	}

	simulation, err := h.useCase.GetSimulation(r.Context(), id)
	if err != nil {
		if errors.Is(err, usecase.ErrSimulationNotFound) {
			response.WriteError(w, http.StatusNotFound, "Simulation not found", "SIMULATION_NOT_FOUND", "no simulation exists for the provided id")
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "Failed to get simulation", "INTERNAL_ERROR", err.Error())
		return
	}

	response.WriteSuccess(w, http.StatusOK, "Simulation retrieved", simulation)
}

func (h *SimulationHandler) GetSimulationTimeline(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.WriteError(w, http.StatusBadRequest, "Simulation id is required", "VALIDATION_ERROR", "id path parameter cannot be empty")
		return
	}

	timeline, err := h.useCase.GetSimulationTimeline(r.Context(), id)
	if err != nil {
		if errors.Is(err, usecase.ErrSimulationNotFound) {
			response.WriteError(w, http.StatusNotFound, "Simulation not found", "SIMULATION_NOT_FOUND", "no simulation exists for the provided id")
			return
		}

		response.WriteError(w, http.StatusInternalServerError, "Failed to get simulation timeline", "INTERNAL_ERROR", err.Error())
		return
	}

	response.WriteSuccess(w, http.StatusOK, "Simulation timeline retrieved", timeline)
}
