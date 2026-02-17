package domain

import "time"

const (
	ContractStatusApproved = "approved"
	ContractStatusActive   = "active"

	ScheduleStatusUnpaid  = "unpaid"
	ScheduleStatusPartial = "partial"
	ScheduleStatusPaid    = "paid"
	ScheduleStatusOverdue = "overdue"
)

// ContractBasis carries contract fields needed by finance use cases.
type ContractBasis struct {
	ContractID        int64
	TenorBulan        int
	PokokPinjaman     float64
	TotalPinjaman     float64
	CicilanPerBulan   float64
	Status            string
	TanggalAkad       *time.Time
	TanggalMulaiCicil *time.Time
	CreatedByUserID   int64
}

// PaymentSchedule stores angsuran details.
type PaymentSchedule struct {
	ScheduleID       int64      `json:"schedule_id"`
	AngsuranKe       int        `json:"angsuran_ke"`
	JatuhTempo       time.Time  `json:"jatuh_tempo"`
	Pokok            float64    `json:"pokok"`
	Margin           float64    `json:"margin"`
	TotalTagihan     float64    `json:"total_tagihan"`
	StatusPembayaran string     `json:"status_pembayaran"`
	TanggalBayar     *time.Time `json:"tanggal_bayar,omitempty"`
	ContractID       int64      `json:"contract_id"`
	CreatedAt        time.Time  `json:"created_at"`
}

// Payment stores posted payment record.
type Payment struct {
	PaymentID        int64     `json:"payment_id"`
	NomorBukti       string    `json:"nomor_bukti"`
	JumlahBayar      float64   `json:"jumlah_bayar"`
	TanggalBayar     time.Time `json:"tanggal_bayar"`
	MetodePembayaran string    `json:"metode_pembayaran"`
	Provider         *string   `json:"provider,omitempty"`
	ContractID       int64     `json:"contract_id"`
	ScheduleID       *int64    `json:"schedule_id,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

// PaymentAllocation stores internal split allocation per schedule.
type PaymentAllocation struct {
	PaymentID  int64
	ScheduleID int64
	Amount     float64
}
