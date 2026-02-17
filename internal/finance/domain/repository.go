package domain

import "context"

// Repository abstracts finance persistence for schedule/payment flows.
type Repository interface {
	FindContractBasisByID(ctx context.Context, contractID int64) (ContractBasis, error)

	FindScheduleGenerationContractByIdempotencyKey(ctx context.Context, key string) (int64, error)
	SaveScheduleGenerationIdempotencyKey(ctx context.Context, key string, contractID int64) error

	ListSchedulesByContractID(ctx context.Context, contractID int64) ([]PaymentSchedule, error)
	CreateSchedules(ctx context.Context, contractID int64, schedules []PaymentSchedule) ([]PaymentSchedule, error)
	FindScheduleByID(ctx context.Context, scheduleID int64) (PaymentSchedule, error)
	UpdateSchedule(ctx context.Context, schedule PaymentSchedule) (PaymentSchedule, error)

	FindPaymentByIdempotencyKey(ctx context.Context, key string) (Payment, error)
	SavePaymentIdempotencyKey(ctx context.Context, key string, paymentID int64) error
	FindPaymentByNomorBukti(ctx context.Context, nomorBukti string) (Payment, error)
	CreatePayment(ctx context.Context, payment Payment) (Payment, error)
	ListPaymentsByContractID(ctx context.Context, contractID int64) ([]Payment, error)

	CreatePaymentAllocations(ctx context.Context, paymentID int64, allocations []PaymentAllocation) error
	GetAllocatedTotalByScheduleID(ctx context.Context, scheduleID int64) (float64, error)
}
