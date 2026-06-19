package handler

import (
	"encoding/json"
	"mini-asm/internal/model"
	"mini-asm/internal/service"
	"mini-asm/internal/storage/memory"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateAssetHandler(t *testing.T) {
	store := memory.NewMemoryStorage()
	assetSvc := service.NewAssetService(store)
	handler := NewAssetHandler(assetSvc)

	req := httptest.NewRequest(http.MethodPost, "/assets", strings.NewReader(`{"name":"example.com","type":"domain"}`))
	rec := httptest.NewRecorder()

	handler.CreateAsset(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var asset model.Asset
	if err := json.NewDecoder(rec.Body).Decode(&asset); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if asset.Name != "example.com" || asset.Type != model.TypeDomain {
		t.Fatalf("unexpected asset response: %#v", asset)
	}
}

func TestCreateAssetHandlerRejectsBadInput(t *testing.T) {
	store := memory.NewMemoryStorage()
	assetSvc := service.NewAssetService(store)
	handler := NewAssetHandler(assetSvc)

	req := httptest.NewRequest(http.MethodPost, "/assets", strings.NewReader(`{"name":"example.com","type":"bad"}`))
	rec := httptest.NewRecorder()

	handler.CreateAsset(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}
