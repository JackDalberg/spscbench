package ringbench

import (
	"runtime"
	"sync/atomic"
)

// RingBuffer is safe only for a single producer and a single consumer.
type RingBuffer[T any] struct {
	buf            []T
	_              [64 - 8]byte
	readIdx        atomic.Int64
	_              [64 - 8]byte
	writeIdxCached int64
	_              [64 - 8]byte
	writeIdx       atomic.Int64
	_              [64 - 8]byte
	readIdxCached  int64
}

func NewRingBuffer[T any](capacity int) *RingBuffer[T] {
	rb := &RingBuffer[T]{
		buf: make([]T, capacity),
	}
	return rb
}

func (r *RingBuffer[T]) Push(item T) {
	var attempts int8
	for !r.TryPush(item) {
		attempts += 1
		// Park this goroutine if busywaiting for more than 32 attempts.
		if attempts > 32 {
			runtime.Gosched()
			attempts = 0
		}
	}
}

func (r *RingBuffer[T]) TryPush(item T) bool {
	nextWrite := r.writeIdx.Load() + 1
	if nextWrite == int64(len(r.buf)) {
		nextWrite = 0
	}
	if nextWrite == r.readIdxCached {
		r.readIdxCached = r.readIdx.Load()
		if nextWrite == r.readIdxCached {
			return false
		}
	}
	r.buf[r.writeIdx.Load()] = item
	r.writeIdx.Store(nextWrite)
	return true
}

func (r *RingBuffer[T]) Pop() T {
	var item T
	var ok bool
	var attempts int8
	for !ok {
		// Park this goroutine if busywaiting for more than 32 attempts.
		if attempts > 32 {
			runtime.Gosched()
			attempts = 0
		}
		item, ok = r.TryPop()
		attempts += 1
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
	item := r.buf[r.readIdx.Load()]
	readIdx += 1
	if readIdx == int64(len(r.buf)) {
		readIdx = 0
	}
	r.readIdx.Store(readIdx)
	return item, true
}
