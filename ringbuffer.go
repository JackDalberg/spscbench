package ringbench

import (
	"sync/atomic"
)

type RingBuffer[T any] struct {
	buf      []T
	_        [64 - 8]byte
	readIdx  atomic.Int64
	_        [64 - 8]byte
	writeIdx atomic.Int64
}

func NewRingBuffer[T any](capacity int) *RingBuffer[T] {
	rb := &RingBuffer[T]{
		buf: make([]T, capacity),
	}
	return rb
}

func (r *RingBuffer[T]) Push(item T) bool {
	nextWrite := (r.writeIdx.Load() + 1) % int64(len(r.buf))
	if nextWrite == r.readIdx.Load() {
		return false
	}
	r.buf[r.writeIdx.Load()] = item
	r.writeIdx.Store(nextWrite)
	return true
}

func (r *RingBuffer[T]) Pop() (T, bool) {
	readIdx := r.readIdx.Load()
	if readIdx == r.writeIdx.Load() {
		var zero T
		return zero, false
	}
	item := r.buf[r.readIdx.Load()]
	r.readIdx.Store((readIdx + 1) % int64(len(r.buf)))
	return item, true
}
