package domain

import "time"

// Province stores province metadata.
type Province struct {
	ProvID   int64  `json:"prov_id"`
	ProvName string `json:"prov_name"`
}

// Kabupaten stores regency/city metadata.
type Kabupaten struct {
	KabID   int64  `json:"kab_id"`
	KabName string `json:"kab_name"`
	ProvID  int64  `json:"prov_id"`
}

// Kecamatan stores district metadata.
type Kecamatan struct {
	KecID   int64  `json:"kec_id"`
	KecName string `json:"kec_name"`
	KabID   int64  `json:"kab_id"`
}

// Kelurahan stores village metadata.
type Kelurahan struct {
	KelID   int64  `json:"kel_id"`
	KelName string `json:"kel_name"`
	KecID   int64  `json:"kec_id"`
}

// Location stores full address metadata.
type Location struct {
	LocationID    int64    `json:"location_id"`
	StreetAddress *string  `json:"street_address,omitempty"`
	PostalCode    *string  `json:"postal_code,omitempty"`
	Longitude     *float64 `json:"longitude,omitempty"`
	Latitude      *float64 `json:"latitude,omitempty"`
	KelID         *int64   `json:"kel_id,omitempty"`
}

// TemplateTask defines standard task in leasing workflow.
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

// TemplateTaskAttribute defines required checklist/input for a task.
type TemplateTaskAttribute struct {
	TetatID       int64     `json:"tetat_id"`
	TetatName     string    `json:"tetat_name"`
	TetatTetaID   int64     `json:"tetat_teta_id"`
	Description   *string   `json:"description,omitempty"`
	IsRequired    bool      `json:"is_required"`
	AttributeType string    `json:"attribute_type"`
	CreatedAt     time.Time `json:"created_at"`
}
