package domain

import "context"

// Repository abstracts dashboard data source for summary metrics.
type Repository interface {
	ListDashboardContracts(ctx context.Context) ([]Contract, error)
	ListDashboardTasks(ctx context.Context) ([]Task, error)
	ListDashboardSchedules(ctx context.Context) ([]Schedule, error)
	ListDashboardPayments(ctx context.Context) ([]Payment, error)
}
