package entity

type SimulationTimelinePoint struct {
	Tick              int
	TimeMs            int
	Phase             string
	IncomingEvents    int
	ProcessedEvents   int
	DroppedEvents     int
	BufferSize        int
	AvgLatencyMs      float64
	DeadlineMissCount int
	Status            string
}
