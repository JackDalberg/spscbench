package ringbench

import (
	"fmt"
	"sync"
	"testing"
)

// Run with:
/*
	export ver=v1 && \
		go test \
		-run='^$' \
		-bench=. \
		-benchtime=10000000x \
		-count=5 \
		-cpu=4 \
		-benchmem \
		-cpuprofile=${ver}.cpu.pprof \
		-memprofile=${ver}.mem.pprof \
		| tee ${ver}.txt
*/

func BenchmarkRingBuffer_Reads(b *testing.B) {
	const bufSize = 10_000
	iters := b.N

	rb := NewRingBuffer[int](bufSize)

	var wg sync.WaitGroup
	wg.Go(func() {
		//		runtime.LockOSThread()
		//		defer runtime.UnlockOSThread()
		for i := range iters {
		inner:
			for {
				val, ok := rb.Pop()
				if ok {
					if val != i {
						panic(fmt.Errorf("invalid read got=%d want=%d", i, val))
					}
					break inner
				}
			}
		}
	})

	//	runtime.LockOSThread()
	//	defer runtime.UnlockOSThread()
	b.ResetTimer()
	for i := range iters {
		for !rb.Push(i) {
		}
	}

	wg.Wait()
}
