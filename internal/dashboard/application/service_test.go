package application

import (
	"context"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/hendra/honda-api-v1/internal/dashboard/domain"
	"github.com/hendra/honda-api-v1/internal/dealer/infrastructure/memory"
	financeapp "github.com/hendra/honda-api-v1/internal/finance/application"
	leasingapp "github.com/hendra/honda-api-v1/internal/leasing/application"
)

func TestService_Summary_ComputesMetrics(t *testing.T) {
	repo := memory.NewStore()
	leasingSvc := leasingapp.NewService(repo)
	financeSvc := financeapp.NewService(repo)
	svc := NewService(repo)
	ctx := context.Background()

	contractID := createActiveContract(t, ctx, leasingSvc)
	startDate := todayUTC()
	idSuffix := time.Now().UnixNano()
	schedules, err := financeSvc.GenerateSchedules(ctx, financeapp.Actor{UserID: 6, Roles: []string{"FINANCE"}}, contractID, fmt.Sprintf("dashboard-sched-%d", idSuffix), financeapp.GenerateScheduleInput{
		StartDate: &startDate,
	})
	if err != nil {
		t.Fatalf("generate schedules: %v", err)
	}
	if len(schedules) == 0 {
		t.Fatalf("expected generated schedules")
	}

	paidAmount := schedules[0].TotalTagihan / 2
	_, err = financeSvc.RecordPayment(ctx, financeapp.Actor{UserID: 6, Roles: []string{"FINANCE"}}, fmt.Sprintf("dashboard-pay-%d", idSuffix), financeapp.CreatePaymentInput{
		NomorBukti:       fmt.Sprintf("DBPAY-%d", idSuffix),
		JumlahBayar:      paidAmount,
		TanggalBayar:     startDate,
		MetodePembayaran: "transfer",
		ContractID:       contractID,
	})
	if err != nil {
		t.Fatalf("record payment: %v", err)
	}

	result, err := svc.Summary(ctx, Actor{UserID: 2, Roles: []string{"ADMIN_CABANG"}})
	if err != nil {
		t.Fatalf("summary: %v", err)
	}
	if result.TotalContracts != 1 {
		t.Fatalf("expected total_contracts=1 got=%d", result.TotalContracts)
	}
	if result.ActiveContracts != 1 {
		t.Fatalf("expected active_contracts=1 got=%d", result.ActiveContracts)
	}
	if result.PendingTasks != 1 {
		t.Fatalf("expected pending_tasks=1 got=%d", result.PendingTasks)
	}
	if result.DueToday != 1 {
		t.Fatalf("expected due_today=1 got=%d", result.DueToday)
	}
	if result.OverdueContracts != 0 {
		t.Fatalf("expected overdue_contracts=0 got=%d", result.OverdueContracts)
	}
	if math.Abs(result.TotalCollectionToday-round2(paidAmount)) > 0.0001 {
		t.Fatalf("unexpected total_collection_today %.2f", result.TotalCollectionToday)
	}
}

func TestService_Summary_CustomerIsolation(t *testing.T) {
	repo := memory.NewStore()
	leasingSvc := leasingapp.NewService(repo)
	svc := NewService(repo)
	ctx := context.Background()

	_ = createActiveContract(t, ctx, leasingSvc)
	result, err := svc.Summary(ctx, Actor{UserID: 7, Roles: []string{"CUSTOMER"}})
	if err != nil {
		t.Fatalf("summary: %v", err)
	}
	if result != (domain.Summary{}) {
		t.Fatalf("expected empty summary for unrelated customer, got %+v", result)
	}
}

func createActiveContract(t *testing.T, ctx context.Context, leasingSvc *leasingapp.Service) int64 {
	t.Helper()

	created, err := leasingSvc.CreateContract(ctx, leasingapp.Actor{UserID: 3, Roles: []string{"SALES"}}, fmt.Sprintf("dashboard-lease-%d", time.Now().UnixNano()), leasingapp.CreateContractInput{
		CustomerID: 1,
		MotorID:    1,
		ProductID:  1,
		TenorBulan: 24,
		DPDibayar:  3000000,
	})
	if err != nil {
		t.Fatalf("create contract: %v", err)
	}
	_, err = leasingSvc.UpdateContractStatus(ctx, leasingapp.Actor{UserID: 2, Roles: []string{"ADMIN_CABANG"}}, created.ContractID, leasingapp.UpdateContractStatusInput{
		Status: "approved",
	})
	if err != nil {
		t.Fatalf("approve contract: %v", err)
	}
	active, err := leasingSvc.UpdateContractStatus(ctx, leasingapp.Actor{UserID: 6, Roles: []string{"FINANCE"}}, created.ContractID, leasingapp.UpdateContractStatusInput{
		Status: "active",
	})
	if err != nil {
		t.Fatalf("activate contract: %v", err)
	}
	return active.ContractID
}

func todayUTC() time.Time {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}
