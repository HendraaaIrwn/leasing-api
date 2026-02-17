package application

import (
	"context"
	"testing"

	"github.com/hendra/honda-api-v1/internal/dealer/domain"
	"github.com/hendra/honda-api-v1/internal/dealer/infrastructure/memory"
)

func newTestService() *Service {
	return NewService(memory.NewStore())
}

func TestService_ListMotors_FilterByStatus(t *testing.T) {
	svc := newTestService()
	status := "leased"
	items, total, err := svc.ListMotors(context.Background(), domain.MotorFilter{Status: &status}, 1, 20)
	if err != nil {
		t.Fatalf("list motors: %v", err)
	}
	if total == 0 || len(items) == 0 {
		t.Fatalf("expected filtered motor")
	}
	for _, item := range items {
		if item.StatusUnit != "leased" {
			t.Fatalf("unexpected status: %s", item.StatusUnit)
		}
	}
}

func TestService_CreateCustomer_Conflict(t *testing.T) {
	svc := newTestService()
	_, err := svc.CreateCustomer(context.Background(), CreateCustomerInput{
		NIK:         "3273010101010001",
		NamaLengkap: "Duplicate NIK",
		NoHP:        "080000000001",
	})
	if err == nil {
		t.Fatalf("expected conflict")
	}
}

func TestService_CreateMotorAsset_NotFound(t *testing.T) {
	svc := newTestService()
	_, err := svc.CreateMotorAsset(context.Background(), CreateMotorAssetInput{
		MotorID:  9999,
		FileName: "a.jpg",
		FileSize: 100,
		FileType: "jpg",
		FileURL:  "https://example.com/a.jpg",
	})
	if err == nil {
		t.Fatalf("expected not found")
	}
}
