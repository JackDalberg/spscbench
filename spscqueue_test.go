package spscbench

import (
	"fmt"
	"runtime"
	"sync"
	"testing"
)

// Run with:
/*
	export ver=v1 && \
		go test \
		-run='^$' \
		-bench=. \
		-benchtime=100000000x \
		-count=7 \
		-cpu=4 \
		-benchmem \
		-cpuprofile=${ver}.cpu.pprof \
		-memprofile=${ver}.mem.pprof \
		| tee ${ver}.txt
*/

func BenchmarkSPSCQueue_Reads(b *testing.B) {
	const bufSize = 10_000
	iters := b.N

	queue := NewSPSCQueue[int](bufSize)

	var wg sync.WaitGroup
	wg.Go(func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		for i := range iters {
			val := queue.Pop()
			if val != i {
				panic(fmt.Errorf("invalid read got=%d want=%d", i, val))
			}
		}
	})

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	b.ResetTimer()
	for i := range iters {
		queue.Push(i)
	}

	wg.Wait()
}
