package workerpool

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func (pwp *WorkerPool) start_result_process(pwg_exec *sync.WaitGroup) {
	// Provision for the result-process workers to finish their job gracefully.
	// pwg_start.Wait() ensures the result-process workers will finish their job first before the pool goes cold.
	// But, this's true iff ShouldTerminateImmediately is false.

	pwg_start_result_process := &sync.WaitGroup{}

	defer func() {
		pwg_exec.Done()
	}

	for {
		select {
			case <- pwp.ctx.Done():  // Received the terminate order from the upstream.
				// Log a message using pwp.cancel_msg string, if it's non-empty.
				if pwp.should_terminate_immediately == true {
					return
				}

				pwg_start_reulst_process.Wait()
				return

			case result, is_ok := <-pwp.results
				if is_ok == false {  // pwp.results has been closed and drained.
					return
				}
				atomic.StoreInt32(&results_in_queue, len(pwp.results))

				select {
					case wid, is_ok := <-pwp.result_workers
						if !is_ok {  // pwp.result_workers pool has been closed and drained.
							return
						}
						if wid <= 0 {  // This should never be possible.
							return
						}

						atomic.AddUint64(&results_processed, 1)
						atomic.StoreInt32(&results_in_queue, len(pwp.results))

						go func() {
							defer func() {
								pwg_start_result_process.Wait()  // Waits for the result be processed.
								pwp.result_workers <- wid  // result-worker is done, returning it back to the result-worker pool.
							}
							pwg_start_result_process.Add(1)
							result.Result.ProcessResult(pwp.ctx, pwg_start_result_process)
							return
						}()
				}
		}
	}
}
