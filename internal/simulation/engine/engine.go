package engine

import (
	"context"
	"fmt"
	"math"

	"edge_pulse_be/internal/domain/entity"
	"edge_pulse_be/internal/domain/service"
	"edge_pulse_be/internal/simulation/buffer"
	"edge_pulse_be/internal/simulation/metrics"
)

const (
	tickMs               = 100
	bufferCapacity       = 1000
	deadlineMs           = 500
	defaultEventPriority = 1
)

type Engine struct{}

func NewEngine() service.SimulationEngine {
	return &Engine{}
}

func (e *Engine) Run(ctx context.Context, input service.SimulationEngineInput) (*service.SimulationEngineResult, error) {
	eventBuffer, err := newBuffer(input.BufferStrategy, bufferCapacity)
	if err != nil {
		return nil, err
	}

	totalTicks := input.DurationSeconds * 1000 / tickMs
	if totalTicks < 1 {
		totalTicks = 1
	}

	processingTimeMs := processingTimeMsForScenario(input.Scenario)
	capacityThisTick := capacityPerTick(input.Workers, processingTimeMs)
	latencies := make([]float64, 0)
	timeline := make([]entity.SimulationTimelinePoint, 0, totalTicks)

	var eventAccumulator float64
	var eventsGenerated int
	var eventsProcessed int
	var eventsDropped int
	var maxBufferSize int
	var deadlineMissCount int

	for tick := 0; tick < totalTicks; tick++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		currentTimeMs := tick * tickMs
		phase := phaseForTick(input.Scenario, tick, totalTicks)
		currentRate := rateForTick(input.Scenario, input.EventRatePerSecond, tick, totalTicks)
		eventAccumulator += currentRate * float64(tickMs) / 1000
		eventsThisTick := int(eventAccumulator)
		eventAccumulator -= float64(eventsThisTick)
		droppedThisTick := 0

		for i := 0; i < eventsThisTick; i++ {
			eventsGenerated++
			event := entity.Event{
				ID:            eventsGenerated,
				GeneratedAtMs: currentTimeMs,
				DeadlineMs:    currentTimeMs + deadlineMs,
				Priority:      defaultEventPriority,
			}

			droppedBefore := droppedCount(eventBuffer)
			if !eventBuffer.Push(event) {
				eventsDropped++
				droppedThisTick++
			}
			overwrittenThisEvent := droppedCount(eventBuffer) - droppedBefore
			eventsDropped += overwrittenThisEvent
			droppedThisTick += overwrittenThisEvent
		}

		if eventBuffer.Len() > maxBufferSize {
			maxBufferSize = eventBuffer.Len()
		}

		processedThisTick := 0
		deadlineMissThisTick := 0
		tickLatencies := make([]float64, 0, capacityThisTick)

		for i := 0; i < capacityThisTick; i++ {
			event, ok := eventBuffer.Pop()
			if !ok {
				break
			}

			eventsProcessed++
			processedThisTick++
			latencyMs := float64(currentTimeMs - event.GeneratedAtMs + processingTimeMs)
			latencies = append(latencies, latencyMs)
			tickLatencies = append(tickLatencies, latencyMs)
			if currentTimeMs+processingTimeMs > event.DeadlineMs {
				deadlineMissCount++
				deadlineMissThisTick++
			}
		}

		timeline = append(timeline, entity.SimulationTimelinePoint{
			Tick:              tick,
			TimeMs:            currentTimeMs,
			Phase:             phase,
			IncomingEvents:    eventsThisTick,
			ProcessedEvents:   processedThisTick,
			DroppedEvents:     droppedThisTick,
			BufferSize:        eventBuffer.Len(),
			AvgLatencyMs:      metrics.Average(tickLatencies),
			DeadlineMissCount: deadlineMissThisTick,
			Status:            statusForTick(eventBuffer, droppedThisTick, deadlineMissThisTick),
		})
	}

	result := &service.SimulationEngineResult{
		EventsGenerated:   eventsGenerated,
		EventsProcessed:   eventsProcessed,
		EventsDropped:     eventsDropped,
		P50LatencyMs:      metrics.Percentile(latencies, 50),
		P95LatencyMs:      metrics.Percentile(latencies, 95),
		P99LatencyMs:      metrics.Percentile(latencies, 99),
		AvgLatencyMs:      metrics.Average(latencies),
		MaxBufferSize:     maxBufferSize,
		BufferCapacity:    eventBuffer.Capacity(),
		DeadlineMissCount: deadlineMissCount,
		DeadlineMissRate:  deadlineMissRate(deadlineMissCount, eventsProcessed),
		Timeline:          timeline,
	}
	result.Explanation = BuildExplanation(input, result)

	return result, nil
}

func newBuffer(strategy string, capacity int) (buffer.EventBuffer, error) {
	switch strategy {
	case "queue":
		return buffer.NewQueueBuffer(capacity), nil
	case "ring_buffer":
		return buffer.NewRingBuffer(capacity), nil
	default:
		return nil, fmt.Errorf("unsupported buffer strategy: %s", strategy)
	}
}

func capacityPerTick(workers int, processingTimeMs int) int {
	if workers <= 0 {
		return 0
	}

	eventsPerWorker := tickMs / processingTimeMs
	if eventsPerWorker < 1 {
		eventsPerWorker = 1
	}

	return workers * eventsPerWorker
}

func droppedCount(eventBuffer buffer.EventBuffer) int {
	dropAware, ok := eventBuffer.(buffer.DropAwareBuffer)
	if !ok {
		return 0
	}

	return dropAware.DroppedCount()
}

func deadlineMissRate(deadlineMissCount int, eventsProcessed int) float64 {
	if eventsProcessed == 0 {
		return 0
	}

	rate := float64(deadlineMissCount) / float64(eventsProcessed) * 100
	return math.Round(rate*100) / 100
}

func statusForTick(eventBuffer buffer.EventBuffer, droppedThisTick int, deadlineMissThisTick int) string {
	bufferRatio := 0.0
	if eventBuffer.Capacity() > 0 {
		bufferRatio = float64(eventBuffer.Len()) / float64(eventBuffer.Capacity())
	}

	switch {
	case bufferRatio >= 0.85 || droppedThisTick > 0:
		return "overloaded"
	case bufferRatio >= 0.50 || deadlineMissThisTick > 0:
		return "warning"
	default:
		return "healthy"
	}
}
