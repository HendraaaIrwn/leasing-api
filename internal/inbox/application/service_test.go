package application

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/hendra/honda-api-v1/internal/dealer/infrastructure/memory"
	"github.com/hendra/honda-api-v1/internal/inbox/domain"
	leasingapp "github.com/hendra/honda-api-v1/internal/leasing/application"
)

func TestService_ListContracts_RequestTab(t *testing.T) {
	repo := memory.NewStore()
	leasingSvc := leasingapp.NewService(repo)
	svc := NewService(repo)
	ctx := context.Background()

	contractID := createDraftContract(t, ctx, leasingSvc)
	items, total, err := svc.ListContracts(ctx, Actor{UserID: 3, Roles: []string{"SALES"}}, "request", nil, 1, 20)
	if err != nil {
		t.Fatalf("list contracts: %v", err)
	}
	if total != 1 || len(items) != 1 {
		t.Fatalf("expected exactly one inbox item, total=%d len=%d", total, len(items))
	}
	if items[0].ContractID != contractID {
		t.Fatalf("unexpected contract id %d", items[0].ContractID)
	}
	if items[0].CurrentTaskName == nil || *items[0].CurrentTaskName == "" {
		t.Fatalf("expected current_task_name to be populated")
	}
}

func TestService_ListContracts_RoleOutOfScopeForbidden(t *testing.T) {
	repo := memory.NewStore()
	leasingSvc := leasingapp.NewService(repo)
	svc := NewService(repo)
	ctx := context.Background()

	_ = createDraftContract(t, ctx, leasingSvc)
	role := "FINANCE"
	_, _, err := svc.ListContracts(ctx, Actor{UserID: 3, Roles: []string{"SALES"}}, "request", &role, 1, 20)
	if err == nil || !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
}

func TestService_GetProgress_CustomerIsolation(t *testing.T) {
	repo := memory.NewStore()
	leasingSvc := leasingapp.NewService(repo)
	svc := NewService(repo)
	ctx := context.Background()

	contractID := createDraftContract(t, ctx, leasingSvc)
	_, err := svc.GetProgress(ctx, Actor{UserID: 7, Roles: []string{"CUSTOMER"}}, contractID)
	if err == nil || !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected forbidden for unrelated customer, got %v", err)
	}
}

func createDraftContract(t *testing.T, ctx context.Context, leasingSvc *leasingapp.Service) int64 {
	t.Helper()

	idempotencyKey := fmt.Sprintf("inbox-test-%d", time.Now().UnixNano())
	contract, err := leasingSvc.CreateContract(ctx, leasingapp.Actor{UserID: 3, Roles: []string{"SALES"}}, idempotencyKey, leasingapp.CreateContractInput{
		CustomerID: 1,
		MotorID:    1,
		ProductID:  1,
		TenorBulan: 24,
		DPDibayar:  3000000,
	})
	if err != nil {
		t.Fatalf("create contract: %v", err)
	}
	return contract.ContractID
}
