package application

import "github.com/hendra/honda-api-v1/internal/account/domain"

// LoginInput represents login payload.
type LoginInput struct {
	Identifier  string
	Password    *string
	PIN         *string
	LoginMethod string
}

// RefreshInput represents refresh payload.
type RefreshInput struct {
	RefreshToken string
}

// LogoutInput represents logout payload.
type LogoutInput struct {
	RefreshToken *string
}

// AuthTokenOutput represents login/refresh result.
type AuthTokenOutput struct {
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
	TokenType    string      `json:"token_type"`
	ExpiresIn    int         `json:"expires_in"`
	User         domain.User `json:"user"`
}

// CreateUserInput represents create user payload.
type CreateUserInput struct {
	Username    *string
	PhoneNumber string
	Email       *string
	FullName    string
	Password    *string
	PIN         *string
	IsActive    *bool
	RoleIDs     []int64
}

// UpdateUserInput represents update user payload.
type UpdateUserInput struct {
	UserID      int64
	Username    *string
	PhoneNumber *string
	Email       *string
	FullName    *string
	IsActive    *bool
}

// SetUserRolesInput represents set roles payload.
type SetUserRolesInput struct {
	UserID  int64
	RoleIDs []int64
}

// SetRolePermissionsInput represents set permissions payload.
type SetRolePermissionsInput struct {
	RoleID        int64
	PermissionIDs []int64
}

// CreateOAuthProviderInput represents create provider payload.
type CreateOAuthProviderInput struct {
	ProviderName string
	ClientID     string
	ClientSecret string
	RedirectURI  string
	IssuerURL    *string
	Active       *bool
}

// UpdateOAuthProviderInput represents provider update payload.
type UpdateOAuthProviderInput struct {
	ProviderID   int64
	ClientID     *string
	ClientSecret *string
	RedirectURI  *string
	IssuerURL    **string
	Active       *bool
}

// LinkOAuthInput represents oauth link payload.
type LinkOAuthInput struct {
	UserID      int64
	ProviderID  int64
	AuthCode    string
	RedirectURI string
}
