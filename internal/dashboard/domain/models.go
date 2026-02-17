package domain

import "time"

// Contract stores fields needed by dashboard summary aggregation.
type Contract struct {
	ContractID      int64
	Status          string
	CreatedByUserID int64
}

// Task stores task fields used for pending task metric.
type Task struct {
	TaskID     int64
	ContractID int64
	RoleID     int64
	Status     string
	SequenceNo int
}

// Schedule stores due-date fields used for overdue and due-today metrics.
type Schedule struct {
	ScheduleID       int64
	ContractID       int64
	JatuhTempo       time.Time
	StatusPembayaran string
}

// Payment stores fields used for total collection metric.
type Payment struct {
	PaymentID    int64
	ContractID   int64
	TanggalBayar time.Time
	JumlahBayar  float64
}

// Summary is response payload for dashboard overview.
type Summary struct {
	TotalContracts       int     `json:"total_contracts"`
	ActiveContracts      int     `json:"active_contracts"`
	OverdueContracts     int     `json:"overdue_contracts"`
	PendingTasks         int     `json:"pending_tasks"`
	DueToday             int     `json:"due_today"`
	TotalCollectionToday float64 `json:"total_collection_today"`
}
