package storage

import (
	"testing"

	"job-processor/models"
)

func TestMemoryStoreCreation(t *testing.T) {
	store := NewMemoryStore()

	if store == nil {
		t.Fatal("expected store to be created")
	}

	if store.jobs == nil {
		t.Fatal("expected jobs map to be initialized")
	}
}

func TestSaveAndGetJob(t *testing.T) {
	store := NewMemoryStore()
	job := models.NewJob("test-id", "test payload")

	err := store.Save(job)
	if err != nil {
		t.Fatalf("failed to save job: %v", err)
	}

	retrieved, err := store.Get("test-id")
	if err != nil {
		t.Fatalf("failed to get job: %v", err)
	}

	if retrieved.ID != job.ID {
		t.Errorf("expected ID %s, got %s", job.ID, retrieved.ID)
	}

	if retrieved.Payload != job.Payload {
		t.Errorf("expected payload %s, got %s", job.Payload, retrieved.Payload)
	}
}

func TestGetNonExistentJob(t *testing.T) {
	store := NewMemoryStore()

	_, err := store.Get("non-existent")
	if err == nil {
		t.Error("expected error when getting non-existent job")
	}
}

func TestSaveNilJob(t *testing.T) {
	store := NewMemoryStore()

	err := store.Save(nil)
	if err == nil {
		t.Error("expected error when saving nil job")
	}
}

func TestListJobs(t *testing.T) {
	store := NewMemoryStore()

	// Save multiple jobs
	job1 := models.NewJob("id1", "payload1")
	job2 := models.NewJob("id2", "payload2")
	job3 := models.NewJob("id3", "payload3")

	store.Save(job1)
	store.Save(job2)
	store.Save(job3)

	jobs := store.List()

	if len(jobs) != 3 {
		t.Errorf("expected 3 jobs, got %d", len(jobs))
	}

	// Verify all jobs are present
	idMap := make(map[string]bool)
	for _, job := range jobs {
		idMap[job.ID] = true
	}

	if !idMap["id1"] || !idMap["id2"] || !idMap["id3"] {
		t.Error("not all jobs are present in list")
	}
}

func TestListEmptyStore(t *testing.T) {
	store := NewMemoryStore()

	jobs := store.List()

	if len(jobs) != 0 {
		t.Errorf("expected 0 jobs, got %d", len(jobs))
	}
}

func TestConcurrentAccess(t *testing.T) {
	store := NewMemoryStore()
	done := make(chan bool)

	// Multiple goroutines saving jobs
	for i := 0; i < 10; i++ {
		go func(id int) {
			job := models.NewJob("job-"+string(rune(id+'0')), "payload")
			store.Save(job)
			done <- true
		}(i)
	}

	// Multiple goroutines reading jobs
	for i := 0; i < 10; i++ {
		go func() {
			store.List()
			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < 20; i++ {
		<-done
	}
}
