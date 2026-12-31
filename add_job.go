package workerpool

import (
	"fmt"
)

func (pwp *workerPool) AddJob(payload JobProcessor) error {
	if pwp == nil {
		return fmt.Errorf("ERROR: Invalid workerpool allocation.")
	}

	_job_id := atomic.AddUint64(&job_id, 1)
	job := Job {
		id: _job_id,
		ctx: pwp.ctx,
		Payload: payload,
	}
	job.start_msg = fmt.Sprintf("[%d] Job-%d started.", _job_id, _job_id)
	job.done_msg = fmt.Sprintf("[%d] Job-%d done.", _job_id, _job_id)
	job.cancel_msg = fmt.Sprintf("[%d] Job-%d cancelled.", _job_id, _job_id)

	pwp.jobchan <- job

	return nil
}
