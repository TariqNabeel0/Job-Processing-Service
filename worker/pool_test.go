package worker

import (
	"context"
	"errors"
	"testing"
	"time"

	"job-processor/models"
)

type MockProcessor struct {
	processFunc func(ctx context.Context, payload string) (string, error)
}

func (m *MockProcessor) Process(ctx context.Context, payload string) (string, error) {
	if m.processFunc != nil {
		return m.processFunc(ctx, payload)
	}
	return "processed: " + payload, nil
}

func TestPoolCreation(t *testing.T) {
	pool := NewPool(3, nil)

	if pool == nil {
		t.Fatal("expected pool to be created")
	}

	if pool.workerCount != 3 {
		t.Errorf("expected 3 workers, got %d", pool.workerCount)
	}

	if pool.processor == nil {
		t.Error("expected default processor to be set")
	}
}

func TestPoolStartStop(t *testing.T) {
	pool := NewPool(2, nil)
	pool.Start()

	// Give workers time to start
	time.Sleep(100 * time.Millisecond)

	pool.Stop()

	// Try to submit after stop
	job := models.NewJob("test", "payload")
	err := pool.Submit(job)

	if err == nil {
		t.Error("expected error when submitting to stopped pool")
	}
}

func TestJobProcessing(t *testing.T) {
	mockProc := &MockProcessor{
		processFunc: func(ctx context.Context, payload string) (string, error) {
			return "result-" + payload, nil
		},
	}

	pool := NewPool(1, mockProc)
	pool.Start()
	defer pool.Stop()

	job := models.NewJob("test-job", "test-payload")

	err := pool.Submit(job)
	if err != nil {
		t.Fatalf("failed to submit job: %v", err)
	}

	// Wait for processing
	timeout := time.After(2 * time.Second)
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			t.Fatal("job processing timeout")
		case <-ticker.C:
			if job.GetStatus() == models.StatusCompleted {
				if job.Result != "result-test-payload" {
					t.Errorf("expected result 'result-test-payload', got '%s'", job.Result)
				}
				return
			}
		}
	}
}

func TestJobCancellationDuringProcessing(t *testing.T) {
	mockProc := &MockProcessor{
		processFunc: func(ctx context.Context, payload string) (string, error) {
			// Simulate long processing
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(5 * time.Second):
				return "completed", nil
			}
		},
	}

	pool := NewPool(1, mockProc)
	pool.Start()
	defer pool.Stop()

	job := models.NewJob("cancel-test", "payload")

	err := pool.Submit(job)
	if err != nil {
		t.Fatalf("failed to submit job: %v", err)
	}

	// Wait for job to start processing
	time.Sleep(200 * time.Millisecond)

	// Cancel the job
	job.Cancel()

	// Wait for cancellation to take effect
	timeout := time.After(2 * time.Second)
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			t.Fatal("job cancellation timeout")
		case <-ticker.C:
			status := job.GetStatus()
			if status == models.StatusCancelled {
				return
			}
		}
	}
}

func TestJobFailure(t *testing.T) {
	expectedErr := errors.New("processing failed")

	mockProc := &MockProcessor{
		processFunc: func(ctx context.Context, payload string) (string, error) {
			return "", expectedErr
		},
	}

	pool := NewPool(1, mockProc)
	pool.Start()
	defer pool.Stop()

	job := models.NewJob("fail-test", "payload")

	err := pool.Submit(job)
	if err != nil {
		t.Fatalf("failed to submit job: %v", err)
	}

	// Wait for processing
	timeout := time.After(2 * time.Second)
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			t.Fatal("job processing timeout")
		case <-ticker.C:
			if job.GetStatus() == models.StatusFailed {
				if job.Error != expectedErr.Error() {
					t.Errorf("expected error '%s', got '%s'", expectedErr.Error(), job.Error)
				}
				return
			}
		}
	}
}

func TestConcurrentJobProcessing(t *testing.T) {
	processed := make(chan string, 10)

	mockProc := &MockProcessor{
		processFunc: func(ctx context.Context, payload string) (string, error) {
			time.Sleep(100 * time.Millisecond)
			processed <- payload
			return "result", nil
		},
	}

	pool := NewPool(3, mockProc)
	pool.Start()
	defer pool.Stop()

	// Submit multiple jobs
	jobCount := 5
	for i := 0; i < jobCount; i++ {
		job := models.NewJob("job-"+string(rune(i+'0')), "payload")
		if err := pool.Submit(job); err != nil {
			t.Fatalf("failed to submit job: %v", err)
		}
	}

	// Wait for all jobs to be processed
	timeout := time.After(5 * time.Second)
	count := 0

	for count < jobCount {
		select {
		case <-timeout:
			t.Fatalf("timeout waiting for jobs, processed %d out of %d", count, jobCount)
		case <-processed:
			count++
		}
	}
}

func TestDefaultProcessor(t *testing.T) {
	proc := &DefaultProcessor{}
	ctx := context.Background()

	result, err := proc.Process(ctx, "hello world")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result == "" {
		t.Error("expected non-empty result")
	}

	// Result should contain reversed string, hash, and word count
	if len(result) < 10 {
		t.Error("result seems too short")
	}
}

func TestDefaultProcessorCancellation(t *testing.T) {
	proc := &DefaultProcessor{}
	ctx, cancel := context.WithCancel(context.Background())

	// Cancel immediately
	cancel()

	_, err := proc.Process(ctx, "test payload")

	if err == nil {
		t.Error("expected error when context is cancelled")
	}

	if err != context.Canceled {
		t.Errorf("expected context.Canceled error, got %v", err)
	}
}
