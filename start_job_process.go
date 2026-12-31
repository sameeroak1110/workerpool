package workerpool

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func (pwp *WorkerPool) start_job_process(pwg_exec *sync.WaitGroup) {
	// Provision for the job-process workers to finish their job gracefully.
	// pwg_start.Wait() ensures the workers will finish their job first before the pool goes cold.
	// But, this's true iff ShouldTerminateImmediately is false.
	pwg_start := &sync.WaitGroup{}

	defer func() {
		pwg_exec.Done()
	}()

	for {
		select {
			case <- pwp.ctx.Done():  // Received the terminate order from the upstream.
				// Log a message using pwp.cancel_msg.
				if pwp.should_terminate_immediately == true {
					return
				}

				// Letting the workers finish first.
				// Here needs some explanation to be made regarding a corner case about pwg_start.Wait() call.
				// Whilst the upstream orders to terminate, however, there's no job added to the
				// pool yet. In turn, there isn't any worker in the run yet. So, no worker has ever invoked pwg_start.Done().
				// pwg_start.Wait() immediately returns without causing any harm.
				// pwg_start.Add(n) adds n to the counter that does the count book-keeping of the number of go-routine in the run.
				// pwg_start.Done() decrements this counter by 1.
				// pwg_start.Wait() waits for the counter to go 0.
				// The only possible gitch here is about the leaking go-routine.
				// Some goofed up go-routine doesn't ever return, and therefore, pwg_start.Wait() blocks the parent go-routine infinitely.
				pwg_start.Wait()
				return

			case job, is_ok := <-pwp.jobchan // Blocks until a job is sent onto the channel. Need to check the is_ok.
				if is_ok == false { // The jobchan has been closed and drained.
					return
				}

				select {
					case wid, is_ok := <-pwp.workers:
						if !is_ok { // pwp.workers has been closed and drained.
							return
						}
						if wid <= 0 {  // This should never be possible.
							return
						}

						atomic.AddUint64(&jobs_served, 1)
						atomic.StoreInt32(&jobs_in_queue, len(pwp.jobchan))

						go func() {
							defer func() {
								pwg_start.Wait()  // Waits for the job be processed.
								pwp.workers <- wid  // Worker is done, returning it back to the pool.
							}()

							if should_process_result == true {
								result, _err := job.Payload.ProcessJob(pwp.ctx, pwg_start)
								r := ResultData {
									wpid: pwp.id,
									jobid: job.id,
									ctx: pwp.ctx,
									Err: _err,
									Result: result,
								}
								pwp.results <- r  // This may block in case pwp.results channel is full.
								return
							}
							pwg_start.Add(1)
							job.Payload.ProcessJob(pwp.ctx, pwg_start)
							return
						}()
				}
		}
	}
}
