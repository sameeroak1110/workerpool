package workerpool

var worker_pool_id uint32
var job_id uint64
var intChan chan int64
var doneChan chan bool
var goRoutineCnt uint64

const max_job_cnt int = 1000
const least_job_cnt int = 100
const max_worker_cnt int = 100
const least_worker_cnt int = 10

var jobs_served uint64
var workers_worked uint64
var jobs_in_queue uint32
var jobs_under_run uint32
var workers_waiting uint32
var workers_working uint32

var results_processed uint64
var results_in_queue uint32
