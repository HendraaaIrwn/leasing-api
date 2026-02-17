package domain

import "context"

// Repository abstracts account persistence.
type Repository interface {
	FindUserByIdentifier(ctx context.Context, identifier string) (User, error)
	FindUserByID(ctx context.Context, userID int64) (User, error)
	CreateUser(ctx context.Context, user User) (User, error)
	UpdateUser(ctx context.Context, user User) (User, error)
	SetUserRoles(ctx context.Context, userID int64, roleIDs []int64) (User, error)

	ListRoles(ctx context.Context) ([]Role, error)
	ListPermissions(ctx context.Context) ([]Permission, error)
	GetRolePermissions(ctx context.Context, roleID int64) (Role, []Permission, error)
	SetRolePermissions(ctx context.Context, roleID int64, permissionIDs []int64) (Role, []Permission, error)
	GetUserPermissions(ctx context.Context, userID int64) ([]string, []string, error)

	ListOAuthProviders(ctx context.Context) ([]OAuthProvider, error)
	CreateOAuthProvider(ctx context.Context, provider OAuthProvider) (OAuthProvider, error)
	UpdateOAuthProvider(ctx context.Context, provider OAuthProvider) (OAuthProvider, error)
	LinkOAuthProvider(ctx context.Context, userID, providerID int64) error

	ListCustomerContracts(ctx context.Context, userID int64, status *string, page, limit int) ([]ContractSummary, int, error)
}

// RefreshTokenStore tracks refresh token lifecycle.
type RefreshTokenStore interface {
	Save(ctx context.Context, refreshToken string, userID int64) error
	Exists(ctx context.Context, refreshToken string, userID int64) (bool, error)
	Revoke(ctx context.Context, refreshToken string) error
}
