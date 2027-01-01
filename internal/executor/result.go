package executor

import "time"

type Result struct {
	TaskID      string    `json:"task_id"`
	SubmittedAt time.Time `json:"submitted"`
	StartedAt   time.Time `json:"started"`
	FinishedAt  time.Time `json:"ended"`
	Status      string    `json:"status"`
	Output      string    `json:"output"`
	Error       string    `json:"error"`
}
