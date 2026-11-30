package spscbench

import (
	"runtime"
	"sync"
	"testing"
)

// How to run the benchmarks.
/*
	export ver=v1 && \
		go test \
		-run='^$' \
		-bench=. \
		-benchtime=100000000x \
		-count=3 \
		-cpu=4 \
		-benchmem \
		-cpuprofile=${ver}.cpu.pprof \
		-memprofile=${ver}.mem.pprof \
		| tee ${ver}.txt
*/
// How to compare runs v1 and v2.
/*
	benchstat v1.txt v2.txt
*/
func BenchmarkSPSCQueue_Reads(b *testing.B) {
	//	b.Run("size=0", func(b *testing.B) { benchmarkSPSCQueue[struct{}](b) })
	//	b.Run("size=1", func(b *testing.B) { benchmarkSPSCQueue[uint8](b) })
	//	b.Run("size=2", func(b *testing.B) { benchmarkSPSCQueue[uint16](b) })
	//	b.Run("size=4", func(b *testing.B) { benchmarkSPSCQueue[uint32](b) })
	b.Run("size=8", func(b *testing.B) { benchmarkSPSCQueue[uint64](b) })
}

func benchmarkSPSCQueue[T any](b *testing.B) {
	const bufSize = 10_000
	iters := b.N

	queue := NewSPSCQueue[T](bufSize)

	var wg sync.WaitGroup
	var sink T
	wg.Go(func() {
		for range iters {
			sink = queue.Pop()
		}
	})

	b.ResetTimer()
	for range iters {
		var zero T
		queue.Push(zero)
	}

	wg.Wait()
	runtime.KeepAlive(sink)
}

// After the change to exclude atomics completely, the correctness depends heavily on the assembly produced.
// On my machine (x86_64) and other 64-bit machines, this should be correct. To make sure, look at the assembly
// and see how the 64-bit stores/loads lower.
/*
	go test -c -gcflags=all=-l -o pkg.test .
	go tool objdump -S -s 'SPSCQueue.*(Push|Pop)' ./pkg.test
*/
func TestSPSCQueueCorrectness(t *testing.T) {
	const bufSize = 1_000
	const iters = 100_000_000
	queue := NewSPSCQueue[int](bufSize)

	var wg sync.WaitGroup
	wg.Go(func() {
		var val int
		for i := range iters {
			val = queue.Pop()
			if val != i {
				panic("val does not equal iteration")
			}
		}
	})

	for i := range iters {
		queue.Push(i)
	}
	wg.Wait()
}
