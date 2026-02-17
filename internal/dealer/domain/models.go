package domain

import "time"

// MotorType represents master category for motor.
type MotorType struct {
	MotyID   int64  `json:"moty_id"`
	MotyName string `json:"moty_name"`
}

// MotorAsset stores associated files for a motor unit.
type MotorAsset struct {
	MoasID      int64     `json:"moas_id"`
	FileName    string    `json:"file_name"`
	FileSize    float64   `json:"file_size"`
	FileType    string    `json:"file_type"`
	FileURL     string    `json:"file_url"`
	MoasMotorID int64     `json:"moas_motor_id"`
	CreatedAt   time.Time `json:"created_at"`
}

// Motor stores unit inventory information.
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

// MotorDetail is motor payload including assets.
type MotorDetail struct {
	Motor
	Assets []MotorAsset `json:"assets"`
}

// Customer stores customer profile.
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

// MotorFilter is query filter for motor listing.
type MotorFilter struct {
	Q         *string
	MotorType *string
	Status    *string
	Year      *int
	MinPrice  *float64
	MaxPrice  *float64
}
