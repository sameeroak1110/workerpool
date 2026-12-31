package workerpool

import (
	"fmt"
	"sync/atomic"
)

func (pwp *WorkerPool) UpdateIncrStats() {
	atomic.AddUint64(&jobs_served, 1)
	atomic.AddInt32(&jobs_in_queue, 1)
}

func (pwp *WorkerPool) UpdateDecrStats() {
	atomic.AddUint64(&jobs_served, -1)
	atomic.AddInt32(&jobs_in_queue, -1)
}
