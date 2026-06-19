package model_test

import (
	"testing"
	"mini-asm/internal/model"
)

func TestAssetValidation(t *testing.T) {
	tests := []struct {
		name    string
		asset   model.Asset
		wantErr bool
	}{
		{"valid domain", model.Asset{Name: "example.com", Type: model.TypeDomain}, false},
		{"valid ip", model.Asset{Name: "192.168.1.1", Type: model.TypeIP}, false},
		{"invalid type", model.Asset{Name: "test", Type: "invalid"}, true},
		{"empty name", model.Asset{Name: "", Type: model.TypeDomain}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.asset.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("got err=%v, wantErr=%v", err, tt.wantErr)
			}
		})
	}
}
