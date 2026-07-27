package jobs

import (
	"sync"
	"time"

	"nl-to-sql-platform/backend/internal/models"
)

type Status string

const (
	StatusProcessing Status = "processing"
	StatusCompleted  Status = "completed"
	StatusFailed     Status = "failed"
)

type Job struct {
	ID         string
	Status     Status
	Stage      string
	Request    models.QueryRequest
	Result     *models.QueryResponse
	Error      string
	QueryLogID int
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type Store struct {
	mu   sync.RWMutex
	jobs map[string]*Job
}

func NewStore() *Store {
	return &Store{jobs: make(map[string]*Job)}
}

func (s *Store) Create(id string, req models.QueryRequest) *Job {
	s.mu.Lock()
	defer s.mu.Unlock()
	job := &Job{
		ID:        id,
		Status:    StatusProcessing,
		Stage:     "starting",
		Request:   req,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	s.jobs[id] = job
	return job
}

func (s *Store) Get(id string) (*Job, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	job, ok := s.jobs[id]
	return job, ok
}

func (s *Store) SetStage(id, stage string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if job, ok := s.jobs[id]; ok {
		job.Stage = stage
		job.UpdatedAt = time.Now()
	}
}

func (s *Store) Complete(id string, result *models.QueryResponse, logID int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if job, ok := s.jobs[id]; ok {
		job.Status = StatusCompleted
		job.Stage = "done"
		job.Result = result
		job.QueryLogID = logID
		job.UpdatedAt = time.Now()
	}
}

func (s *Store) Fail(id, errMsg string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if job, ok := s.jobs[id]; ok {
		job.Status = StatusFailed
		job.Stage = "failed"
		job.Error = errMsg
		job.UpdatedAt = time.Now()
	}
}

func (s *Store) ToResponse(job *Job) models.QueryJobResponse {
	resp := models.QueryJobResponse{
		JobID:      job.ID,
		Status:     string(job.Status),
		Stage:      job.Stage,
		QueryLogID: job.QueryLogID,
		Error:      job.Error,
	}
	if job.Result != nil {
		resp.Result = job.Result
	}
	return resp
}
