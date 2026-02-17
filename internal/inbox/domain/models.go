package domain

import "time"

// Contract stores inbox-facing contract fields.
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
	CustomerID        int64      `json:"customer_id"`
	MotorID           int64      `json:"motor_id"`
	ProductID         int64      `json:"product_id"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	CreatedByUserID   int64      `json:"-"`
}

// Customer stores customer detail.
type Customer struct {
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

// Motor stores motor detail.
type Motor struct {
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

// Product stores leasing product detail.
type Product struct {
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

// Task stores contract workflow task.
type Task struct {
	TaskID          int64      `json:"task_id"`
	TaskName        string     `json:"task_name"`
	StartDate       *time.Time `json:"startdate,omitempty"`
	EndDate         *time.Time `json:"enddate,omitempty"`
	ActualStartDate *time.Time `json:"actual_startdate,omitempty"`
	ActualEndDate   *time.Time `json:"actual_enddate,omitempty"`
	Status          string     `json:"status"`
	ContractID      int64      `json:"contract_id"`
	RoleID          int64      `json:"role_id"`
	SequenceNo      int        `json:"sequence_no"`
	CallFunction    *string    `json:"call_function,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

// InboxItem stores list item for inbox tab.
type InboxItem struct {
	ContractID      int64     `json:"contract_id"`
	ContractNumber  *string   `json:"contract_number,omitempty"`
	CustomerName    string    `json:"customer_name"`
	MotorName       string    `json:"motor_name"`
	RequestDate     time.Time `json:"request_date"`
	Status          string    `json:"status"`
	CurrentTaskName *string   `json:"current_task_name,omitempty"`
}

// ContractProgress stores detail payload for progress screen.
type ContractProgress struct {
	Contract Contract `json:"contract"`
	Customer Customer `json:"customer"`
	Motor    Motor    `json:"motor"`
	Product  Product  `json:"product"`
	Tasks    []Task   `json:"tasks"`
}
