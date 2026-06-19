package model

import "time"

const (
	ScanTypeIP   = "ip"
	ScanTypePort = "port"
	ScanTypeSSL  = "ssl"
	ScanTypeTech = "tech"
)

const (
	ScanStatusPending   = "pending"
	ScanStatusRunning   = "running"
	ScanStatusCompleted = "completed"
	ScanStatusFailed    = "failed"
	ScanStatusPartial   = "partial"
)

type ScanJob struct {
	ID        string     `json:"id"`
	AssetID   string     `json:"asset_id"`
	ScanType  string     `json:"scan_type"`
	Status    string     `json:"status"`
	StartedAt time.Time  `json:"started_at"`
	EndedAt   *time.Time `json:"ended_at"`
	Error     string     `json:"error"`
	Results   int        `json:"results"`
	CreatedAt time.Time  `json:"created_at"`
}

type ScanResult struct {
	ID        string                 `json:"id"`
	JobID     string                 `json:"job_id"`
	ScanType  string                 `json:"scan_type"`
	Data      map[string]interface{} `json:"data"`
	CreatedAt time.Time              `json:"created_at"`
}

func IsValidScanType(scanType string) bool {
	return scanType == ScanTypeIP ||
		scanType == ScanTypePort ||
		scanType == ScanTypeSSL ||
		scanType == ScanTypeTech
}
