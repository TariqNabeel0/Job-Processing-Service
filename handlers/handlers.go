package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"job-processor/service"
)

type Handler struct {
	service *service.JobService
}

func NewHandler(svc *service.JobService) *Handler {
	return &Handler{
		service: svc,
	}
}

type CreateJobRequest struct {
	Payload string `json:"payload"`
}

type CreateJobResponse struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

type JobResponse struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Result string `json:"result,omitempty"`
	Error  string `json:"error,omitempty"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func (h *Handler) CreateJob(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateJobRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(req.Payload) == "" {
		respondError(w, "payload cannot be empty", http.StatusBadRequest)
		return
	}

	job, err := h.service.CreateJob(req.Payload)
	if err != nil {
		log.Printf("create job failed: %v", err)
		respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	respondJSON(w, CreateJobResponse{
		ID:     job.ID,
		Status: string(job.Status),
	}, http.StatusCreated)
}

func (h *Handler) GetJob(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := extractJobID(r.URL.Path, "/jobs/")
	if id == "" {
		respondError(w, "job id is required", http.StatusBadRequest)
		return
	}

	job, err := h.service.GetJob(id)
	if err != nil {
		respondError(w, "job not found", http.StatusNotFound)
		return
	}

	respondJSON(w, JobResponse{
		ID:     job.ID,
		Status: string(job.Status),
		Result: job.Result,
		Error:  job.Error,
	}, http.StatusOK)
}

func (h *Handler) ListJobs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	jobs := h.service.ListJobs()
	responses := make([]JobResponse, 0, len(jobs))
	for _, job := range jobs {
		responses = append(responses, JobResponse{
			ID:     job.ID,
			Status: string(job.Status),
			Result: job.Result,
			Error:  job.Error,
		})
	}
	respondJSON(w, responses, http.StatusOK)
}

func (h *Handler) CancelJob(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	jobID := extractJobID(r.URL.Path, "/jobs/")
	if jobID == "" {
		respondError(w, "job id is required", http.StatusBadRequest)
		return
	}

	jobID = strings.TrimSuffix(jobID, "/cancel")

	if err := h.service.CancelJob(jobID); err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message":"job cancellation initiated"}`))
}

func extractJobID(path, prefix string) string {
	if !strings.HasPrefix(path, prefix) {
		return ""
	}
	remaining := strings.TrimPrefix(path, prefix)
	parts := strings.Split(remaining, "/")
	if len(parts) > 0 && parts[0] != "" {
		return parts[0]
	}
	return ""
}

func respondJSON(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("json encode error: %v", err)
	}
}

func respondError(w http.ResponseWriter, message string, status int) {
	respondJSON(w, ErrorResponse{Error: message}, status)
}
