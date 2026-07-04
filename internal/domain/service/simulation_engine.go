package service

import (
	"context"

	"edge_pulse_be/internal/domain/entity"
)

type SimulationEngine interface {
	Run(ctx context.Context, input SimulationEngineInput) (*SimulationEngineResult, error)
}

type SimulationEngineInput struct {
	Scenario           string
	DurationSeconds    int
	BufferStrategy     string
	Workers            int
	EventRatePerSecond int
}

type SimulationEngineResult struct {
	EventsGenerated   int
	EventsProcessed   int
	EventsDropped     int
	P50LatencyMs      float64
	P95LatencyMs      float64
	P99LatencyMs      float64
	AvgLatencyMs      float64
	MaxBufferSize     int
	BufferCapacity    int
	DeadlineMissCount int
	DeadlineMissRate  float64
	Explanation       []string
	Timeline          []entity.SimulationTimelinePoint
}
