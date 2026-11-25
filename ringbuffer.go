package ringbench

import (
	"sync/atomic"
)

const cacheLineSize = 64

// RingBuffer is safe only for a single producer and a single consumer.
type RingBuffer[T any] struct {
	_              [cacheLineSize]byte
	buf            []T
	capacity       int64
	_              [cacheLineSize - 32]byte
	readIdx        atomic.Int64
	writeIdxCached int64
	_              [cacheLineSize - 16]byte
	writeIdx       atomic.Int64
	readIdxCached  int64
}

func NewRingBuffer[T any](capacity int) *RingBuffer[T] {
	rb := &RingBuffer[T]{
		buf:      make([]T, capacity),
		capacity: int64(capacity),
	}
	return rb
}

func (r *RingBuffer[T]) Push(item T) {
	for !r.TryPush(item) {
	}
}

func (r *RingBuffer[T]) TryPush(item T) bool {
	writeIdx := r.writeIdx.Load()
	nextWrite := writeIdx + 1
	if nextWrite == r.capacity {
		nextWrite = 0
	}
	if nextWrite == r.readIdxCached {
		r.readIdxCached = r.readIdx.Load()
		if nextWrite == r.readIdxCached {
			return false
		}
	}
	r.buf[writeIdx] = item
	r.writeIdx.Store(nextWrite)
	return true
}

func (r *RingBuffer[T]) Pop() T {
	var item T
	var ok bool
	for !ok {
		item, ok = r.TryPop()
	}
	return item
}

func (r *RingBuffer[T]) TryPop() (T, bool) {
	readIdx := r.readIdx.Load()
	if readIdx == r.writeIdxCached {
		r.writeIdxCached = r.writeIdx.Load()
		if readIdx == r.writeIdxCached {
			var zero T
			return zero, false
		}
	}

	item := r.buf[readIdx]
	var zero T
	r.buf[readIdx] = zero

	readIdx += 1
	if readIdx == r.capacity {
		readIdx = 0
	}
	r.readIdx.Store(readIdx)
	return item, true
}
