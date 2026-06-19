package service

import (
	"errors"
	"mini-asm/internal/model"
	"mini-asm/internal/storage/memory"
	"strings"
	"testing"
	"time"
)

func TestStartIPScanCompletesAndStoresResult(t *testing.T) {
	store := memory.NewMemoryStorage()
	assetSvc := NewAssetService(store)
	scanSvc := NewScanService(store, store)

	asset, err := assetSvc.CreateAsset("127.0.0.1", model.TypeIP)
	if err != nil {
		t.Fatalf("CreateAsset returned error: %v", err)
	}

	job, err := scanSvc.StartScan(asset.ID, model.ScanTypeIP)
	if err != nil {
		t.Fatalf("StartScan returned error: %v", err)
	}

	job = waitForScan(t, scanSvc, job.ID)
	if job.Status != model.ScanStatusCompleted {
		t.Fatalf("expected completed scan, got %s: %s", job.Status, job.Error)
	}

	_, results, err := scanSvc.GetScanResults(job.ID)
	if err != nil {
		t.Fatalf("GetScanResults returned error: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if results[0].Data["ip_address"] != "127.0.0.1" {
		t.Fatalf("expected loopback IP result, got %#v", results[0].Data["ip_address"])
	}
}

func TestStartScanRejectsInvalidScanType(t *testing.T) {
	store := memory.NewMemoryStorage()
	assetSvc := NewAssetService(store)
	scanSvc := NewScanService(store, store)

	asset, err := assetSvc.CreateAsset("127.0.0.1", model.TypeIP)
	if err != nil {
		t.Fatalf("CreateAsset returned error: %v", err)
	}

	_, err = scanSvc.StartScan(asset.ID, "whois")
	if !errors.Is(err, model.ErrInvalidScanType) {
		t.Fatalf("expected ErrInvalidScanType, got %v", err)
	}
}

func TestSSLScanRejectedForIPAsset(t *testing.T) {
	store := memory.NewMemoryStorage()
	assetSvc := NewAssetService(store)
	scanSvc := NewScanService(store, store)

	asset, err := assetSvc.CreateAsset("127.0.0.1", model.TypeIP)
	if err != nil {
		t.Fatalf("CreateAsset returned error: %v", err)
	}

	_, err = scanSvc.StartScan(asset.ID, model.ScanTypeSSL)
	if !errors.Is(err, model.ErrScanNotAllowed) {
		t.Fatalf("expected ErrScanNotAllowed, got %v", err)
	}
}

func TestPortScanBlocksPublicIP(t *testing.T) {
	store := memory.NewMemoryStorage()
	assetSvc := NewAssetService(store)
	scanSvc := NewScanService(store, store)

	asset, err := assetSvc.CreateAsset("8.8.8.8", model.TypeIP)
	if err != nil {
		t.Fatalf("CreateAsset returned error: %v", err)
	}

	job, err := scanSvc.StartScan(asset.ID, model.ScanTypePort)
	if err != nil {
		t.Fatalf("StartScan returned error: %v", err)
	}

	job = waitForScan(t, scanSvc, job.ID)
	if job.Status != model.ScanStatusFailed {
		t.Fatalf("expected failed scan, got %s", job.Status)
	}
	if !strings.Contains(job.Error, model.ErrScanNotAllowed.Error()) {
		t.Fatalf("expected safety error, got %q", job.Error)
	}
}

func waitForScan(t *testing.T, svc *ScanService, jobID string) *model.ScanJob {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		job, err := svc.GetScanJob(jobID)
		if err != nil {
			t.Fatalf("GetScanJob returned error: %v", err)
		}
		if job.Status != model.ScanStatusPending && job.Status != model.ScanStatusRunning {
			return job
		}
		time.Sleep(10 * time.Millisecond)
	}

	job, _ := svc.GetScanJob(jobID)
	t.Fatalf("scan did not finish before timeout; last status=%s error=%s", job.Status, job.Error)
	return nil
}

func TestSSLScanReturnsValidCert(t *testing.T) {
	store := memory.NewMemoryStorage()
	svc := NewScanService(store, store)
	assetSvc := NewAssetService(store)

	asset, err := assetSvc.CreateAsset("google.com", model.TypeDomain)
	if err != nil {
		t.Fatalf("CreateAsset returned error: %v", err)
	}

	job, err := svc.StartScan(asset.ID, model.ScanTypeSSL)
	if err != nil {
		t.Fatalf("StartScan returned error: %v", err)
	}

	job = waitForScan(t, svc, job.ID)
	if job.Status != model.ScanStatusCompleted {
		t.Fatalf("expected completed scan, got %s: %s", job.Status, job.Error)
	}

	_, results, err := svc.GetScanResults(job.ID)
	if err != nil {
		t.Fatalf("GetScanResults returned error: %v", err)
	}
	if len(results) == 0 {
		t.Fatalf("expected at least 1 result")
	}
}

func TestTechScanReturnsHeaders(t *testing.T) {
	store := memory.NewMemoryStorage()
	svc := NewScanService(store, store)
	assetSvc := NewAssetService(store)

	asset, err := assetSvc.CreateAsset("google.com", model.TypeDomain)
	if err != nil {
		t.Fatalf("CreateAsset returned error: %v", err)
	}

	job, err := svc.StartScan(asset.ID, model.ScanTypeTech)
	if err != nil {
		t.Fatalf("StartScan returned error: %v", err)
	}

	job = waitForScan(t, svc, job.ID)
	if job.Status != model.ScanStatusCompleted && job.Status != model.ScanStatusPartial {
		t.Fatalf("expected completed or partial scan, got %s: %s", job.Status, job.Error)
	}

	_, results, err := svc.GetScanResults(job.ID)
	if err != nil {
		t.Fatalf("GetScanResults returned error: %v", err)
	}
	if len(results) == 0 {
		t.Fatalf("expected at least 1 result")
	}
}
