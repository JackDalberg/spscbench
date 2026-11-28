package spscbench

import (
	"sync/atomic"
)

const cacheLineSize = 64

// SPSCQueue is safe only for a single producer and a single consumer.
type SPSCQueue[T any] struct {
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

func NewSPSCQueue[T any](capacity int) *SPSCQueue[T] {
	q := &SPSCQueue[T]{
		buf: make([]T, capacity),
	}
	return q
}

func (q *SPSCQueue[T]) Push(item T) {
	for !q.TryPush(item) {
	}
}

func (q *SPSCQueue[T]) TryPush(item T) bool {
	writeIdx := q.writeIdxLocal
	nextWrite := writeIdx + 1
	if nextWrite == int64(len(q.buf)) {
		nextWrite = 0
	}

	if nextWrite == q.readIdxCached {
		q.readIdxCached = q.readIdx.Load()
		if nextWrite == q.readIdxCached {
			return false
		}
	}

	q.buf[writeIdx] = item
	q.writeIdxLocal = nextWrite
	q.writeIdx.Store(nextWrite)
	return true
}

func (q *SPSCQueue[T]) Pop() T {
	var item T
	var ok bool
	for !ok {
		item, ok = q.TryPop()
	}
	return item
}

func (q *SPSCQueue[T]) TryPop() (T, bool) {
	readIdx := q.readIdxLocal
	if readIdx == q.writeIdxCached {
		q.writeIdxCached = q.writeIdx.Load()
		if readIdx == q.writeIdxCached {
			var zero T
			return zero, false
		}
	}

	item := q.buf[readIdx]
	var zero T
	q.buf[readIdx] = zero

	readIdx += 1
	if readIdx == int64(len(q.buf)) {
		readIdx = 0
	}
	q.readIdxLocal = readIdx
	q.readIdx.Store(readIdx)
	return item, true
}
