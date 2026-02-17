package domain

import "time"

const (
	ContractStatusDraft     = "draft"
	ContractStatusApproved  = "approved"
	ContractStatusActive    = "active"
	ContractStatusLate      = "late"
	ContractStatusPaidOff   = "paid_off"
	ContractStatusRepo      = "repo"
	ContractStatusCancelled = "cancelled"

	TaskStatusInProgress = "inprogress"
	TaskStatusCompleted  = "completed"
	TaskStatusCancelled  = "cancelled"

	TaskAttributeStatusInProgress = "inprogress"
	TaskAttributeStatusPending    = "pending"
	TaskAttributeStatusCompleted  = "completed"
	TaskAttributeStatusCancelled  = "cancelled"

	ScoringDecisionPreApproved  = "pre_approved"
	ScoringDecisionManualReview = "manual_review"
)

// LeasingProduct stores product configuration.
type LeasingProduct struct {
	ProductID   int64     `json:"product_id"`
	KodeProduk  string    `json:"kode_produk"`
	NamaProduk  string    `json:"nama_produk"`
	TenorBulan  int       `json:"tenor_bulan"`
	DPPersenMin float64   `json:"dp_persen_min"`
	DPPersenMax float64   `json:"dp_persen_max"`
	BungaFlat   float64   `json:"bunga_flat"`
	AdminFee    float64   `json:"admin_fee"`
	Asuransi    bool      `json:"asuransi"`
	CreatedAt   time.Time `json:"created_at"`
}

// TemplateTask defines workflow blueprint sourced from master data.
type TemplateTask struct {
	TetaID       int64     `json:"teta_id"`
	TetaName     string    `json:"teta_name"`
	TetaRoleID   int64     `json:"teta_role_id"`
	Description  *string   `json:"description,omitempty"`
	SequenceNo   int       `json:"sequence_no"`
	IsRequired   bool      `json:"is_required"`
	CallFunction *string   `json:"call_function,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TemplateTaskAttribute defines checklist blueprint per template task.
type TemplateTaskAttribute struct {
	TetatID       int64     `json:"tetat_id"`
	TetatName     string    `json:"tetat_name"`
	TetatTetaID   int64     `json:"tetat_teta_id"`
	Description   *string   `json:"description,omitempty"`
	IsRequired    bool      `json:"is_required"`
	AttributeType string    `json:"attribute_type"`
	CreatedAt     time.Time `json:"created_at"`
}

// MotorBasis contains minimum motor fields needed for simulation.
type MotorBasis struct {
	MotorID    int64
	HargaOTR   float64
	StatusUnit string
}

// MotorInfo stores motor fields exposed in contract detail.
type MotorInfo struct {
	MotorID     int64     `json:"motor_id"`
	Merk        string    `json:"merk"`
	MotorType   string    `json:"motor_type"`
	Tahun       int       `json:"tahun"`
	Warna       *string   `json:"warna,omitempty"`
	NomorRangka string    `json:"nomor_rangka"`
	NomorMesin  string    `json:"nomor_mesin"`
	CCMesin     *string   `json:"cc_mesin,omitempty"`
	NomorPolisi *string   `json:"nomor_polisi,omitempty"`
	StatusUnit  string    `json:"status_unit"`
	HargaOTR    float64   `json:"harga_otr"`
	MotorMotyID int64     `json:"motor_moty_id"`
	CreatedAt   time.Time `json:"created_at"`
}

// CustomerInfo stores customer fields exposed in contract detail.
type CustomerInfo struct {
	CustomerID   int64      `json:"customer_id"`
	NIK          string     `json:"nik"`
	NamaLengkap  string     `json:"nama_lengkap"`
	TanggalLahir *time.Time `json:"tanggal_lahir,omitempty"`
	NoHP         string     `json:"no_hp"`
	Email        *string    `json:"email,omitempty"`
	Pekerjaan    *string    `json:"pekerjaan,omitempty"`
	Perusahaan   *string    `json:"perusahaan,omitempty"`
	Salary       *float64   `json:"salary,omitempty"`
	LocationID   *int64     `json:"location_id,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// SimulationResult contains computed credit simulation output.
type SimulationResult struct {
	NilaiKendaraan  float64 `json:"nilai_kendaraan"`
	DPDibayar       float64 `json:"dp_dibayar"`
	DPPersen        float64 `json:"dp_persen"`
	PokokPinjaman   float64 `json:"pokok_pinjaman"`
	MarginTotal     float64 `json:"margin_total"`
	TotalPinjaman   float64 `json:"total_pinjaman"`
	CicilanPerBulan float64 `json:"cicilan_per_bulan"`
	TenorBulan      int     `json:"tenor_bulan"`
}

// Contract stores leasing contract aggregate.
type Contract struct {
	ContractID        int64      `json:"contract_id"`
	ContractNumber    *string    `json:"contract_number,omitempty"`
	RequestDate       time.Time  `json:"request_date"`
	TanggalAkad       *time.Time `json:"tanggal_akad,omitempty"`
	TanggalMulaiCicil *time.Time `json:"tanggal_mulai_cicil,omitempty"`
	TenorBulan        int        `json:"tenor_bulan"`
	NilaiKendaraan    float64    `json:"nilai_kendaraan"`
	DPDibayar         float64    `json:"dp_dibayar"`
	PokokPinjaman     float64    `json:"pokok_pinjaman"`
	TotalPinjaman     float64    `json:"total_pinjaman"`
	CicilanPerBulan   float64    `json:"cicilan_per_bulan"`
	Status            string     `json:"status"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	CustomerID        int64      `json:"customer_id"`
	MotorID           int64      `json:"motor_id"`
	ProductID         int64      `json:"product_id"`
	CreatedByUserID   int64      `json:"-"`
}

// ContractDocument stores document metadata.
type ContractDocument struct {
	LdocID     int64     `json:"ldoc_id"`
	FileName   string    `json:"file_name"`
	FileSize   float64   `json:"file_size"`
	FileType   string    `json:"file_type"`
	FileURL    string    `json:"file_url"`
	ContractID int64     `json:"contract_id"`
	CreatedAt  time.Time `json:"created_at"`
}

// LeasingTask stores operational task instance per contract.
type LeasingTask struct {
	TaskID          int64      `json:"task_id"`
	TaskName        string     `json:"task_name"`
	StartDate       *time.Time `json:"startdate,omitempty"`
	EndDate         *time.Time `json:"enddate,omitempty"`
	ActualStartDate *time.Time `json:"actual_startdate,omitempty"`
	ActualEndDate   *time.Time `json:"actual_enddate,omitempty"`
	Status          string     `json:"status"`
	ContractID      int64      `json:"contract_id"`
	RoleID          int64      `json:"role_id"`
	CreatedAt       time.Time  `json:"created_at"`
	SequenceNo      int        `json:"sequence_no"`
	CallFunction    *string    `json:"call_function,omitempty"`
}

// LeasingTaskAttribute stores checklist entry inside task.
type LeasingTaskAttribute struct {
	TasaID     int64     `json:"tasa_id"`
	TasaName   string    `json:"tasa_name"`
	TasaValue  *string   `json:"tasa_value,omitempty"`
	TasaStatus string    `json:"tasa_status"`
	TasaTaskID int64     `json:"tasa_task_id"`
	CreatedAt  time.Time `json:"created_at"`
}

// LeasingTaskWithAttributes is response shape for task list endpoint.
type LeasingTaskWithAttributes struct {
	LeasingTask
	Attributes []LeasingTaskAttribute `json:"attributes"`
}

// ContractDetail is response shape for contract detail endpoint.
type ContractDetail struct {
	Contract
	Customer  CustomerInfo       `json:"customer"`
	Motor     MotorInfo          `json:"motor"`
	Product   LeasingProduct     `json:"product"`
	Documents []ContractDocument `json:"documents"`
}

// ScoringStubResult stores scoring decision from stub service.
type ScoringStubResult struct {
	ContractID int64    `json:"contract_id"`
	Decision   string   `json:"decision"`
	Score      int      `json:"score"`
	Reasons    []string `json:"reasons"`
	Source     string   `json:"source"`
}
