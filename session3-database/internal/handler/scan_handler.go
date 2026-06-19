package handler

import (
	"encoding/json"
	"mini-asm/internal/model"
	"mini-asm/internal/service"
	"net/http"
)

type ScanHandler struct {
	service *service.ScanService
}

func NewScanHandler(service *service.ScanService) *ScanHandler {
	return &ScanHandler{service: service}
}

type StartScanRequest struct {
	ScanType string `json:"scan_type"`
}

type ScanResultsResponse struct {
	JobID    string                   `json:"job_id"`
	ScanType string                   `json:"scan_type"`
	Status   string                   `json:"status"`
	Results  []map[string]interface{} `json:"results"`
}

func (h *ScanHandler) StartScan(w http.ResponseWriter, r *http.Request) {
	assetID := r.PathValue("id")
	if assetID == "" {
		RespondError(w, http.StatusBadRequest, "Asset ID is required")
		return
	}

	var req StartScanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	job, err := h.service.StartScan(assetID, req.ScanType)
	if err != nil {
		RespondError(w, mapErrorToStatus(err), err.Error())
		return
	}

	RespondJSON(w, http.StatusAccepted, job)
}

func (h *ScanHandler) GetScanJob(w http.ResponseWriter, r *http.Request) {
	jobID := r.PathValue("id")
	if jobID == "" {
		RespondError(w, http.StatusBadRequest, "Scan job ID is required")
		return
	}

	job, err := h.service.GetScanJob(jobID)
	if err != nil {
		RespondError(w, mapErrorToStatus(err), err.Error())
		return
	}

	RespondJSON(w, http.StatusOK, job)
}

func (h *ScanHandler) GetScanResults(w http.ResponseWriter, r *http.Request) {
	jobID := r.PathValue("id")
	if jobID == "" {
		RespondError(w, http.StatusBadRequest, "Scan job ID is required")
		return
	}

	job, results, err := h.service.GetScanResults(jobID)
	if err != nil {
		RespondError(w, mapErrorToStatus(err), err.Error())
		return
	}

	payloads := make([]map[string]interface{}, 0, len(results))
	for _, result := range results {
		payloads = append(payloads, result.Data)
	}

	RespondJSON(w, http.StatusOK, ScanResultsResponse{
		JobID:    job.ID,
		ScanType: job.ScanType,
		Status:   job.Status,
		Results:  payloads,
	})
}

func (h *ScanHandler) ListAssetScans(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		RespondError(w, http.StatusBadRequest, "Asset ID is required")
		return
	}

	jobs, err := h.service.ListScansByAsset(id)
	if err != nil {
		RespondError(w, mapErrorToStatus(err), err.Error())
		return
	}

	RespondJSON(w, http.StatusOK, jobs)
}

func (h *ScanHandler) ListAssetResults(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		RespondError(w, http.StatusBadRequest, "Asset ID is required")
		return
	}

	results, err := h.service.ListResultsByAsset(id)
	if err != nil {
		RespondError(w, mapErrorToStatus(err), err.Error())
		return
	}

	payloads := make([]map[string]interface{}, 0, len(results))
	for _, result := range results {
		payloads = append(payloads, result.Data)
	}

	RespondJSON(w, http.StatusOK, payloads)
}

func isScanError(err error) bool {
	return err == model.ErrInvalidScanType || err == model.ErrScanNotAllowed
}
