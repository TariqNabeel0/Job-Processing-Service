package models

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type JobStatus string

const (
	StatusQueued     JobStatus = "queued"
	StatusProcessing JobStatus = "processing"
	StatusCompleted  JobStatus = "completed"
	StatusFailed     JobStatus = "failed"
	StatusCancelled  JobStatus = "cancelled"
)

type Job struct {
	ID        string    `json:"id"`
	Payload   string    `json:"payload"`
	Status    JobStatus `json:"status"`
	Result    string    `json:"result,omitempty"`
	Error     string    `json:"error,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	ctx    context.Context
	cancel context.CancelFunc
	mu     sync.RWMutex
}

func NewJob(id, payload string) *Job {
	ctx, cancel := context.WithCancel(context.Background())
	now := time.Now()
	return &Job{
		ID:        id,
		Payload:   payload,
		Status:    StatusQueued,
		CreatedAt: now,
		UpdatedAt: now,
		ctx:       ctx,
		cancel:    cancel,
	}
}

func (j *Job) GetStatus() JobStatus {
	j.mu.RLock()
	defer j.mu.RUnlock()
	return j.Status
}

func (j *Job) SetStatus(newStatus JobStatus) error {
	j.mu.Lock()
	defer j.mu.Unlock()

	if !isValidTransition(j.Status, newStatus) {
		return fmt.Errorf("invalid state transition from %s to %s", j.Status, newStatus)
	}

	j.Status = newStatus
	j.UpdatedAt = time.Now()
	return nil
}

func (j *Job) SetResult(result string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.Result = result
	j.UpdatedAt = time.Now()
}

func (j *Job) SetError(errMsg string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.Error = errMsg
	j.UpdatedAt = time.Now()
}

func (j *Job) Context() context.Context {
	return j.ctx
}

func (j *Job) Cancel() {
	if j.cancel != nil {
		j.cancel()
	}
}

func (j *Job) Clone() *Job {
	j.mu.RLock()
	defer j.mu.RUnlock()
	return &Job{
		ID:        j.ID,
		Payload:   j.Payload,
		Status:    j.Status,
		Result:    j.Result,
		Error:     j.Error,
		CreatedAt: j.CreatedAt,
		UpdatedAt: j.UpdatedAt,
	}
}

func isValidTransition(from, to JobStatus) bool {
	validTransitions := map[JobStatus][]JobStatus{
		StatusQueued: {
			StatusProcessing,
			StatusCancelled,
		},
		StatusProcessing: {
			StatusCompleted,
			StatusFailed,
			StatusCancelled,
		},
		StatusCompleted: {},
		StatusFailed:    {},
		StatusCancelled: {},
	}

	allowedStates, exists := validTransitions[from]
	if !exists {
		return false
	}

	for _, allowed := range allowedStates {
		if allowed == to {
			return true
		}
	}
	return false
}
