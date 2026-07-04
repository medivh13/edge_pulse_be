package dto

type SimulationTimelineResponse struct {
	SimulationID    string                            `json:"simulation_id"`
	Scenario        string                            `json:"scenario"`
	BufferStrategy  string                            `json:"buffer_strategy"`
	DurationSeconds int                               `json:"duration_seconds"`
	TickMs          int                               `json:"tick_ms"`
	Points          []SimulationTimelinePointResponse `json:"points"`
}

type SimulationTimelinePointResponse struct {
	Tick              int     `json:"tick"`
	TimeMs            int     `json:"time_ms"`
	Phase             string  `json:"phase"`
	IncomingEvents    int     `json:"incoming_events"`
	ProcessedEvents   int     `json:"processed_events"`
	DroppedEvents     int     `json:"dropped_events"`
	BufferSize        int     `json:"buffer_size"`
	AvgLatencyMs      float64 `json:"avg_latency_ms"`
	DeadlineMissCount int     `json:"deadline_miss_count"`
	Status            string  `json:"status"`
}
