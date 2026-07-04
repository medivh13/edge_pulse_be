package dto

import "time"

type ScenarioResponse struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type StartSimulationRequest struct {
	Scenario           string `json:"scenario"`
	DurationSeconds    int    `json:"duration_seconds"`
	BufferStrategy     string `json:"buffer_strategy"`
	Workers            int    `json:"workers"`
	EventRatePerSecond int    `json:"event_rate_per_second"`
}

type SimulationSummaryResponse struct {
	EventsGenerated   int     `json:"events_generated"`
	EventsProcessed   int     `json:"events_processed"`
	EventsDropped     int     `json:"events_dropped"`
	P50LatencyMs      float64 `json:"p50_latency_ms"`
	P95LatencyMs      float64 `json:"p95_latency_ms"`
	P99LatencyMs      float64 `json:"p99_latency_ms"`
	AvgLatencyMs      float64 `json:"avg_latency_ms"`
	MaxBufferSize     int     `json:"max_buffer_size"`
	BufferCapacity    int     `json:"buffer_capacity"`
	DeadlineMissCount int     `json:"deadline_miss_count"`
	DeadlineMissRate  float64 `json:"deadline_miss_rate"`
}

type SimulationResponse struct {
	SimulationID       string                    `json:"simulation_id"`
	Scenario           string                    `json:"scenario"`
	Status             string                    `json:"status"`
	BufferStrategy     string                    `json:"buffer_strategy"`
	Workers            int                       `json:"workers"`
	EventRatePerSecond int                       `json:"event_rate_per_second"`
	DurationSeconds    int                       `json:"duration_seconds"`
	Summary            SimulationSummaryResponse `json:"summary"`
	Explanation        []string                  `json:"explanation"`
	CreatedAt          time.Time                 `json:"created_at"`
}
