package storage

import (
	"fmt"
	"sync"

	"job-processor/models"
)

type Store interface {
	Save(job *models.Job) error
	Get(id string) (*models.Job, error)
	List() []*models.Job
}

type MemoryStore struct {
	jobs map[string]*models.Job
	mu   sync.RWMutex
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		jobs: make(map[string]*models.Job),
	}
}

func (s *MemoryStore) Save(job *models.Job) error {
	if job == nil {
		return fmt.Errorf("job cannot be nil")
	}
	s.mu.Lock()
	s.jobs[job.ID] = job
	s.mu.Unlock()
	return nil
}

func (s *MemoryStore) Get(id string) (*models.Job, error) {
	s.mu.RLock()
	job, exists := s.jobs[id]
	s.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("job not found")
	}
	return job.Clone(), nil
}

func (s *MemoryStore) List() []*models.Job {
	s.mu.RLock()
	defer s.mu.RUnlock()

	jobs := make([]*models.Job, 0, len(s.jobs))
	for _, job := range s.jobs {
		jobs = append(jobs, job.Clone())
	}
	return jobs
}

func (s *MemoryStore) GetActual(id string) (*models.Job, error) {
	s.mu.RLock()
	job, exists := s.jobs[id]
	s.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("job not found")
	}
	return job, nil
}
