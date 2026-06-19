package service

import (
	"errors"
	"mini-asm/internal/model"
	"mini-asm/internal/storage/memory"
	"testing"
)

func TestCreateAssetSetsDefaults(t *testing.T) {
	store := memory.NewMemoryStorage()
	svc := NewAssetService(store)

	asset, err := svc.CreateAsset("example.com", model.TypeDomain)
	if err != nil {
		t.Fatalf("CreateAsset returned error: %v", err)
	}

	if asset.ID == "" {
		t.Fatal("expected generated asset ID")
	}
	if asset.Status != model.StatusActive {
		t.Fatalf("expected active status, got %q", asset.Status)
	}
	if asset.CreatedAt.IsZero() || asset.UpdatedAt.IsZero() {
		t.Fatal("expected timestamps to be set")
	}
}

func TestCreateAssetRejectsInvalidType(t *testing.T) {
	store := memory.NewMemoryStorage()
	svc := NewAssetService(store)

	_, err := svc.CreateAsset("example.com", "database")
	if !errors.Is(err, model.ErrInvalidType) {
		t.Fatalf("expected ErrInvalidType, got %v", err)
	}
}

func TestUpdateAssetPartialUpdate(t *testing.T) {
	store := memory.NewMemoryStorage()
	svc := NewAssetService(store)

	asset, err := svc.CreateAsset("example.com", model.TypeDomain)
	if err != nil {
		t.Fatalf("CreateAsset returned error: %v", err)
	}

	updated, err := svc.UpdateAsset(asset.ID, "", "", model.StatusInactive)
	if err != nil {
		t.Fatalf("UpdateAsset returned error: %v", err)
	}

	if updated.Name != "example.com" {
		t.Fatalf("expected name to remain unchanged, got %q", updated.Name)
	}
	if updated.Status != model.StatusInactive {
		t.Fatalf("expected inactive status, got %q", updated.Status)
	}
}
