package models

import (
	"testing"
	"time"
)

func TestNewJob(t *testing.T) {
	id := "test-123"
	payload := "test payload"

	job := NewJob(id, payload)

	if job.ID != id {
		t.Errorf("expected job ID %s, got %s", id, job.ID)
	}

	if job.Payload != payload {
		t.Errorf("expected payload %s, got %s", payload, job.Payload)
	}

	if job.Status != StatusQueued {
		t.Errorf("expected status %s, got %s", StatusQueued, job.Status)
	}

	if job.ctx == nil {
		t.Error("expected context to be initialized")
	}
}

func TestJobStateTransitions(t *testing.T) {
	tests := []struct {
		name      string
		from      JobStatus
		to        JobStatus
		shouldErr bool
	}{
		{"queued to processing", StatusQueued, StatusProcessing, false},
		{"queued to cancelled", StatusQueued, StatusCancelled, false},
		{"queued to completed", StatusQueued, StatusCompleted, true},
		{"queued to failed", StatusQueued, StatusFailed, true},
		{"processing to completed", StatusProcessing, StatusCompleted, false},
		{"processing to failed", StatusProcessing, StatusFailed, false},
		{"processing to cancelled", StatusProcessing, StatusCancelled, false},
		{"processing to queued", StatusProcessing, StatusQueued, true},
		{"completed to processing", StatusCompleted, StatusProcessing, true},
		{"completed to cancelled", StatusCompleted, StatusCancelled, true},
		{"failed to processing", StatusFailed, StatusProcessing, true},
		{"cancelled to processing", StatusCancelled, StatusProcessing, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			job := NewJob("test", "payload")
			job.Status = tt.from

			err := job.SetStatus(tt.to)

			if tt.shouldErr && err == nil {
				t.Errorf("expected error for transition %s -> %s, got nil", tt.from, tt.to)
			}

			if !tt.shouldErr && err != nil {
				t.Errorf("expected no error for transition %s -> %s, got %v", tt.from, tt.to, err)
			}

			if !tt.shouldErr && job.Status != tt.to {
				t.Errorf("expected status %s, got %s", tt.to, job.Status)
			}
		})
	}
}

func TestJobConcurrentAccess(t *testing.T) {
	job := NewJob("test", "payload")

	done := make(chan bool)

	// Multiple goroutines trying to read status
	for i := 0; i < 10; i++ {
		go func() {
			for j := 0; j < 100; j++ {
				_ = job.GetStatus()
			}
			done <- true
		}()
	}

	// Multiple goroutines trying to update status
	go func() {
		for i := 0; i < 100; i++ {
			job.SetStatus(StatusProcessing)
			time.Sleep(time.Microsecond)
		}
		done <- true
	}()

	// Wait for all goroutines
	for i := 0; i < 11; i++ {
		<-done
	}
}

func TestJobClone(t *testing.T) {
	original := NewJob("test-id", "test payload")
	original.SetStatus(StatusProcessing)
	original.SetResult("test result")
	original.SetError("test error")

	cloned := original.Clone()

	if cloned.ID != original.ID {
		t.Errorf("cloned ID mismatch")
	}

	if cloned.Status != original.Status {
		t.Errorf("cloned status mismatch")
	}

	if cloned.Result != original.Result {
		t.Errorf("cloned result mismatch")
	}

	if cloned.Error != original.Error {
		t.Errorf("cloned error mismatch")
	}

	// Ensure clone is independent
	cloned.Status = StatusCompleted
	if original.GetStatus() == StatusCompleted {
		t.Error("modifying clone affected original")
	}
}

func TestJobCancellation(t *testing.T) {
	job := NewJob("test", "payload")

	// Cancel the job
	job.Cancel()

	// Check if context is cancelled
	select {
	case <-job.Context().Done():
		// Success - context was cancelled
	case <-time.After(100 * time.Millisecond):
		t.Error("context was not cancelled")
	}
}
