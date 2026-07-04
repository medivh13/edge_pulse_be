package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"edge_pulse_be/internal/transport/http/handler"
	"edge_pulse_be/internal/transport/http/middleware"
	"edge_pulse_be/internal/transport/http/response"
)

type Dependencies struct {
	HealthHandler     *handler.HealthHandler
	SimulationHandler *handler.SimulationHandler
}

func New(deps Dependencies) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestLogger)
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		response.WriteError(w, http.StatusNotFound, "Route not found", "ROUTE_NOT_FOUND", "the requested route does not exist")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		response.WriteError(w, http.StatusMethodNotAllowed, "Method not allowed", "METHOD_NOT_ALLOWED", "the requested method is not allowed for this route")
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", deps.HealthHandler.Health)
		r.Get("/ready", deps.HealthHandler.Ready)
		r.Get("/scenarios", deps.SimulationHandler.ListScenarios)
		r.Post("/simulations", deps.SimulationHandler.StartSimulation)
		r.Post("/simulations/compare", deps.SimulationHandler.CompareSimulation)
		r.Get("/simulations/{id}/timeline", deps.SimulationHandler.GetSimulationTimeline)
		r.Get("/simulations/{id}", deps.SimulationHandler.GetSimulation)
	})

	return r
}
