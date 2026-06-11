package worker

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

// Status reflects the worker lifecycle state.
type Status string

const (
	StatusRunning  Status = "running"
	StatusDraining Status = "draining"
)

// Health tracks worker liveness and is served at /healthz.
type Health struct {
	mu              sync.RWMutex
	status          Status
	queueConnected  bool
	lastProcessedAt time.Time
}

func NewHealth() *Health {
	return &Health{status: StatusRunning}
}

func (h *Health) SetStatus(s Status) {
	h.mu.Lock()
	h.status = s
	h.mu.Unlock()
}

func (h *Health) SetQueueConnected(ok bool) {
	h.mu.Lock()
	h.queueConnected = ok
	h.mu.Unlock()
}

// MarkProcessed records that a message was just handled.
func (h *Health) MarkProcessed() {
	h.mu.Lock()
	h.lastProcessedAt = time.Now()
	h.mu.Unlock()
}

type healthResponse struct {
	Status          Status     `json:"status"`
	QueueConnected  bool       `json:"queue_connected"`
	LastProcessedAt *time.Time `json:"last_processed_at"`
}

// Handler serves the health JSON. Returns 503 while draining.
func (h *Health) Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		h.mu.RLock()
		resp := healthResponse{Status: h.status, QueueConnected: h.queueConnected}
		if !h.lastProcessedAt.IsZero() {
			t := h.lastProcessedAt
			resp.LastProcessedAt = &t
		}
		draining := h.status == StatusDraining
		h.mu.RUnlock()

		w.Header().Set("Content-Type", "application/json")
		if draining {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		_ = json.NewEncoder(w).Encode(resp)
	}
}
