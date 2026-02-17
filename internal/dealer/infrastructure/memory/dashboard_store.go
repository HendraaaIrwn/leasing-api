package memory

import (
	"context"
	"sort"

	dashboarddomain "github.com/hendra/honda-api-v1/internal/dashboard/domain"
	financedomain "github.com/hendra/honda-api-v1/internal/finance/domain"
	leasingdomain "github.com/hendra/honda-api-v1/internal/leasing/domain"
)

// ListDashboardContracts returns all contracts for dashboard aggregation.
func (s *Store) ListDashboardContracts(_ context.Context) ([]dashboarddomain.Contract, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]dashboarddomain.Contract, 0, len(s.contracts))
	for _, item := range s.contracts {
		items = append(items, toDashboardContract(item))
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ContractID < items[j].ContractID })
	return items, nil
}

// ListDashboardTasks returns all tasks for dashboard aggregation.
func (s *Store) ListDashboardTasks(_ context.Context) ([]dashboarddomain.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]dashboarddomain.Task, 0, len(s.tasks))
	for _, item := range s.tasks {
		items = append(items, toDashboardTask(item))
	}
	sort.Slice(items, func(i, j int) bool { return items[i].TaskID < items[j].TaskID })
	return items, nil
}

// ListDashboardSchedules returns all schedules for dashboard aggregation.
func (s *Store) ListDashboardSchedules(_ context.Context) ([]dashboarddomain.Schedule, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]dashboarddomain.Schedule, 0, len(s.paymentSchedules))
	for _, item := range s.paymentSchedules {
		items = append(items, toDashboardSchedule(item))
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ScheduleID < items[j].ScheduleID })
	return items, nil
}

// ListDashboardPayments returns all payments for dashboard aggregation.
func (s *Store) ListDashboardPayments(_ context.Context) ([]dashboarddomain.Payment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]dashboarddomain.Payment, 0, len(s.payments))
	for _, item := range s.payments {
		items = append(items, toDashboardPayment(item))
	}
	sort.Slice(items, func(i, j int) bool { return items[i].PaymentID < items[j].PaymentID })
	return items, nil
}

func toDashboardContract(contract leasingdomain.Contract) dashboarddomain.Contract {
	return dashboarddomain.Contract{
		ContractID:      contract.ContractID,
		Status:          contract.Status,
		CreatedByUserID: contract.CreatedByUserID,
	}
}

func toDashboardTask(task leasingdomain.LeasingTask) dashboarddomain.Task {
	return dashboarddomain.Task{
		TaskID:     task.TaskID,
		ContractID: task.ContractID,
		RoleID:     task.RoleID,
		Status:     task.Status,
		SequenceNo: task.SequenceNo,
	}
}

func toDashboardSchedule(schedule financedomain.PaymentSchedule) dashboarddomain.Schedule {
	return dashboarddomain.Schedule{
		ScheduleID:       schedule.ScheduleID,
		ContractID:       schedule.ContractID,
		JatuhTempo:       schedule.JatuhTempo,
		StatusPembayaran: schedule.StatusPembayaran,
	}
}

func toDashboardPayment(payment financedomain.Payment) dashboarddomain.Payment {
	return dashboarddomain.Payment{
		PaymentID:    payment.PaymentID,
		ContractID:   payment.ContractID,
		TanggalBayar: payment.TanggalBayar,
		JumlahBayar:  payment.JumlahBayar,
	}
}
