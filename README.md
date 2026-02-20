# Job Processing Service

Concurrent job processor built in Go. Exposes a REST API and handles background jobs with a worker pool.

## How to Run the Service

Just need Go 1.21+. Clone and:

```bash
cd "Job Processing Service"
go mod download
go run main.go
```

By default it runs on port 8080 with 3 workers. You can change that:

```bash
WORKER_COUNT=5 SERVER_PORT=9000 go run main.go
```

## How to Run Tests

```bash
go test ./...
```

For more detail:
```bash
go test -v ./...
go test -cover ./...
```

## API Endpoints

**POST /jobs** - Create a job
```json
{"payload": "some string"}
```
Returns: `{"id": "uuid", "status": "queued"}`

**GET /jobs/{id}** - Check status
```json
{
  "id": "uuid",
  "status": "queued|processing|completed|failed|cancelled",
  "result": "...",
  "error": "..."
}
```

**GET /jobs** - List all jobs

**POST /jobs/{id}/cancel** - Cancel a job (works if queued or processing)

## Quick Test

```bash
# Create one
curl -X POST http://localhost:8080/jobs -H "Content-Type: application/json" -d '{"payload": "hello world"}'

# Check it
curl http://localhost:8080/jobs/{put-id-here}

# See all
curl http://localhost:8080/jobs
```

## How It Works

Jobs take 2-5 seconds and do something simple with the string (reverse it, hash it, count words). Each job goes through states:
- queued → processing → completed
- or gets cancelled/fails along the way

The worker pool is fixed size (no unlimited goroutines). Jobs wait in a channel if all workers are busy.

## Assumptions

- Jobs don't need to survive restarts (in-memory is fine)
- No auth needed on the API
- Single service instance (no distributed stuff)
- Queue size of 100 should handle most bursts
- Job processing is simple enough that we don't need retries
- Cancellation happens within ~100ms when a job is processing

## Design Decisions and Tradeoffs

### 1. Worker Pool 

**Worker pool with channels** - Went with a fixed size pool to avoid spawning unlimited goroutines. Jobs wait in a buffered channel. Downside is the queue can fill up, but better than running out of resources.

**State machine** - Jobs have explicit state transitions (queued→processing→completed, etc). Validates them in the Job struct itself so invalid transitions can't happen. Makes testing easier.

**Cloning for thread safety** - The storage returns clones of jobs, not the originals. Bit of memory overhead but means reads don't block. We keep a reference to the actual job for cancellation though.

**Context for cancellation** - Each job gets its own context. When you cancel, it propagates through and the worker checks it every 100ms. Works well with Go's patterns.

**Graceful shutdown** - On Ctrl+C, stop taking new work but let running jobs finish. Gives them 30 seconds. Could delay restarts a bit but beats losing work.

**Package layout** - Split into models, storage, worker, service, handlers. Probably more files than needed for this size but makes each piece testable on its own.

### Production Readiness
1. **Persistent Storage**: Add PostgreSQL or Redis for job persistence across restarts
2. **Distributed Lock**: Enable horizontal scaling with Redis-based locking
3. **Job Retry Logic**: Automatic retries with exponential backoff for failed jobs
4. **Dead Letter Queue**: Move permanently failed jobs to separate queue for investigation
5. **Metrics & Monitoring**: Prometheus metrics for queue depth, processing time, success/failure rates
6. **Structured Logging**: JSON logs with correlation IDs for better observability
7. **Rate Limiting**: Per-client rate limits to prevent abuse

### API Enhancements
8. **Pagination**: For GET /jobs endpoint when job count grows large
9. **Filtering & Search**: Query jobs by status, date range, payload content
10. **Webhooks**: Notify external systems when jobs complete
11. **Batch Operations**: Create or cancel multiple jobs in one request
12. **Job Priority**: Allow high-priority jobs to jump the queue

### Testing & Quality
13. **Integration Tests**: Full end-to-end tests with real HTTP server
14. **Load Testing**: Benchmark performance under various worker counts
15. **Race Detector**: Run tests with `-race` flag in CI/CD
16. **Chaos Testing**: Test behavior under random failures

### Advanced Features
17. **Job Dependencies**: Allow jobs to depend on other jobs completing first
18. **Scheduled Jobs**: Support delayed execution or cron-like scheduling
19. **Job Chaining**: Automatically create follow-up jobs based on results
20. **Progress Tracking**: Report percentage complete for long-running jobs'd Add With More Time

**For production:**
- Real database (Postgres/Redis) instead of in-memory
- Job retry logic with backoff
- Proper metrics (Prometheus probably)
- Better logging with request IDs
- Rate limiting on the API
- Dead letter queue for permanently failed jobs

**API improvements:**
- Pagination on list endpoint (it'll get slow with lots of jobs)
- Filter by status, date, whatever
- Webhooks when jobs complete
- Batch create/cancel

**Testing:**
- Full integration tests with a real server
- Load tests to see where it breaks
- Run with -race flag everywhere
- Maybe some chaos testing

**Features:**
- Job priority queue
- Schedule jobs for later
- Job dependencies (wait for X before running Y)
- Progress percentage for lo