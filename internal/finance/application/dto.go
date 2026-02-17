package application

import "time"

// Actor carries request identity context into finance use cases.
type Actor struct {
	UserID int64
	Roles  []string
}

// GenerateScheduleInput carries schedule generation options.
type GenerateScheduleInput struct {
	StartDate *time.Time
}

// CreatePaymentInput carries payment posting payload.
type CreatePaymentInput struct {
	NomorBukti       string
	JumlahBayar      float64
	TanggalBayar     time.Time
	MetodePembayaran string
	Provider         *string
	ContractID       int64
	ScheduleID       *int64
}
