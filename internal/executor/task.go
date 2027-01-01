package executor

import "time"

type Task struct {
	ID          string
	SubmittedAt time.Time
	Name        string
	Run         func() (string, error)
}
