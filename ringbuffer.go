package ringbench

import (
	"sync/atomic"
)

const cacheLineSize = 64

// RingBuffer is safe only for a single producer and a single consumer.
type RingBuffer[T any] struct {
	_   [cacheLineSize]byte
	buf []T

	_       [cacheLineSize - 24]byte
	readIdx atomic.Int64
	// Reader is the only modifier of readIdx, so *Local saves an atomic load.
	readIdxLocal   int64
	writeIdxCached int64

	_        [cacheLineSize - 24]byte
	writeIdx atomic.Int64
	// Writer is the only modifier of writeIdx, so *Local saves an atomic load.
	writeIdxLocal int64
	readIdxCached int64
	_             [cacheLineSize - 24]byte
}

func NewRingBuffer[T any](capacity int) *RingBuffer[T] {
	rb := &RingBuffer[T]{
		buf: make([]T, capacity),
	}
	return rb
}

func (r *RingBuffer[T]) Push(item T) {
	for !r.TryPush(item) {
	}
}

func (r *RingBuffer[T]) TryPush(item T) bool {
	writeIdx := r.writeIdxLocal
	nextWrite := writeIdx + 1
	if nextWrite == int64(len(r.buf)) {
		nextWrite = 0
	}
	if nextWrite == r.readIdxCached {
		r.readIdxCached = r.readIdx.Load()
		if nextWrite == r.readIdxCached {
			return false
		}
	}
	r.buf[writeIdx] = item
	r.writeIdxLocal = nextWrite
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
	readIdx := r.readIdxLocal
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
	if readIdx == int64(len(r.buf)) {
		readIdx = 0
	}
	r.readIdxLocal = readIdx
	r.readIdx.Store(readIdx)
	return item, true
}
