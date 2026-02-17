package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/hendra/honda-api-v1/internal/dealer/infrastructure/memory"
	"github.com/hendra/honda-api-v1/internal/finance/domain"
	leasingapp "github.com/hendra/honda-api-v1/internal/leasing/application"
)

func newFinanceService() *Service {
	repo := memory.NewStore()
	return NewService(repo)
}

func TestService_GenerateSchedules_Idempotent(t *testing.T) {
	repo := memory.NewStore()
	leasingSvc := leasingapp.NewService(repo)
	financeSvc := NewService(repo)
	ctx := context.Background()

	contractID := createActiveContract(t, ctx, leasingSvc)

	start := parseDate(t, "2026-03-01")
	items, err := financeSvc.GenerateSchedules(ctx, Actor{UserID: 6, Roles: []string{"FINANCE"}}, contractID, "sched-idempo-001", GenerateScheduleInput{
		StartDate: &start,
	})
	if err != nil {
		t.Fatalf("generate schedules: %v", err)
	}
	if len(items) != 24 {
		t.Fatalf("expected 24 schedules, got %d", len(items))
	}
	if items[0].JatuhTempo.Format("2006-01-02") != "2026-03-01" {
		t.Fatalf("unexpected first due date: %s", items[0].JatuhTempo.Format("2006-01-02"))
	}

	replayed, err := financeSvc.GenerateSchedules(ctx, Actor{UserID: 6, Roles: []string{"FINANCE"}}, contractID, "sched-idempo-001", GenerateScheduleInput{
		StartDate: &start,
	})
	if err != nil {
		t.Fatalf("idempotent replay: %v", err)
	}
	if len(replayed) != len(items) {
		t.Fatalf("expected same schedule count on replay")
	}
	if replayed[0].ScheduleID != items[0].ScheduleID {
		t.Fatalf("expected same schedule entry on replay")
	}
}

func TestService_RecordPayment_OldestDueFirst(t *testing.T) {
	repo := memory.NewStore()
	leasingSvc := leasingapp.NewService(repo)
	financeSvc := NewService(repo)
	ctx := context.Background()

	contractID := createActiveContract(t, ctx, leasingSvc)
	start := parseDate(t, "2026-03-01")
	schedules, err := financeSvc.GenerateSchedules(ctx, Actor{UserID: 6, Roles: []string{"FINANCE"}}, contractID, "sched-idempo-002", GenerateScheduleInput{
		StartDate: &start,
	})
	if err != nil {
		t.Fatalf("generate schedules: %v", err)
	}
	if len(schedules) < 2 {
		t.Fatalf("expected at least 2 schedules")
	}

	targetAmount := schedules[0].TotalTagihan + (schedules[1].TotalTagihan / 2)
	payment, err := financeSvc.RecordPayment(ctx, Actor{UserID: 6, Roles: []string{"FINANCE"}}, "pay-idempo-001", CreatePaymentInput{
		NomorBukti:       "PAY-001",
		JumlahBayar:      targetAmount,
		TanggalBayar:     parseDate(t, "2026-03-01"),
		MetodePembayaran: "transfer",
		ContractID:       contractID,
	})
	if err != nil {
		t.Fatalf("record payment: %v", err)
	}
	if payment.PaymentID <= 0 {
		t.Fatalf("expected payment id")
	}

	updated, err := financeSvc.ListSchedules(ctx, Actor{UserID: 6, Roles: []string{"FINANCE"}}, contractID)
	if err != nil {
		t.Fatalf("list schedules: %v", err)
	}
	if updated[0].StatusPembayaran != "paid" {
		t.Fatalf("first schedule should be paid, got %s", updated[0].StatusPembayaran)
	}
	if updated[1].StatusPembayaran != "partial" {
		t.Fatalf("second schedule should be partial, got %s", updated[1].StatusPembayaran)
	}

	replayed, err := financeSvc.RecordPayment(ctx, Actor{UserID: 6, Roles: []string{"FINANCE"}}, "pay-idempo-001", CreatePaymentInput{
		NomorBukti:       "PAY-001-DUP",
		JumlahBayar:      targetAmount,
		TanggalBayar:     parseDate(t, "2026-03-02"),
		MetodePembayaran: "transfer",
		ContractID:       contractID,
	})
	if err != nil {
		t.Fatalf("replay payment idempotency: %v", err)
	}
	if replayed.PaymentID != payment.PaymentID {
		t.Fatalf("expected same payment id on replay")
	}
}

func TestService_ListSchedules_CustomerIsolation(t *testing.T) {
	repo := memory.NewStore()
	leasingSvc := leasingapp.NewService(repo)
	financeSvc := NewService(repo)
	ctx := context.Background()

	contractID := createActiveContract(t, ctx, leasingSvc)
	start := parseDate(t, "2026-03-01")
	_, err := financeSvc.GenerateSchedules(ctx, Actor{UserID: 6, Roles: []string{"FINANCE"}}, contractID, "sched-idempo-003", GenerateScheduleInput{
		StartDate: &start,
	})
	if err != nil {
		t.Fatalf("generate schedules: %v", err)
	}

	_, err = financeSvc.ListSchedules(ctx, Actor{UserID: 7, Roles: []string{"CUSTOMER"}}, contractID)
	if err == nil || !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected forbidden for unrelated customer, got %v", err)
	}
}

func createActiveContract(t *testing.T, ctx context.Context, leasingSvc *leasingapp.Service) int64 {
	t.Helper()

	created, err := leasingSvc.CreateContract(ctx, leasingapp.Actor{UserID: 3, Roles: []string{"SALES"}}, "lease-idempo-test-"+time.Now().Format("150405.000"), leasingapp.CreateContractInput{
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

func parseDate(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		t.Fatalf("parse date %s: %v", value, err)
	}
	return parsed.UTC()
}
