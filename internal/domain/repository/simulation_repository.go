package repository

import (
	"context"

	"edge_pulse_be/internal/domain/entity"
)

type SimulationRepository interface {
	Save(ctx context.Context, simulation *entity.Simulation) error
	FindByID(ctx context.Context, id string) (*entity.Simulation, error)
}
