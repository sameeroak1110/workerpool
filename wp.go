package workerpool

import (
	"bufio"
	"context"
	"fmt"
	"math/rand"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)


//func NewWorkerPool(ctx_parent context.Context, cancelFunc context.CancelFunc, poolID int, poolName string,
//jobChanSize int, workerPoolSize int, cmsg string) (*WorkerPool, error) {
func NewWorkerPool(ctx_parent context.Context, _pwg *sync.WaitGroup, _pool_name string) (*WorkerPool, error) {
	pool_id := atomic.AddUint32(&worker_pool_id, uint32(1))
	pwp := &WorkerPool {
		id: pool_id,
		ctx: ctx_parent,
		pwg: _pwg
		name: _pool_name,
	}

	uuid, err := getUUID(20)
	if err != nil {
		return nil, err
	}
	pwp.uuid = uuid

	pwp.pwg = &sync.WaitGroup{}

	return pwp, nil
}


//func (pwp *WorkerPool) Config(job_size int, worker_cnt int, _start_msg string, _cancel_msg string, _are_results_needed bool) error {
func (pwp *WorkerPool) Config(config WorkerPoolConfig) error {
	if config.JobCnt < least_job_cnt {  // Default job-size should be at least least_job_size, which has been set to 100.
		return fmt.Errorf("ERROR: Invalid job-count, should be at least 100.")
	}
	if config.JobCnt > max_job_cnt {
		return fmt.Errorf("ERROR: Invalid job-count, should be max 1000.")
	}
	if config.WorkerCnt < least_worker_cnt {
		return fmt.Errorf("ERROR: Invalid worker-count, should be at least 10.")
	}
	if config.WorkerCnt > max_worker_cnt {
		return fmt.Errorf("ERROR: Invalid worker-count, should be max 100.")
	}

	pwp.job_cnt = minint(max_job_size, config.JobCnt)
	pwp.worker_cnt = minint(max_worker_cnt, config.WorkerCnt)
	pwp.jobchan = make(chan job, pwp.job_cnt)
	pwp.workers = make(chan int, pwp.worker_cnt)

	pwp.should_process_result = config.ShouldProcessResult
	if config.ShouldProcessResult == true {
		pwp.results = make(chan Result, pwp.job_cnt)
		pwp.result_workers = make(chan int, pwp.worker_cnt)
	}

	pwp.should_terminate_immediately = config.ShouldTerminateImmediately

	return nil
}
