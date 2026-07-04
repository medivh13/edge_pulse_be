package buffer

import "edge_pulse_be/internal/domain/entity"

type ringBuffer struct {
	events       []entity.Event
	start        int
	size         int
	capacity     int
	droppedCount int
}

func NewRingBuffer(capacity int) EventBuffer {
	return &ringBuffer{
		events:   make([]entity.Event, capacity),
		capacity: capacity,
	}
}

func (b *ringBuffer) Push(event entity.Event) bool {
	if b.capacity == 0 {
		b.droppedCount++
		return false
	}

	if b.size < b.capacity {
		index := (b.start + b.size) % b.capacity
		b.events[index] = event
		b.size++
		return true
	}

	b.events[b.start] = event
	b.start = (b.start + 1) % b.capacity
	b.droppedCount++
	return true
}

func (b *ringBuffer) Pop() (entity.Event, bool) {
	if b.size == 0 {
		return entity.Event{}, false
	}

	event := b.events[b.start]
	b.start = (b.start + 1) % b.capacity
	b.size--
	return event, true
}

func (b *ringBuffer) Len() int {
	return b.size
}

func (b *ringBuffer) Capacity() int {
	return b.capacity
}

func (b *ringBuffer) Name() string {
	return "ring_buffer"
}

func (b *ringBuffer) DroppedCount() int {
	return b.droppedCount
}
