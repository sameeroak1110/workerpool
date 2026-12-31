package workerpool

import (
	"context"
	"sync"
)

type jobHandler func(*context.Context, int, interface{}) (interface{}, error)

type JobProcessor interface {
	ProcessJob(context.Context, *sync.WaitGroup) (ResultProcessor, error)
}

type ResultProcessor interface {
	ProcessResult(context.Context, *sync.WaitGroup) error
}

type Job struct {
	id int
	ctx context.Context
	Payload JobProcessor  // A concrete type should implement JobProcessor.
	start_msg string
	cancel_msg string
	done_msg string

	//data interface{}
	//waitedForMS int
	//executedForMS int
	//handler jobHandler
}
type ResultData struct {
	wpid int
	jobid int
	ctx context.Context
	Err error
	Result ResultProcessor // A concrete type - may be the same one as that of the Payload - should implement ResultProcessor as well.
	start_msg string
	cancel_msg string
	done_msg string
}
type WorkerPool struct {
	// workerpool identifiers
	id int
	name string
	uuid string

	// concurrency control
	ctx context.Context
	pwg *sync.WaitGroup
	//cancel context.CancelFunc

	// workerpool control
	job_cnt int      // Maximum number of jobs a pool can hold. Max cap is 1000 and min cap is 100.
	worker_cnt int   // Maximum number of workers in the pool that keep on serving the jobs. Max cap is 100, min cap is 10.
	jobchan chan Job // Buffered channel for jobs to be executed.
	workers chan int // Buffered channel of workers. When len(workers) == max cap, all workers are in the stand-by mode.
	results chan ResultData  // Result of each process are stored in the results channel.
	result_workers chan int // Workers that serve results from the results channel.
	should_process_result bool
	should_terminate_immediately bool
	start_msg string
	cancel_msg string
	done_msg string
}

type WorkerPoolConfig struct {
	JobCnt             int
	WorkerCnt         int
	ShouldProcessResult bool
	ShouldTerminateImmediately bool
}

// Get functions for Job type:
func (j Job) GetID() (int, error) {
	return j.id, nil
}
func (j Job) GetStartMsg() (string, error) {
	return j.start_msg, nil
}
func (j Job) GetCancelMsg() (string, error) {
	return j.cancel_msg, nil
}
func (j Job) GetData() (interface{}, error) {
	return j.data, nil
}

// Get functions for WorkerPool type:
func (pwp *WorkerPool) GetID() (int, error) {
	return pwp.id, nil
}
func (pwp *WorkerPool) GetName() (string, error) {
	return pwp.name, nil
}
func (pwp *WorkerPool) GetUUID() (string, error) {
	return pwp.uuid, nil
}
func (pwp *WorkerPool) GetCancelMsg() (string, error) {
	return pwp.cancel_msg, nil
}
