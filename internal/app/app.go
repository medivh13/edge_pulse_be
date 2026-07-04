package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"edge_pulse_be/internal/config"
	memoryrepo "edge_pulse_be/internal/infrastructure/repository/memory"
	simulationengine "edge_pulse_be/internal/simulation/engine"
	httpHandler "edge_pulse_be/internal/transport/http/handler"
	httpRouter "edge_pulse_be/internal/transport/http/router"
	httpServer "edge_pulse_be/internal/transport/http/server"
	"edge_pulse_be/internal/usecase"
)

type App struct {
	cfg    *config.Config
	server *http.Server
}

func New(cfg *config.Config) (*App, error) {
	simulationRepo := memoryrepo.NewSimulationRepository()
	simulationEngine := simulationengine.NewEngine()
	simulationUseCase := usecase.NewSimulationUseCase(simulationRepo, simulationEngine)

	healthHandler := httpHandler.NewHealthHandler()
	simulationHandler := httpHandler.NewSimulationHandler(simulationUseCase)

	router := httpRouter.New(httpRouter.Dependencies{
		HealthHandler:     healthHandler,
		SimulationHandler: simulationHandler,
	})

	server := httpServer.New(cfg, router)

	return &App{
		cfg:    cfg,
		server: server,
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	errCh := make(chan error, 1)

	go func() {
		log.Printf("EdgePulse API running on port %s", a.cfg.Port)
		if err := a.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case <-ctx.Done():
		log.Println("shutdown signal received")
		log.Println("shutting down EdgePulse API gracefully")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := a.server.Shutdown(shutdownCtx); err != nil {
			log.Printf("failed to shutdown server gracefully: %v", err)
			return fmt.Errorf("failed to shutdown server gracefully: %w", err)
		}

		if err := <-errCh; err != nil {
			return err
		}

		log.Println("server shutdown completed gracefully")
		return nil
	case err := <-errCh:
		return err
	}
}
