package entity

import "time"

type Simulation struct {
	ID                 string
	Scenario           string
	Status             string
	BufferStrategy     string
	Workers            int
	EventRatePerSecond int
	DurationSeconds    int
	EventsGenerated    int
	EventsProcessed    int
	EventsDropped      int
	P50LatencyMs       float64
	P95LatencyMs       float64
	P99LatencyMs       float64
	AvgLatencyMs       float64
	MaxBufferSize      int
	BufferCapacity     int
	DeadlineMissCount  int
	DeadlineMissRate   float64
	Explanation        []string
	Timeline           []SimulationTimelinePoint
	CreatedAt          time.Time
}
