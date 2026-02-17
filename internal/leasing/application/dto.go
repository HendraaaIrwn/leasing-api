package application

import "time"

// Actor carries request identity context into application layer.
type Actor struct {
	UserID int64
	Roles  []string
}

// SimulationInput carries simulation request payload.
type SimulationInput struct {
	MotorID       int64
	ProductID     int64
	DPDibayar     float64
	TenorOverride *int
}

// CreateContractInput carries contract creation payload.
type CreateContractInput struct {
	CustomerID     int64
	MotorID        int64
	ProductID      int64
	RequestDate    *time.Time
	TenorBulan     int
	NilaiKendaraan float64
	DPDibayar      float64
}

// UpdateContractApplicationInput carries editable fields on draft contract.
type UpdateContractApplicationInput struct {
	MotorID    *int64
	ProductID  *int64
	TenorBulan *int
	DPDibayar  *float64
	Notes      *string
}

// ScoringStubInput carries scoring stub options.
type ScoringStubInput struct {
	ForceDecision *string
	Notes         *string
}

// UpdateContractStatusInput carries status transition request.
type UpdateContractStatusInput struct {
	Status string
	Reason *string
}

// CreateContractDocumentInput carries contract document metadata.
type CreateContractDocumentInput struct {
	FileName string
	FileSize float64
	FileType string
	FileURL  string
}

// UpdateTaskInput carries mutable task fields.
type UpdateTaskInput struct {
	Status          *string
	ActualStartDate *time.Time
	ActualEndDate   *time.Time
	CallFunction    *string
}

// CreateTaskAttributeInput carries task attribute payload.
type CreateTaskAttributeInput struct {
	TasaName   string
	TasaValue  *string
	TasaStatus *string
}
