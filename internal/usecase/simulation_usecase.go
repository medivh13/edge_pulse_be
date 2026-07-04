package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"edge_pulse_be/internal/domain/entity"
	"edge_pulse_be/internal/domain/repository"
	"edge_pulse_be/internal/domain/service"
	"edge_pulse_be/internal/dto"
)

var (
	ErrInvalidSimulationRequest = errors.New("invalid simulation request")
	ErrSimulationNotFound       = errors.New("simulation not found")
)

type SimulationUseCase interface {
	ListScenarios(ctx context.Context) ([]dto.ScenarioResponse, error)
	StartSimulation(ctx context.Context, req dto.StartSimulationRequest) (*dto.SimulationResponse, error)
	CompareSimulation(ctx context.Context, req dto.CompareSimulationRequest) (*dto.CompareSimulationResponse, error)
	GetSimulation(ctx context.Context, id string) (*dto.SimulationResponse, error)
	GetSimulationTimeline(ctx context.Context, id string) (*dto.SimulationTimelineResponse, error)
}

type simulationUseCase struct {
	repo   repository.SimulationRepository
	engine service.SimulationEngine
}

func NewSimulationUseCase(repo repository.SimulationRepository, engine service.SimulationEngine) SimulationUseCase {
	return &simulationUseCase{
		repo:   repo,
		engine: engine,
	}
}

func (u *simulationUseCase) ListScenarios(ctx context.Context) ([]dto.ScenarioResponse, error) {
	return []dto.ScenarioResponse{
		{
			Code:        "normal_traffic",
			Name:        "Normal Traffic",
			Description: "A stable request stream with enough worker capacity to keep latency low.",
		},
		{
			Code:        "traffic_spike",
			Name:        "Traffic Spike",
			Description: "A sudden increase in incoming events that raises queue pressure and latency.",
		},
		{
			Code:        "slow_worker",
			Name:        "Slow Worker",
			Description: "Workers process events more slowly, exposing deadline misses and backlog growth.",
		},
		{
			Code:        "overload",
			Name:        "Overload",
			Description: "Incoming traffic exceeds available processing capacity for the full run.",
		},
		{
			Code:        "queue_vs_ring_buffer",
			Name:        "Queue vs Ring Buffer",
			Description: "Compares pressure and dropping behavior between buffering strategies.",
		},
	}, nil
}

func (u *simulationUseCase) StartSimulation(ctx context.Context, req dto.StartSimulationRequest) (*dto.SimulationResponse, error) {
	if err := validateStartSimulationRequest(req); err != nil {
		return nil, err
	}

	result, err := u.engine.Run(ctx, service.SimulationEngineInput{
		Scenario:           req.Scenario,
		DurationSeconds:    req.DurationSeconds,
		BufferStrategy:     req.BufferStrategy,
		Workers:            req.Workers,
		EventRatePerSecond: req.EventRatePerSecond,
	})
	if err != nil {
		return nil, err
	}

	simulation := newSimulationFromEngineResult(
		req.Scenario,
		req.BufferStrategy,
		req.DurationSeconds,
		req.Workers,
		req.EventRatePerSecond,
		result,
	)

	if err := u.repo.Save(ctx, simulation); err != nil {
		return nil, err
	}

	return toSimulationResponse(simulation), nil
}

func (u *simulationUseCase) CompareSimulation(ctx context.Context, req dto.CompareSimulationRequest) (*dto.CompareSimulationResponse, error) {
	if err := validateCompareSimulationRequest(req); err != nil {
		return nil, err
	}

	queueSimulation, err := u.runAndSaveSimulation(ctx, req, "queue")
	if err != nil {
		return nil, err
	}

	ringBufferSimulation, err := u.runAndSaveSimulation(ctx, req, "ring_buffer")
	if err != nil {
		return nil, err
	}

	return &dto.CompareSimulationResponse{
		ComparisonID:       newComparisonID(),
		Scenario:           req.Scenario,
		DurationSeconds:    req.DurationSeconds,
		Workers:            req.Workers,
		EventRatePerSecond: req.EventRatePerSecond,
		QueueResult:        toBufferComparisonResultResponse(queueSimulation, queueInterpretation()),
		RingBufferResult:   toBufferComparisonResultResponse(ringBufferSimulation, ringBufferInterpretation()),
		ComparisonSummary:  comparisonSummary(),
	}, nil
}

func (u *simulationUseCase) GetSimulation(ctx context.Context, id string) (*dto.SimulationResponse, error) {
	simulation, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return nil, ErrSimulationNotFound
	}

	return toSimulationResponse(simulation), nil
}

func (u *simulationUseCase) GetSimulationTimeline(ctx context.Context, id string) (*dto.SimulationTimelineResponse, error) {
	simulation, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return nil, ErrSimulationNotFound
	}

	return toSimulationTimelineResponse(simulation), nil
}

func (u *simulationUseCase) runAndSaveSimulation(ctx context.Context, req dto.CompareSimulationRequest, bufferStrategy string) (*entity.Simulation, error) {
	result, err := u.engine.Run(ctx, service.SimulationEngineInput{
		Scenario:           req.Scenario,
		DurationSeconds:    req.DurationSeconds,
		BufferStrategy:     bufferStrategy,
		Workers:            req.Workers,
		EventRatePerSecond: req.EventRatePerSecond,
	})
	if err != nil {
		return nil, err
	}

	simulation := newSimulationFromEngineResult(
		req.Scenario,
		bufferStrategy,
		req.DurationSeconds,
		req.Workers,
		req.EventRatePerSecond,
		result,
	)

	if err := u.repo.Save(ctx, simulation); err != nil {
		return nil, err
	}

	return simulation, nil
}

func validateStartSimulationRequest(req dto.StartSimulationRequest) error {
	switch {
	case req.Scenario == "":
		return fmt.Errorf("%w: scenario cannot be empty", ErrInvalidSimulationRequest)
	case req.DurationSeconds <= 0:
		return fmt.Errorf("%w: duration_seconds must be greater than 0", ErrInvalidSimulationRequest)
	case req.DurationSeconds > 120:
		return fmt.Errorf("%w: duration_seconds must be between 1 and 120", ErrInvalidSimulationRequest)
	case req.Workers <= 0:
		return fmt.Errorf("%w: workers must be greater than 0", ErrInvalidSimulationRequest)
	case req.Workers > 64:
		return fmt.Errorf("%w: workers must be between 1 and 64", ErrInvalidSimulationRequest)
	case req.EventRatePerSecond <= 0:
		return fmt.Errorf("%w: event_rate_per_second must be greater than 0", ErrInvalidSimulationRequest)
	case req.EventRatePerSecond > 10000:
		return fmt.Errorf("%w: event_rate_per_second must be between 1 and 10000", ErrInvalidSimulationRequest)
	case req.BufferStrategy == "":
		return fmt.Errorf("%w: buffer_strategy cannot be empty", ErrInvalidSimulationRequest)
	case !isAllowedScenario(req.Scenario):
		return fmt.Errorf("%w: scenario must be one of normal_traffic, traffic_spike, slow_worker, overload, queue_vs_ring_buffer", ErrInvalidSimulationRequest)
	case !isAllowedBufferStrategy(req.BufferStrategy):
		return fmt.Errorf("%w: buffer_strategy must be one of queue, ring_buffer", ErrInvalidSimulationRequest)
	default:
		return nil
	}
}

func validateCompareSimulationRequest(req dto.CompareSimulationRequest) error {
	switch {
	case req.Scenario == "":
		return fmt.Errorf("%w: scenario cannot be empty", ErrInvalidSimulationRequest)
	case req.DurationSeconds <= 0:
		return fmt.Errorf("%w: duration_seconds must be greater than 0", ErrInvalidSimulationRequest)
	case req.DurationSeconds > 120:
		return fmt.Errorf("%w: duration_seconds must be between 1 and 120", ErrInvalidSimulationRequest)
	case req.Workers <= 0:
		return fmt.Errorf("%w: workers must be greater than 0", ErrInvalidSimulationRequest)
	case req.Workers > 64:
		return fmt.Errorf("%w: workers must be between 1 and 64", ErrInvalidSimulationRequest)
	case req.EventRatePerSecond <= 0:
		return fmt.Errorf("%w: event_rate_per_second must be greater than 0", ErrInvalidSimulationRequest)
	case req.EventRatePerSecond > 10000:
		return fmt.Errorf("%w: event_rate_per_second must be between 1 and 10000", ErrInvalidSimulationRequest)
	case !isAllowedScenario(req.Scenario):
		return fmt.Errorf("%w: scenario must be one of normal_traffic, traffic_spike, slow_worker, overload, queue_vs_ring_buffer", ErrInvalidSimulationRequest)
	default:
		return nil
	}
}

func isAllowedScenario(scenario string) bool {
	switch scenario {
	case "normal_traffic", "traffic_spike", "slow_worker", "overload", "queue_vs_ring_buffer":
		return true
	default:
		return false
	}
}

func isAllowedBufferStrategy(strategy string) bool {
	switch strategy {
	case "queue", "ring_buffer":
		return true
	default:
		return false
	}
}

func newSimulationFromEngineResult(
	scenario string,
	bufferStrategy string,
	durationSeconds int,
	workers int,
	eventRatePerSecond int,
	result *service.SimulationEngineResult,
) *entity.Simulation {
	return &entity.Simulation{
		ID:                 newSimulationID(),
		Scenario:           scenario,
		Status:             "completed",
		BufferStrategy:     bufferStrategy,
		Workers:            workers,
		EventRatePerSecond: eventRatePerSecond,
		DurationSeconds:    durationSeconds,
		EventsGenerated:    result.EventsGenerated,
		EventsProcessed:    result.EventsProcessed,
		EventsDropped:      result.EventsDropped,
		P50LatencyMs:       result.P50LatencyMs,
		P95LatencyMs:       result.P95LatencyMs,
		P99LatencyMs:       result.P99LatencyMs,
		AvgLatencyMs:       result.AvgLatencyMs,
		MaxBufferSize:      result.MaxBufferSize,
		BufferCapacity:     result.BufferCapacity,
		DeadlineMissCount:  result.DeadlineMissCount,
		DeadlineMissRate:   result.DeadlineMissRate,
		Explanation:        result.Explanation,
		Timeline:           result.Timeline,
		CreatedAt:          time.Now().UTC(),
	}
}

func toSimulationTimelineResponse(simulation *entity.Simulation) *dto.SimulationTimelineResponse {
	points := make([]dto.SimulationTimelinePointResponse, 0, len(simulation.Timeline))
	for _, point := range simulation.Timeline {
		points = append(points, dto.SimulationTimelinePointResponse{
			Tick:              point.Tick,
			TimeMs:            point.TimeMs,
			Phase:             point.Phase,
			IncomingEvents:    point.IncomingEvents,
			ProcessedEvents:   point.ProcessedEvents,
			DroppedEvents:     point.DroppedEvents,
			BufferSize:        point.BufferSize,
			AvgLatencyMs:      point.AvgLatencyMs,
			DeadlineMissCount: point.DeadlineMissCount,
			Status:            point.Status,
		})
	}

	return &dto.SimulationTimelineResponse{
		SimulationID:    simulation.ID,
		Scenario:        simulation.Scenario,
		BufferStrategy:  simulation.BufferStrategy,
		DurationSeconds: simulation.DurationSeconds,
		TickMs:          100,
		Points:          points,
	}
}

func toSimulationResponse(simulation *entity.Simulation) *dto.SimulationResponse {
	return &dto.SimulationResponse{
		SimulationID:       simulation.ID,
		Scenario:           simulation.Scenario,
		Status:             simulation.Status,
		BufferStrategy:     simulation.BufferStrategy,
		Workers:            simulation.Workers,
		EventRatePerSecond: simulation.EventRatePerSecond,
		DurationSeconds:    simulation.DurationSeconds,
		Summary:            toSimulationSummaryResponse(simulation),
		Explanation:        simulation.Explanation,
		CreatedAt:          simulation.CreatedAt,
	}
}

func toBufferComparisonResultResponse(simulation *entity.Simulation, interpretation []string) dto.BufferComparisonResultResponse {
	return dto.BufferComparisonResultResponse{
		SimulationID:   simulation.ID,
		BufferStrategy: simulation.BufferStrategy,
		Summary:        toSimulationSummaryResponse(simulation),
		Interpretation: interpretation,
	}
}

func toSimulationSummaryResponse(simulation *entity.Simulation) dto.SimulationSummaryResponse {
	return dto.SimulationSummaryResponse{
		EventsGenerated:   simulation.EventsGenerated,
		EventsProcessed:   simulation.EventsProcessed,
		EventsDropped:     simulation.EventsDropped,
		P50LatencyMs:      simulation.P50LatencyMs,
		P95LatencyMs:      simulation.P95LatencyMs,
		P99LatencyMs:      simulation.P99LatencyMs,
		AvgLatencyMs:      simulation.AvgLatencyMs,
		MaxBufferSize:     simulation.MaxBufferSize,
		BufferCapacity:    simulation.BufferCapacity,
		DeadlineMissCount: simulation.DeadlineMissCount,
		DeadlineMissRate:  simulation.DeadlineMissRate,
	}
}

func queueInterpretation() []string {
	return []string{
		"The queue buffer preserves event order by processing older events first.",
		"Under overload, older events may wait longer in the buffer before being processed.",
		"This can increase latency and deadline misses when incoming traffic exceeds worker capacity.",
	}
}

func ringBufferInterpretation() []string {
	return []string{
		"The ring buffer prefers newer events when the buffer reaches capacity.",
		"Older events may be overwritten so the system can keep processing fresher data.",
		"This can reduce latency in real-time scenarios, but it sacrifices completeness.",
	}
}

func comparisonSummary() []string {
	return []string{
		"Queue is better when preserving order and completeness is more important.",
		"Ring buffer is better when freshness and responsiveness are more important.",
		"Under overload, the trade-off is not simply speed, but what kind of loss the system is willing to accept.",
	}
}

func newSimulationID() string {
	return fmt.Sprintf("sim_%d", time.Now().UTC().UnixNano())
}

func newComparisonID() string {
	return fmt.Sprintf("cmp_%d", time.Now().UTC().UnixNano())
}
