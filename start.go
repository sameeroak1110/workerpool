package workerpool

import (
	"fmt"
)


func (pwp *WorkerPool) exec() {
	pwg_exec := *sync.WaitGroup{}

	defer func() {
		pwg_exec.Wait()
		pwp.pwg.Done()
	}

	if pwp.should_process_result == true {
		pwg_exec.Add(1)
		go pwp.start_result_process(pwg_exec)
	}

	pwg_exec.Add(1)
	go pwp.start_job_process(pwg_exec)
}


func (pwp *WorkerPool) Start() {
	for i := 1 ; i <= pwp.worker_cnt ; i++ {
		pwp.workers <- i
	}

	if pwp.should_process_result == true {
		for i := 1 ; i <= pwp.worker_cnt ; i++ {
			pwp.result_workers <- i
		}
	}

	go pwp.exec()

	return
}
