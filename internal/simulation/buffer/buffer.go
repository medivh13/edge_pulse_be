package buffer

import "edge_pulse_be/internal/domain/entity"

type EventBuffer interface {
	Push(event entity.Event) bool
	Pop() (entity.Event, bool)
	Len() int
	Capacity() int
	Name() string
}

type DropAwareBuffer interface {
	DroppedCount() int
}
