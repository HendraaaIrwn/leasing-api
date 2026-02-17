package application

import (
	"context"
	"errors"
	"testing"

	"github.com/hendra/honda-api-v1/internal/dealer/infrastructure/memory"
	"github.com/hendra/honda-api-v1/internal/leasing/domain"
)

func newLeasingService() *Service {
	repo := memory.NewStore()
	return NewService(repo)
}

func testActor(userID int64, roles ...string) Actor {
	return Actor{UserID: userID, Roles: roles}
}

func TestService_Simulate_Success(t *testing.T) {
	svc := newLeasingService()
	result, err := svc.Simulate(context.Background(), SimulationInput{
		MotorID:   1,
		ProductID: 1,
		DPDibayar: 3000000,
	})
	if err != nil {
		t.Fatalf("simulate: %v", err)
	}
	if result.TenorBulan != 24 {
		t.Fatalf("unexpected tenor: %d", result.TenorBulan)
	}
	if result.CicilanPerBulan <= 0 {
		t.Fatalf("invalid cicilan")
	}
}

func TestService_Simulate_RejectOutOfRangeDP(t *testing.T) {
	svc := newLeasingService()
	_, err := svc.Simulate(context.Background(), SimulationInput{
		MotorID:   1,
		ProductID: 1,
		DPDibayar: 1000,
	})
	if err == nil {
		t.Fatalf("expected validation error")
	}
}

func TestService_CreateContract_IdempotentAndBootstrapTask(t *testing.T) {
	svc := newLeasingService()
	ctx := context.Background()
	actor := testActor(3, "SALES")

	created, err := svc.CreateContract(ctx, actor, "phase5-idempo-001", CreateContractInput{
		CustomerID:     1,
		MotorID:        1,
		ProductID:      1,
		TenorBulan:     24,
		NilaiKendaraan: 1, // should be ignored: server calculates from motor OTR
		DPDibayar:      3000000,
	})
	if err != nil {
		t.Fatalf("create contract: %v", err)
	}
	if created.ContractID <= 0 {
		t.Fatalf("invalid contract id")
	}
	if created.NilaiKendaraan != 18975000 {
		t.Fatalf("expected server-side nilai_kendaraan from motor OTR, got %.2f", created.NilaiKendaraan)
	}

	tasks, err := svc.ListContractTasks(ctx, actor, created.ContractID)
	if err != nil {
		t.Fatalf("list tasks: %v", err)
	}
	if len(tasks) != 11 {
		t.Fatalf("expected 11 bootstrapped tasks, got %d", len(tasks))
	}

	replayed, err := svc.CreateContract(ctx, actor, "phase5-idempo-001", CreateContractInput{
		CustomerID: 2,
		MotorID:    2,
		ProductID:  2,
		TenorBulan: 12,
		DPDibayar:  5000000,
	})
	if err != nil {
		t.Fatalf("idempotent replay: %v", err)
	}
	if replayed.ContractID != created.ContractID {
		t.Fatalf("expected same contract id for same idempotency key")
	}
}

func TestService_UpdateContractApplication_OnlyDraft(t *testing.T) {
	svc := newLeasingService()
	ctx := context.Background()
	sales := testActor(3, "SALES")
	admin := testActor(2, "ADMIN_CABANG")

	created, err := svc.CreateContract(ctx, sales, "phase5-draft-001", CreateContractInput{
		CustomerID: 1,
		MotorID:    1,
		ProductID:  1,
		TenorBulan: 24,
		DPDibayar:  3000000,
	})
	if err != nil {
		t.Fatalf("create contract: %v", err)
	}

	_, err = svc.UpdateContractStatus(ctx, admin, created.ContractID, UpdateContractStatusInput{Status: domain.ContractStatusApproved})
	if err != nil {
		t.Fatalf("approve contract: %v", err)
	}

	_, err = svc.UpdateContractApplication(ctx, sales, created.ContractID, UpdateContractApplicationInput{
		DPDibayar: float64Ptr(3500000),
	})
	if err == nil {
		t.Fatalf("expected non-draft update to fail")
	}
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestService_UpdateContractStatus_TransitionGuard(t *testing.T) {
	svc := newLeasingService()
	ctx := context.Background()
	sales := testActor(3, "SALES")
	admin := testActor(2, "ADMIN_CABANG")
	finance := testActor(6, "FINANCE")

	created, err := svc.CreateContract(ctx, sales, "phase5-status-001", CreateContractInput{
		CustomerID: 1,
		MotorID:    1,
		ProductID:  1,
		TenorBulan: 24,
		DPDibayar:  3000000,
	})
	if err != nil {
		t.Fatalf("create contract: %v", err)
	}

	_, err = svc.UpdateContractStatus(ctx, sales, created.ContractID, UpdateContractStatusInput{Status: domain.ContractStatusApproved})
	if err == nil || !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected forbidden when sales approve contract, got %v", err)
	}

	approved, err := svc.UpdateContractStatus(ctx, admin, created.ContractID, UpdateContractStatusInput{Status: domain.ContractStatusApproved})
	if err != nil {
		t.Fatalf("approve by admin: %v", err)
	}
	if approved.Status != domain.ContractStatusApproved {
		t.Fatalf("expected status approved")
	}

	active, err := svc.UpdateContractStatus(ctx, finance, created.ContractID, UpdateContractStatusInput{Status: domain.ContractStatusActive})
	if err != nil {
		t.Fatalf("activate by finance: %v", err)
	}
	if active.Status != domain.ContractStatusActive {
		t.Fatalf("expected status active")
	}
}

func TestService_UpdateTask_RoleOwnerRule(t *testing.T) {
	svc := newLeasingService()
	ctx := context.Background()
	sales := testActor(3, "SALES")
	admin := testActor(2, "ADMIN_CABANG")

	created, err := svc.CreateContract(ctx, sales, "phase5-task-001", CreateContractInput{
		CustomerID: 1,
		MotorID:    1,
		ProductID:  1,
		TenorBulan: 24,
		DPDibayar:  3000000,
	})
	if err != nil {
		t.Fatalf("create contract: %v", err)
	}
	tasks, err := svc.ListContractTasks(ctx, sales, created.ContractID)
	if err != nil {
		t.Fatalf("list tasks: %v", err)
	}
	if len(tasks) == 0 {
		t.Fatalf("expected tasks")
	}

	first := tasks[0]
	updated, err := svc.UpdateTask(ctx, sales, first.TaskID, UpdateTaskInput{
		Status: strPtr(domain.TaskStatusCompleted),
	})
	if err != nil {
		t.Fatalf("owner complete task: %v", err)
	}
	if updated.Status != domain.TaskStatusCompleted {
		t.Fatalf("expected task completed")
	}

	second := tasks[1]
	_, err = svc.UpdateTask(ctx, sales, second.TaskID, UpdateTaskInput{
		Status: strPtr(domain.TaskStatusCancelled),
	})
	if err == nil || !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected forbidden cancel by non-admin, got %v", err)
	}

	cancelled, err := svc.UpdateTask(ctx, admin, second.TaskID, UpdateTaskInput{
		Status: strPtr(domain.TaskStatusCancelled),
	})
	if err != nil {
		t.Fatalf("admin cancel task: %v", err)
	}
	if cancelled.Status != domain.TaskStatusCancelled {
		t.Fatalf("expected task cancelled")
	}
}

func strPtr(v string) *string {
	return &v
}

func float64Ptr(v float64) *float64 {
	return &v
}
