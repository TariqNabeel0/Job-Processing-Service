package service

import (
	"testing"
	"time"

	"job-processor/models"
	"job-processor/storage"
	"job-processor/worker"
)

func TestCreateJob(t *testing.T) {
	store := storage.NewMemoryStore()
	pool := worker.NewPool(1, nil)
	pool.Start()
	defer pool.Stop()

	svc := NewJobService(store, pool)

	job, err := svc.CreateJob("test payload")
	if err != nil {
		t.Fatalf("failed to create job: %v", err)
	}

	if job.ID == "" {
		t.Error("job ID should not be empty")
	}

	if job.Status != models.StatusQueued {
		t.Errorf("expected status %s, got %s", models.StatusQueued, job.Status)
	}

	if job.Payload != "test payload" {
		t.Errorf("expected payload 'test payload', got '%s'", job.Payload)
	}
}

func TestCreateJobWithEmptyPayload(t *testing.T) {
	store := storage.NewMemoryStore()
	pool := worker.NewPool(1, nil)

	svc := NewJobService(store, pool)

	_, err := svc.CreateJob("")
	if err == nil {
		t.Error("expected error when creating job with empty payload")
	}
}

func TestGetJob(t *testing.T) {
	store := storage.NewMemoryStore()
	pool := worker.NewPool(1, nil)
	pool.Start()
	defer pool.Stop()

	svc := NewJobService(store, pool)

	created, err := svc.CreateJob("test payload")
	if err != nil {
		t.Fatalf("failed to create job: %v", err)
	}

	retrieved, err := svc.GetJob(created.ID)
	if err != nil {
		t.Fatalf("failed to get job: %v", err)
	}

	if retrieved.ID != created.ID {
		t.Errorf("expected job ID %s, got %s", created.ID, retrieved.ID)
	}

	if retrieved.Payload != created.Payload {
		t.Errorf("expected payload %s, got %s", created.Payload, retrieved.Payload)
	}
}

func TestGetNonExistentJob(t *testing.T) {
	store := storage.NewMemoryStore()
	pool := worker.NewPool(1, nil)

	svc := NewJobService(store, pool)

	_, err := svc.GetJob("non-existent-id")
	if err == nil {
		t.Error("expected error when getting non-existent job")
	}
}

func TestListJobs(t *testing.T) {
	store := storage.NewMemoryStore()
	pool := worker.NewPool(1, nil)
	pool.Start()
	defer pool.Stop()

	svc := NewJobService(store, pool)

	// Create multiple jobs
	jobCount := 5
	for i := 0; i < jobCount; i++ {
		_, err := svc.CreateJob("payload")
		if err != nil {
			t.Fatalf("failed to create job: %v", err)
		}
	}

	jobs := svc.ListJobs()

	if len(jobs) != jobCount {
		t.Errorf("expected %d jobs, got %d", jobCount, len(jobs))
	}
}

func TestCancelQueuedJob(t *testing.T) {
	store := storage.NewMemoryStore()
	// Use 0 workers so job stays queued
	pool := worker.NewPool(0, nil)
	pool.Start()
	defer pool.Stop()

	svc := NewJobService(store, pool)

	job, err := svc.CreateJob("test payload")
	if err != nil {
		t.Fatalf("failed to create job: %v", err)
	}

	// Job should be queued but not processing
	time.Sleep(100 * time.Millisecond)

	err = svc.CancelJob(job.ID)
	if err != nil {
		t.Fatalf("failed to cancel job: %v", err)
	}

	// Verify job is cancelled
	retrieved, err := svc.GetJob(job.ID)
	if err != nil {
		t.Fatalf("failed to get job: %v", err)
	}

	if retrieved.Status != models.StatusCancelled {
		t.Errorf("expected status %s, got %s", models.StatusCancelled, retrieved.Status)
	}
}

func TestCancelNonExistentJob(t *testing.T) {
	store := storage.NewMemoryStore()
	pool := worker.NewPool(1, nil)

	svc := NewJobService(store, pool)

	err := svc.CancelJob("non-existent-id")
	if err == nil {
		t.Error("expected error when cancelling non-existent job")
	}
}

func TestCancelCompletedJob(t *testing.T) {
	store := storage.NewMemoryStore()
	pool := worker.NewPool(1, nil)
	pool.Start()
	defer pool.Stop()

	svc := NewJobService(store, pool)

	job, err := svc.CreateJob("quick")
	if err != nil {
		t.Fatalf("failed to create job: %v", err)
	}

	// Wait for job to complete
	timeout := time.After(10 * time.Second)
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			t.Fatal("timeout waiting for job completion")
		case <-ticker.C:
			retrieved, _ := svc.GetJob(job.ID)
			if retrieved.Status == models.StatusCompleted {
				// Try to cancel completed job
				err := svc.CancelJob(job.ID)
				if err == nil {
					t.Error("expected error when cancelling completed job")
				}
				return
			}
		}
	}
}
