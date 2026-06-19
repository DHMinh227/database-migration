package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"time"
)

// HealthHandler handles health check requests
type HealthHandler struct {
	startTime time.Time
	db        *sql.DB
}

// NewHealthHandler creates a new health check handler
func NewHealthHandler(db *sql.DB) *HealthHandler {
	return &HealthHandler{
		startTime: time.Now(),
		db:        db,
	}
}

type DatabaseHealth struct {
	Status          string `json:"status"`
	OpenConnections int    `json:"open_connections"`
	InUse           int    `json:"in_use"`
	Idle            int    `json:"idle"`
	Error           string `json:"error,omitempty"`
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status    string         `json:"status"`
	Message   string         `json:"message"`
	Uptime    int64          `json:"uptime_seconds"`
	Timestamp time.Time      `json:"timestamp"`
	Database  DatabaseHealth `json:"database"`
}

// Check handles GET /health
func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request) {
	dbHealth := DatabaseHealth{Status: "not_configured"}
	statusCode := http.StatusOK

	if h.db != nil {
		stats := h.db.Stats()
		dbHealth = DatabaseHealth{
			Status:          "ok",
			OpenConnections: stats.OpenConnections,
			InUse:           stats.InUse,
			Idle:            stats.Idle,
		}

		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := h.db.PingContext(ctx); err != nil {
			dbHealth.Status = "error"
			dbHealth.Error = err.Error()
			statusCode = http.StatusServiceUnavailable
		}
	}

	response := HealthResponse{
		Status:    "ok",
		Message:   "Mini ASM service is running",
		Uptime:    int64(time.Since(h.startTime).Seconds()),
		Timestamp: time.Now(),
		Database:  dbHealth,
	}

	if dbHealth.Status == "error" {
		response.Status = "degraded"
		response.Message = "Mini ASM service is running but database health check failed"
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}

/*
🎓 NOTES:

Refactored từ Buổi 1:
- Buổi 1: Health check logic trong main.go
- Buổi 2: Extracted to separate handler

Benefits:
- Consistent with other handlers
- Can add more health checks (database, etc.) in Buổi 3
- Reusable and testable
*/
