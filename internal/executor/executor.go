package executor

import "time"

const (
	StatusSuccess = "success"
	StatusFailed  = "failed"
)

func Execute(task Task) Result {
	result := Result{}
	result.TaskID = task.ID
	result.SubmittedAt = task.SubmittedAt
	result.StartedAt = time.Now()
	output, err := task.Run()
	result.FinishedAt = time.Now()
	result.Output = output

	if err != nil {
		result.Status = StatusFailed
		result.Error = err.Error()
		return result
	}

	result.Status = StatusSuccess
	return result
}
