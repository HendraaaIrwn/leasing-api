package domain

import "time"

// User aggregates authentication and authorization identity data.
type User struct {
	UserID         int64      `json:"user_id"`
	Username       *string    `json:"username,omitempty"`
	PhoneNumber    string     `json:"phone_number"`
	Email          *string    `json:"email,omitempty"`
	FullName       string     `json:"full_name"`
	PasswordHash   *string    `json:"-"`
	PinHash        *string    `json:"-"`
	IsActive       bool       `json:"is_active"`
	LastLogin      *time.Time `json:"last_login,omitempty"`
	FailedAttempts int16      `json:"failed_attempts"`
	LockedUntil    *time.Time `json:"locked_until,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	RoleIDs        []int64    `json:"-"`
	Roles          []Role     `json:"roles,omitempty"`
}

// Role represents access role grouping permissions.
type Role struct {
	RoleID      int64   `json:"role_id"`
	RoleName    string  `json:"role_name"`
	Description *string `json:"description,omitempty"`
}

// Permission represents explicit capability.
type Permission struct {
	PermissionID   int64   `json:"permission_id"`
	PermissionType string  `json:"permission_type"`
	Description    *string `json:"description,omitempty"`
}

// OAuthProvider stores provider credentials metadata.
type OAuthProvider struct {
	ProviderID   int64     `json:"provider_id"`
	ProviderName string    `json:"provider_name"`
	ClientID     string    `json:"client_id"`
	ClientSecret string    `json:"-"`
	RedirectURI  string    `json:"redirect_uri"`
	IssuerURL    *string   `json:"issuer_url,omitempty"`
	Active       bool      `json:"active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// ContractSummary is a customer-facing summary payload for /me/contracts.
type ContractSummary struct {
	ContractID        int64     `json:"contract_id"`
	ContractNumber    *string   `json:"contract_number,omitempty"`
	RequestDate       time.Time `json:"request_date"`
	Status            string    `json:"status"`
	MotorName         string    `json:"motor_name"`
	CicilanPerBulan   float64   `json:"cicilan_per_bulan"`
	TenorBulan        int16     `json:"tenor_bulan"`
	OutstandingAmount float64   `json:"outstanding_amount"`
}

// OAuthLink stores temporary link relationship.
type OAuthLink struct {
	UserID     int64
	ProviderID int64
	CreatedAt  time.Time
}
