package application

import "time"

// CreateMotorInput carries create motor payload.
type CreateMotorInput struct {
	Merk        *string
	MotorType   string
	Tahun       int
	Warna       *string
	NomorRangka string
	NomorMesin  string
	CCMesin     *string
	NomorPolisi *string
	StatusUnit  *string
	HargaOTR    float64
	MotorMotyID int64
}

// UpdateMotorInput carries patch motor payload.
type UpdateMotorInput struct {
	MotorID     int64
	Warna       *string
	NomorPolisi *string
	StatusUnit  *string
	HargaOTR    *float64
}

// CreateMotorAssetInput carries add asset payload.
type CreateMotorAssetInput struct {
	MotorID  int64
	FileName string
	FileSize float64
	FileType string
	FileURL  string
}

// CreateCustomerInput carries create customer payload.
type CreateCustomerInput struct {
	NIK          string
	NamaLengkap  string
	TanggalLahir *time.Time
	NoHP         string
	Email        *string
	Pekerjaan    *string
	Perusahaan   *string
	Salary       *float64
	LocationID   *int64
}
