package dto

type CompareSimulationRequest struct {
	Scenario           string `json:"scenario"`
	DurationSeconds    int    `json:"duration_seconds"`
	Workers            int    `json:"workers"`
	EventRatePerSecond int    `json:"event_rate_per_second"`
}

type CompareSimulationResponse struct {
	ComparisonID       string                         `json:"comparison_id"`
	Scenario           string                         `json:"scenario"`
	DurationSeconds    int                            `json:"duration_seconds"`
	Workers            int                            `json:"workers"`
	EventRatePerSecond int                            `json:"event_rate_per_second"`
	QueueResult        BufferComparisonResultResponse `json:"queue_result"`
	RingBufferResult   BufferComparisonResultResponse `json:"ring_buffer_result"`
	ComparisonSummary  []string                       `json:"comparison_summary"`
}

type BufferComparisonResultResponse struct {
	SimulationID   string                    `json:"simulation_id"`
	BufferStrategy string                    `json:"buffer_strategy"`
	Summary        SimulationSummaryResponse `json:"summary"`
	Interpretation []string                  `json:"interpretation"`
}
