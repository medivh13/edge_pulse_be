package memory

import (
	"context"
	"errors"
	"sync"

	"edge_pulse_be/internal/domain/entity"
	"edge_pulse_be/internal/domain/repository"
)

var ErrSimulationNotFound = errors.New("simulation not found")

type simulationRepository struct {
	mu          sync.RWMutex
	simulations map[string]*entity.Simulation
}

func NewSimulationRepository() repository.SimulationRepository {
	return &simulationRepository{
		simulations: make(map[string]*entity.Simulation),
	}
}

func (r *simulationRepository) Save(ctx context.Context, simulation *entity.Simulation) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.simulations[simulation.ID] = simulation
	return nil
}

func (r *simulationRepository) FindByID(ctx context.Context, id string) (*entity.Simulation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	simulation, ok := r.simulations[id]
	if !ok {
		return nil, ErrSimulationNotFound
	}

	return simulation, nil
}
