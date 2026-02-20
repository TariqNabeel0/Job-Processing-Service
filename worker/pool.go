package worker

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log"
	"math/rand"
	"strings"
	"sync"
	"time"

	"job-processor/models"
)

type Processor interface {
	Process(ctx context.Context, payload string) (string, error)
}

type DefaultProcessor struct{}

func (p *DefaultProcessor) Process(ctx context.Context, payload string) (string, error) {
	wait := time.Duration(2+rand.Intn(4)) * time.Second
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	done := time.Now().Add(wait)
	for time.Now().Before(done) {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-ticker.C:
		}
	}

	reversed := reverseString(payload)
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(payload)))
	words := len(strings.Fields(payload))

	return fmt.Sprintf("reversed='%s', hash=%s, words=%d", reversed, hash[:16], words), nil
}

func reverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

type Pool struct {
	workerCount int
	jobQueue    chan *models.Job
	processor   Processor
	wg          sync.WaitGroup
	stopOnce    sync.Once
	stopped     bool
	mu          sync.Mutex
}

func NewPool(workerCount int, processor Processor) *Pool {
	if processor == nil {
		processor = &DefaultProcessor{}
	}

	return &Pool{
		workerCount: workerCount,
		jobQueue:    make(chan *models.Job, 100),
		processor:   processor,
	}
}

func (p *Pool) Start() {
	for i := 0; i < p.workerCount; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
	log.Printf("started %d workers", p.workerCount)
}

func (p *Pool) worker(id int) {
	defer p.wg.Done()
	for job := range p.jobQueue {
		p.processJob(id, job)
	}
}

func (p *Pool) processJob(id int, job *models.Job) {
	err := job.SetStatus(models.StatusProcessing)
	if err != nil {
		log.Printf("worker %d: couldn't start job %s: %v", id, job.ID, err)
		return
	}

	log.Printf("worker %d processing %s", id, job.ID)

	result, err := p.processor.Process(job.Context(), job.Payload)
	if err != nil {
		if err == context.Canceled {
			job.SetStatus(models.StatusCancelled)
			log.Printf("worker %d: job %s cancelled", id, job.ID)
		} else {
			job.SetError(err.Error())
			job.SetStatus(models.StatusFailed)
			log.Printf("worker %d: job %s failed - %v", id, job.ID, err)
		}
		return
	}

	job.SetResult(result)
	err = job.SetStatus(models.StatusCompleted)
	if err != nil {
		log.Printf("worker %d: completed job %s but status update failed", id, job.ID)
	}
}

func (p *Pool) Submit(job *models.Job) error {
	p.mu.Lock()
	stopped := p.stopped
	p.mu.Unlock()

	if stopped {
		return fmt.Errorf("worker pool is stopped")
	}

	select {
	case p.jobQueue <- job:
		return nil
	default:
		return fmt.Errorf("job queue is full")
	}
}

func (p *Pool) Stop() {
	p.stopOnce.Do(func() {
		p.mu.Lock()
		p.stopped = true
		p.mu.Unlock()

		log.Println("shutting down worker pool...")
		close(p.jobQueue)
		p.wg.Wait()
		log.Println("workers stopped")
	})
}
