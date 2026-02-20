package service

import (
	"fmt"

	"job-processor/models"
	"job-processor/storage"
	"job-processor/worker"

	"github.com/google/uuid"
)

type JobService struct {
	store *storage.MemoryStore
	pool  *worker.Pool
}

func NewJobService(store *storage.MemoryStore, pool *worker.Pool) *JobService {
	return &JobService{
		store: store,
		pool:  pool,
	}
}

func (s *JobService) CreateJob(payload string) (*models.Job, error) {
	if payload == "" {
		return nil, fmt.Errorf("payload cannot be empty")
	}

	job := models.NewJob(uuid.New().String(), payload)

	if err := s.store.Save(job); err != nil {
		return nil, fmt.Errorf("failed to save job: %w", err)
	}

	if err := s.pool.Submit(job); err != nil {
		return nil, fmt.Errorf("failed to submit job: %w", err)
	}

	return job.Clone(), nil
}

func (s *JobService) GetJob(id string) (*models.Job, error) {
	return s.store.Get(id)
}

func (s *JobService) ListJobs() []*models.Job {
	return s.store.List()
}

func (s *JobService) CancelJob(id string) error {
	job, err := s.store.GetActual(id)
	if err != nil {
		return fmt.Errorf("job not found")
	}

	status := job.GetStatus()
	if status == models.StatusCompleted || status == models.StatusFailed || status == models.StatusCancelled {
		return fmt.Errorf("cannot cancel job in %s state", status)
	}

	job.Cancel()

	if status == models.StatusQueued {
		err = job.SetStatus(models.StatusCancelled)
		if err != nil {
			return fmt.Errorf("failed to update job status: %w", err)
		}
	}

	return nil
}

func (s *JobService) Shutdown() {
	s.pool.Stop()
}
