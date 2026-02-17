package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hendra/honda-api-v1/internal/account/domain"
	"github.com/hendra/honda-api-v1/internal/platform/auth"
	"github.com/hendra/honda-api-v1/internal/platform/clock"
)

const (
	loginMethodPassword = "password"
	loginMethodPIN      = "pin"
)

// Service coordinates account use cases.
type Service struct {
	repo       domain.Repository
	refreshes  domain.RefreshTokenStore
	tokens     *auth.Service
	clock      clock.Clock
	accessTTL  time.Duration
	refreshTTL time.Duration
}

// NewService builds account use case service.
func NewService(
	repo domain.Repository,
	refreshes domain.RefreshTokenStore,
	tokens *auth.Service,
	clk clock.Clock,
	accessTTL time.Duration,
	refreshTTL time.Duration,
) *Service {
	return &Service{
		repo:       repo,
		refreshes:  refreshes,
		tokens:     tokens,
		clock:      clk,
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
	}
}

// Login authenticates user and issues access/refresh token.
func (s *Service) Login(ctx context.Context, input LoginInput) (AuthTokenOutput, error) {
	if input.Identifier == "" {
		return AuthTokenOutput{}, fmt.Errorf("identifier required: %w", domain.ErrValidation)
	}
	if input.LoginMethod != loginMethodPassword && input.LoginMethod != loginMethodPIN {
		return AuthTokenOutput{}, fmt.Errorf("invalid login method: %w", domain.ErrValidation)
	}

	user, err := s.repo.FindUserByIdentifier(ctx, input.Identifier)
	if err != nil {
		return AuthTokenOutput{}, fmt.Errorf("lookup user: %w", domain.ErrInvalidCredential)
	}

	now := s.clock.Now()
	if !user.IsActive {
		return AuthTokenOutput{}, domain.ErrUserInactive
	}
	if user.LockedUntil != nil && user.LockedUntil.After(now) {
		return AuthTokenOutput{}, domain.ErrUserLocked
	}

	if !s.isCredentialValid(user, input) {
		user.FailedAttempts++
		if user.FailedAttempts >= 5 {
			locked := now.Add(15 * time.Minute)
			user.LockedUntil = &locked
		}
		user.UpdatedAt = now
		_, _ = s.repo.UpdateUser(ctx, user)
		return AuthTokenOutput{}, domain.ErrInvalidCredential
	}

	user.FailedAttempts = 0
	user.LockedUntil = nil
	user.LastLogin = &now
	user.UpdatedAt = now
	updated, err := s.repo.UpdateUser(ctx, user)
	if err != nil {
		return AuthTokenOutput{}, fmt.Errorf("update login metadata: %w", err)
	}

	roles, permissions, err := s.repo.GetUserPermissions(ctx, updated.UserID)
	if err != nil {
		return AuthTokenOutput{}, fmt.Errorf("load permissions: %w", err)
	}

	access, refresh, err := s.generateTokens(updated.UserID, roles, permissions)
	if err != nil {
		return AuthTokenOutput{}, err
	}
	if err := s.refreshes.Save(ctx, refresh, updated.UserID); err != nil {
		return AuthTokenOutput{}, fmt.Errorf("save refresh token: %w", err)
	}

	updated.Roles = s.attachRoles(updated, roles)

	return AuthTokenOutput{
		AccessToken:  access,
		RefreshToken: refresh,
		TokenType:    "Bearer",
		ExpiresIn:    int(s.accessTTL.Seconds()),
		User:         updated,
	}, nil
}

// Refresh re-issues access and refresh token pair.
func (s *Service) Refresh(ctx context.Context, input RefreshInput) (AuthTokenOutput, error) {
	claims, err := s.tokens.Parse(strings.TrimSpace(input.RefreshToken))
	if err != nil {
		return AuthTokenOutput{}, domain.ErrUnauthorized
	}
	if claims.Typ != "refresh" {
		return AuthTokenOutput{}, domain.ErrUnauthorized
	}

	exists, err := s.refreshes.Exists(ctx, input.RefreshToken, claims.Sub)
	if err != nil {
		return AuthTokenOutput{}, fmt.Errorf("check refresh token: %w", err)
	}
	if !exists {
		return AuthTokenOutput{}, domain.ErrUnauthorized
	}

	user, err := s.repo.FindUserByID(ctx, claims.Sub)
	if err != nil {
		return AuthTokenOutput{}, domain.ErrUnauthorized
	}
	if !user.IsActive {
		return AuthTokenOutput{}, domain.ErrUnauthorized
	}

	roles, permissions, err := s.repo.GetUserPermissions(ctx, user.UserID)
	if err != nil {
		return AuthTokenOutput{}, fmt.Errorf("load permissions: %w", err)
	}

	access, refresh, err := s.generateTokens(user.UserID, roles, permissions)
	if err != nil {
		return AuthTokenOutput{}, err
	}
	if err := s.refreshes.Revoke(ctx, input.RefreshToken); err != nil {
		return AuthTokenOutput{}, fmt.Errorf("revoke refresh token: %w", err)
	}
	if err := s.refreshes.Save(ctx, refresh, user.UserID); err != nil {
		return AuthTokenOutput{}, fmt.Errorf("save refresh token: %w", err)
	}

	return AuthTokenOutput{
		AccessToken:  access,
		RefreshToken: refresh,
		TokenType:    "Bearer",
		ExpiresIn:    int(s.accessTTL.Seconds()),
		User:         user,
	}, nil
}

// Logout invalidates refresh token if present.
func (s *Service) Logout(ctx context.Context, input LogoutInput) error {
	if input.RefreshToken == nil || strings.TrimSpace(*input.RefreshToken) == "" {
		return nil
	}
	if err := s.refreshes.Revoke(ctx, *input.RefreshToken); err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}
	return nil
}

// Me returns current user profile.
func (s *Service) Me(ctx context.Context, userID int64) (domain.User, error) {
	user, err := s.repo.FindUserByID(ctx, userID)
	if err != nil {
		return domain.User{}, err
	}
	roles, _, err := s.repo.GetUserPermissions(ctx, user.UserID)
	if err != nil {
		return domain.User{}, err
	}
	user.Roles = s.attachRoles(user, roles)
	return user, nil
}

// MyContracts returns contracts tied to current user.
func (s *Service) MyContracts(ctx context.Context, userID int64, status *string, page, limit int) ([]domain.ContractSummary, int, error) {
	return s.repo.ListCustomerContracts(ctx, userID, status, page, limit)
}

// CreateUser creates a new user record.
func (s *Service) CreateUser(ctx context.Context, input CreateUserInput) (domain.User, error) {
	if input.PhoneNumber == "" || input.FullName == "" {
		return domain.User{}, fmt.Errorf("missing required field: %w", domain.ErrValidation)
	}

	now := s.clock.Now()
	active := true
	if input.IsActive != nil {
		active = *input.IsActive
	}

	user := domain.User{
		Username:    normalizeOptional(input.Username),
		PhoneNumber: input.PhoneNumber,
		Email:       normalizeOptional(input.Email),
		FullName:    input.FullName,
		IsActive:    active,
		CreatedAt:   now,
		UpdatedAt:   now,
		RoleIDs:     input.RoleIDs,
	}
	if input.Password != nil && *input.Password != "" {
		hash := hashSecret(*input.Password)
		user.PasswordHash = &hash
	}
	if input.PIN != nil && *input.PIN != "" {
		hash := hashSecret(*input.PIN)
		user.PinHash = &hash
	}

	created, err := s.repo.CreateUser(ctx, user)
	if err != nil {
		return domain.User{}, err
	}
	roles, _, err := s.repo.GetUserPermissions(ctx, created.UserID)
	if err == nil {
		created.Roles = s.attachRoles(created, roles)
	}
	return created, nil
}

// GetUser loads user by identifier.
func (s *Service) GetUser(ctx context.Context, userID int64) (domain.User, error) {
	user, err := s.repo.FindUserByID(ctx, userID)
	if err != nil {
		return domain.User{}, err
	}
	roles, _, err := s.repo.GetUserPermissions(ctx, userID)
	if err == nil {
		user.Roles = s.attachRoles(user, roles)
	}
	return user, nil
}

// UpdateUser applies mutable user fields.
func (s *Service) UpdateUser(ctx context.Context, input UpdateUserInput) (domain.User, error) {
	user, err := s.repo.FindUserByID(ctx, input.UserID)
	if err != nil {
		return domain.User{}, err
	}

	if input.Username != nil {
		user.Username = normalizeOptional(input.Username)
	}
	if input.PhoneNumber != nil && strings.TrimSpace(*input.PhoneNumber) != "" {
		user.PhoneNumber = strings.TrimSpace(*input.PhoneNumber)
	}
	if input.Email != nil {
		user.Email = normalizeOptional(input.Email)
	}
	if input.FullName != nil && strings.TrimSpace(*input.FullName) != "" {
		user.FullName = strings.TrimSpace(*input.FullName)
	}
	if input.IsActive != nil {
		user.IsActive = *input.IsActive
	}
	user.UpdatedAt = s.clock.Now()

	updated, err := s.repo.UpdateUser(ctx, user)
	if err != nil {
		return domain.User{}, err
	}
	roles, _, err := s.repo.GetUserPermissions(ctx, updated.UserID)
	if err == nil {
		updated.Roles = s.attachRoles(updated, roles)
	}
	return updated, nil
}

// SetUserRoles replaces user role mapping.
func (s *Service) SetUserRoles(ctx context.Context, input SetUserRolesInput) (domain.User, error) {
	if len(input.RoleIDs) == 0 {
		return domain.User{}, fmt.Errorf("role_ids required: %w", domain.ErrValidation)
	}
	updated, err := s.repo.SetUserRoles(ctx, input.UserID, input.RoleIDs)
	if err != nil {
		return domain.User{}, err
	}
	roles, _, err := s.repo.GetUserPermissions(ctx, updated.UserID)
	if err == nil {
		updated.Roles = s.attachRoles(updated, roles)
	}
	return updated, nil
}

// ListRoles returns all roles.
func (s *Service) ListRoles(ctx context.Context) ([]domain.Role, error) {
	return s.repo.ListRoles(ctx)
}

// ListPermissions returns all permissions.
func (s *Service) ListPermissions(ctx context.Context) ([]domain.Permission, error) {
	return s.repo.ListPermissions(ctx)
}

// GetRolePermissions returns role with attached permissions.
func (s *Service) GetRolePermissions(ctx context.Context, roleID int64) (domain.Role, []domain.Permission, error) {
	return s.repo.GetRolePermissions(ctx, roleID)
}

// SetRolePermissions updates mapping for role and permission.
func (s *Service) SetRolePermissions(ctx context.Context, input SetRolePermissionsInput) (domain.Role, []domain.Permission, error) {
	if len(input.PermissionIDs) == 0 {
		return domain.Role{}, nil, fmt.Errorf("permission_ids required: %w", domain.ErrValidation)
	}
	return s.repo.SetRolePermissions(ctx, input.RoleID, input.PermissionIDs)
}

// ListOAuthProviders returns provider list.
func (s *Service) ListOAuthProviders(ctx context.Context) ([]domain.OAuthProvider, error) {
	return s.repo.ListOAuthProviders(ctx)
}

// CreateOAuthProvider stores a provider configuration.
func (s *Service) CreateOAuthProvider(ctx context.Context, input CreateOAuthProviderInput) (domain.OAuthProvider, error) {
	if input.ProviderName == "" || input.ClientID == "" || input.ClientSecret == "" || input.RedirectURI == "" {
		return domain.OAuthProvider{}, fmt.Errorf("missing required field: %w", domain.ErrValidation)
	}
	active := true
	if input.Active != nil {
		active = *input.Active
	}
	now := s.clock.Now()
	provider := domain.OAuthProvider{
		ProviderName: input.ProviderName,
		ClientID:     input.ClientID,
		ClientSecret: input.ClientSecret,
		RedirectURI:  input.RedirectURI,
		IssuerURL:    normalizeOptional(input.IssuerURL),
		Active:       active,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	return s.repo.CreateOAuthProvider(ctx, provider)
}

// UpdateOAuthProvider mutates provider settings.
func (s *Service) UpdateOAuthProvider(ctx context.Context, input UpdateOAuthProviderInput) (domain.OAuthProvider, error) {
	providers, err := s.repo.ListOAuthProviders(ctx)
	if err != nil {
		return domain.OAuthProvider{}, err
	}
	var selected domain.OAuthProvider
	found := false
	for _, provider := range providers {
		if provider.ProviderID == input.ProviderID {
			selected = provider
			found = true
			break
		}
	}
	if !found {
		return domain.OAuthProvider{}, domain.ErrNotFound
	}

	if input.ClientID != nil {
		selected.ClientID = *input.ClientID
	}
	if input.ClientSecret != nil {
		selected.ClientSecret = *input.ClientSecret
	}
	if input.RedirectURI != nil {
		selected.RedirectURI = *input.RedirectURI
	}
	if input.IssuerURL != nil {
		selected.IssuerURL = *input.IssuerURL
	}
	if input.Active != nil {
		selected.Active = *input.Active
	}
	selected.UpdatedAt = s.clock.Now()
	return s.repo.UpdateOAuthProvider(ctx, selected)
}

// LinkOAuth stores relationship between user and oauth provider.
func (s *Service) LinkOAuth(ctx context.Context, input LinkOAuthInput) error {
	if input.ProviderID == 0 || input.UserID == 0 || input.AuthCode == "" || input.RedirectURI == "" {
		return fmt.Errorf("missing required field: %w", domain.ErrValidation)
	}
	if _, err := s.repo.FindUserByID(ctx, input.UserID); err != nil {
		return err
	}
	return s.repo.LinkOAuthProvider(ctx, input.UserID, input.ProviderID)
}

func (s *Service) generateTokens(userID int64, roles []string, permissions []string) (string, string, error) {
	access, err := s.tokens.Generate(auth.Claims{
		Sub:         userID,
		Roles:       roles,
		Permissions: permissions,
		Typ:         "access",
	}, s.accessTTL)
	if err != nil {
		return "", "", fmt.Errorf("generate access token: %w", err)
	}
	refresh, err := s.tokens.Generate(auth.Claims{
		Sub:         userID,
		Roles:       roles,
		Permissions: permissions,
		Typ:         "refresh",
	}, s.refreshTTL)
	if err != nil {
		return "", "", fmt.Errorf("generate refresh token: %w", err)
	}
	return access, refresh, nil
}

func (s *Service) isCredentialValid(user domain.User, input LoginInput) bool {
	switch input.LoginMethod {
	case loginMethodPassword:
		if input.Password == nil || user.PasswordHash == nil {
			return false
		}
		return compareHash(*input.Password, *user.PasswordHash)
	case loginMethodPIN:
		if input.PIN == nil || user.PinHash == nil {
			return false
		}
		return compareHash(*input.PIN, *user.PinHash)
	default:
		return false
	}
}

func (s *Service) attachRoles(user domain.User, roleNames []string) []domain.Role {
	roles, err := s.repo.ListRoles(context.Background())
	if err != nil {
		return nil
	}
	selected := make([]domain.Role, 0)
	for _, roleName := range roleNames {
		for _, role := range roles {
			if role.RoleName == roleName {
				selected = append(selected, role)
				break
			}
		}
	}
	return selected
}

func normalizeOptional(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func hashSecret(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func compareHash(raw, expected string) bool {
	return hashSecret(raw) == expected
}

// MapErrorToHTTP maps domain errors to HTTP status and code.
func MapErrorToHTTP(err error) (int, string) {
	switch {
	case err == nil:
		return 200, ""
	case errors.Is(err, domain.ErrUnauthorized), errors.Is(err, auth.ErrInvalidToken), errors.Is(err, auth.ErrExpiredToken):
		return 401, "UNAUTHORIZED"
	case errors.Is(err, domain.ErrForbidden):
		return 403, "FORBIDDEN"
	case errors.Is(err, domain.ErrNotFound):
		return 404, "NOT_FOUND"
	case errors.Is(err, domain.ErrConflict):
		return 409, "CONFLICT"
	case errors.Is(err, domain.ErrValidation):
		return 422, "VALIDATION_ERROR"
	case errors.Is(err, domain.ErrUserInactive):
		return 401, "USER_INACTIVE"
	case errors.Is(err, domain.ErrUserLocked):
		return 423, "USER_LOCKED"
	case errors.Is(err, domain.ErrInvalidCredential):
		return 401, "INVALID_CREDENTIAL"
	default:
		return 500, "INTERNAL_ERROR"
	}
}
