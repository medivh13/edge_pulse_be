package buffer

import "edge_pulse_be/internal/domain/entity"

type queueBuffer struct {
	events   []entity.Event
	capacity int
}

func NewQueueBuffer(capacity int) EventBuffer {
	return &queueBuffer{
		events:   make([]entity.Event, 0, capacity),
		capacity: capacity,
	}
}

func (b *queueBuffer) Push(event entity.Event) bool {
	if len(b.events) >= b.capacity {
		return false
	}

	b.events = append(b.events, event)
	return true
}

func (b *queueBuffer) Pop() (entity.Event, bool) {
	if len(b.events) == 0 {
		return entity.Event{}, false
	}

	event := b.events[0]
	b.events = b.events[1:]
	return event, true
}

func (b *queueBuffer) Len() int {
	return len(b.events)
}

func (b *queueBuffer) Capacity() int {
	return b.capacity
}

func (b *queueBuffer) Name() string {
	return "queue"
}
