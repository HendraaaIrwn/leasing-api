package memory

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/hendra/honda-api-v1/internal/account/domain"
)

// Store implements account repository and refresh token store in memory.
type Store struct {
	mu sync.RWMutex

	nextUserID     int64
	nextProviderID int64

	users           map[int64]domain.User
	usersByPhone    map[string]int64
	usersByEmail    map[string]int64
	usersByUsername map[string]int64

	roles             map[int64]domain.Role
	rolesByName       map[string]int64
	permissions       map[int64]domain.Permission
	permissionsByType map[string]int64
	rolePermissions   map[int64]map[int64]struct{}
	userRoles         map[int64]map[int64]struct{}

	oauthProviders map[int64]domain.OAuthProvider
	oauthByName    map[string]int64
	oauthLinks     map[int64]map[int64]struct{}

	refreshTokens   map[string]int64
	contractsByUser map[int64][]domain.ContractSummary
}

// NewStore creates in-memory store preloaded with seed data.
func NewStore() *Store {
	s := &Store{
		nextUserID:        1,
		nextProviderID:    1,
		users:             make(map[int64]domain.User),
		usersByPhone:      make(map[string]int64),
		usersByEmail:      make(map[string]int64),
		usersByUsername:   make(map[string]int64),
		roles:             make(map[int64]domain.Role),
		rolesByName:       make(map[string]int64),
		permissions:       make(map[int64]domain.Permission),
		permissionsByType: make(map[string]int64),
		rolePermissions:   make(map[int64]map[int64]struct{}),
		userRoles:         make(map[int64]map[int64]struct{}),
		oauthProviders:    make(map[int64]domain.OAuthProvider),
		oauthByName:       make(map[string]int64),
		oauthLinks:        make(map[int64]map[int64]struct{}),
		refreshTokens:     make(map[string]int64),
		contractsByUser:   make(map[int64][]domain.ContractSummary),
	}
	s.seed()
	return s
}

func (s *Store) seed() {
	now := time.Now().UTC()

	roles := []string{"SUPER_ADMIN", "ADMIN_CABANG", "SALES", "SURVEYOR", "COLLECTION", "FINANCE", "CUSTOMER", "SYSTEM"}
	for idx, name := range roles {
		id := int64(idx + 1)
		description := name + " role"
		s.roles[id] = domain.Role{RoleID: id, RoleName: name, Description: &description}
		s.rolesByName[name] = id
	}

	permTypes := []string{
		domain.PermissionViewDashboard,
		domain.PermissionViewContract,
		domain.PermissionCreateContract,
		domain.PermissionApproveContract,
		domain.PermissionViewSurvey,
		domain.PermissionCreateSurvey,
		domain.PermissionViewPayment,
		domain.PermissionRecordPayment,
		domain.PermissionManageUser,
		domain.PermissionManageOAuth,
		domain.PermissionExportReport,
		domain.PermissionSendNotif,
	}
	for idx, p := range permTypes {
		id := int64(idx + 1)
		description := p + " permission"
		s.permissions[id] = domain.Permission{PermissionID: id, PermissionType: p, Description: &description}
		s.permissionsByType[p] = id
	}

	// map permissions per role.
	s.setRolePermissionsByType("SUPER_ADMIN", permTypes)
	s.setRolePermissionsByType("ADMIN_CABANG", []string{
		domain.PermissionViewDashboard,
		domain.PermissionViewContract,
		domain.PermissionCreateContract,
		domain.PermissionApproveContract,
		domain.PermissionViewSurvey,
		domain.PermissionCreateSurvey,
		domain.PermissionViewPayment,
		domain.PermissionRecordPayment,
		domain.PermissionManageUser,
		domain.PermissionExportReport,
		domain.PermissionSendNotif,
	})
	s.setRolePermissionsByType("SALES", []string{
		domain.PermissionViewDashboard,
		domain.PermissionViewContract,
		domain.PermissionCreateContract,
		domain.PermissionViewPayment,
		domain.PermissionExportReport,
	})
	s.setRolePermissionsByType("SURVEYOR", []string{
		domain.PermissionViewDashboard,
		domain.PermissionViewContract,
		domain.PermissionViewSurvey,
		domain.PermissionCreateSurvey,
	})
	s.setRolePermissionsByType("COLLECTION", []string{
		domain.PermissionViewDashboard,
		domain.PermissionViewContract,
		domain.PermissionViewPayment,
		domain.PermissionRecordPayment,
	})
	s.setRolePermissionsByType("FINANCE", []string{
		domain.PermissionViewDashboard,
		domain.PermissionViewContract,
		domain.PermissionViewPayment,
		domain.PermissionRecordPayment,
		domain.PermissionExportReport,
	})
	s.setRolePermissionsByType("CUSTOMER", []string{
		domain.PermissionViewDashboard,
		domain.PermissionViewContract,
		domain.PermissionViewPayment,
	})
	s.setRolePermissionsByType("SYSTEM", []string{
		domain.PermissionSendNotif,
		domain.PermissionExportReport,
	})

	seedUsers := []struct {
		Phone string
		Email string
		Name  string
		PIN   string
		Roles []string
	}{
		{"+6281212345678", "superadmin@leasingbdg.id", "Andi - Super Admin", "123456", []string{"SUPER_ADMIN"}},
		{"+6281556789123", "adminbdg@leasingbdg.id", "Budi Admin - Admin Cabang", "654321", []string{"ADMIN_CABANG", "SUPER_ADMIN"}},
		{"+6281788990011", "sales1@leasingbdg.id", "Ani Sales - Marketing", "112233", []string{"SALES"}},
		{"+6282198765432", "surveyor1@leasingbdg.id", "Dedi Surveyor - Lapangan", "445566", []string{"SURVEYOR"}},
		{"+6285712345678", "collection@leasingbdg.id", "Asep Collection", "778899", []string{"COLLECTION"}},
		{"+6289612345678", "finance@leasingbdg.id", "Rina Finance", "990011", []string{"FINANCE"}},
		{"+6281314151617", "kangdian@gmail.com", "Kang Dian - Customer", "121212", []string{"CUSTOMER"}},
		{"+621", "system@leasingbdg.id", "System", "", []string{"SYSTEM"}},
	}

	for _, seed := range seedUsers {
		email := seed.Email
		user := domain.User{
			UserID:      s.nextUserID,
			PhoneNumber: seed.Phone,
			Email:       &email,
			FullName:    seed.Name,
			IsActive:    true,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		if seed.PIN != "" {
			h := hash(seed.PIN)
			user.PinHash = &h
		}
		s.users[user.UserID] = user
		s.usersByPhone[user.PhoneNumber] = user.UserID
		s.usersByEmail[strings.ToLower(seed.Email)] = user.UserID
		s.userRoles[user.UserID] = make(map[int64]struct{})
		for _, roleName := range seed.Roles {
			roleID := s.rolesByName[roleName]
			s.userRoles[user.UserID][roleID] = struct{}{}
		}
		s.nextUserID++
	}

	issuerGoogle := "https://accounts.google.com"
	issuerApple := "https://appleid.apple.com"
	s.createSeedProvider(domain.OAuthProvider{
		ProviderName: "google",
		ClientID:     "google-client-id",
		ClientSecret: "google-client-secret",
		RedirectURI:  "https://api.leasingbdg.id/auth/google/callback",
		IssuerURL:    &issuerGoogle,
		Active:       true,
		CreatedAt:    now,
		UpdatedAt:    now,
	})
	s.createSeedProvider(domain.OAuthProvider{
		ProviderName: "apple",
		ClientID:     "apple-client-id",
		ClientSecret: "apple-client-secret",
		RedirectURI:  "https://api.leasingbdg.id/auth/apple/callback",
		IssuerURL:    &issuerApple,
		Active:       true,
		CreatedAt:    now,
		UpdatedAt:    now,
	})

	contractNo := "KTR-2026-001"
	s.contractsByUser[7] = []domain.ContractSummary{
		{
			ContractID:        1,
			ContractNumber:    &contractNo,
			RequestDate:       now,
			Status:            "active",
			MotorName:         "Honda Beat 2026 Hitam",
			CicilanPerBulan:   779166,
			TenorBulan:        24,
			OutstandingAmount: 17920818,
		},
	}
}

func (s *Store) createSeedProvider(provider domain.OAuthProvider) {
	provider.ProviderID = s.nextProviderID
	s.oauthProviders[provider.ProviderID] = provider
	s.oauthByName[provider.ProviderName] = provider.ProviderID
	s.nextProviderID++
}

func (s *Store) setRolePermissionsByType(roleName string, permTypes []string) {
	roleID := s.rolesByName[roleName]
	if s.rolePermissions[roleID] == nil {
		s.rolePermissions[roleID] = make(map[int64]struct{})
	}
	for _, pt := range permTypes {
		pid := s.permissionsByType[pt]
		s.rolePermissions[roleID][pid] = struct{}{}
	}
}

// FindUserByIdentifier searches user by phone, email, or username.
func (s *Store) FindUserByIdentifier(_ context.Context, identifier string) (domain.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	id, ok := s.usersByPhone[identifier]
	if !ok {
		id, ok = s.usersByEmail[strings.ToLower(identifier)]
	}
	if !ok {
		id, ok = s.usersByUsername[strings.ToLower(identifier)]
	}
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	return cloneUser(s.users[id]), nil
}

// FindUserByID loads user by id.
func (s *Store) FindUserByID(_ context.Context, userID int64) (domain.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, ok := s.users[userID]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	return cloneUser(user), nil
}

// CreateUser persists a new user.
func (s *Store) CreateUser(_ context.Context, user domain.User) (domain.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.usersByPhone[user.PhoneNumber]; exists {
		return domain.User{}, domain.ErrConflict
	}
	if user.Email != nil {
		if _, exists := s.usersByEmail[strings.ToLower(*user.Email)]; exists {
			return domain.User{}, domain.ErrConflict
		}
	}
	if user.Username != nil {
		if _, exists := s.usersByUsername[strings.ToLower(*user.Username)]; exists {
			return domain.User{}, domain.ErrConflict
		}
	}

	user.UserID = s.nextUserID
	s.nextUserID++
	s.users[user.UserID] = cloneUser(user)
	s.usersByPhone[user.PhoneNumber] = user.UserID
	if user.Email != nil {
		s.usersByEmail[strings.ToLower(*user.Email)] = user.UserID
	}
	if user.Username != nil {
		s.usersByUsername[strings.ToLower(*user.Username)] = user.UserID
	}

	s.userRoles[user.UserID] = make(map[int64]struct{})
	for _, roleID := range user.RoleIDs {
		if _, ok := s.roles[roleID]; ok {
			s.userRoles[user.UserID][roleID] = struct{}{}
		}
	}

	return cloneUser(user), nil
}

// UpdateUser updates mutable user record.
func (s *Store) UpdateUser(_ context.Context, user domain.User) (domain.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	current, ok := s.users[user.UserID]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}

	if current.PhoneNumber != user.PhoneNumber {
		if _, exists := s.usersByPhone[user.PhoneNumber]; exists {
			return domain.User{}, domain.ErrConflict
		}
		delete(s.usersByPhone, current.PhoneNumber)
		s.usersByPhone[user.PhoneNumber] = user.UserID
	}

	if !equalOpt(current.Email, user.Email) {
		if user.Email != nil {
			if owner, exists := s.usersByEmail[strings.ToLower(*user.Email)]; exists && owner != user.UserID {
				return domain.User{}, domain.ErrConflict
			}
		}
		if current.Email != nil {
			delete(s.usersByEmail, strings.ToLower(*current.Email))
		}
		if user.Email != nil {
			s.usersByEmail[strings.ToLower(*user.Email)] = user.UserID
		}
	}

	if !equalOpt(current.Username, user.Username) {
		if user.Username != nil {
			if owner, exists := s.usersByUsername[strings.ToLower(*user.Username)]; exists && owner != user.UserID {
				return domain.User{}, domain.ErrConflict
			}
		}
		if current.Username != nil {
			delete(s.usersByUsername, strings.ToLower(*current.Username))
		}
		if user.Username != nil {
			s.usersByUsername[strings.ToLower(*user.Username)] = user.UserID
		}
	}

	s.users[user.UserID] = cloneUser(user)
	return cloneUser(user), nil
}

// SetUserRoles replaces user role list.
func (s *Store) SetUserRoles(_ context.Context, userID int64, roleIDs []int64) (domain.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, ok := s.users[userID]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}

	s.userRoles[userID] = make(map[int64]struct{})
	for _, roleID := range roleIDs {
		if _, ok := s.roles[roleID]; ok {
			s.userRoles[userID][roleID] = struct{}{}
		}
	}

	return cloneUser(user), nil
}

// ListRoles returns available roles.
func (s *Store) ListRoles(_ context.Context) ([]domain.Role, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]domain.Role, 0, len(s.roles))
	for _, role := range s.roles {
		items = append(items, role)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].RoleID < items[j].RoleID })
	return items, nil
}

// ListPermissions returns available permissions.
func (s *Store) ListPermissions(_ context.Context) ([]domain.Permission, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]domain.Permission, 0, len(s.permissions))
	for _, permission := range s.permissions {
		items = append(items, permission)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].PermissionID < items[j].PermissionID })
	return items, nil
}

// GetRolePermissions returns role and its permissions.
func (s *Store) GetRolePermissions(_ context.Context, roleID int64) (domain.Role, []domain.Permission, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	role, ok := s.roles[roleID]
	if !ok {
		return domain.Role{}, nil, domain.ErrNotFound
	}

	perms := make([]domain.Permission, 0)
	for permID := range s.rolePermissions[roleID] {
		if perm, ok := s.permissions[permID]; ok {
			perms = append(perms, perm)
		}
	}
	sort.Slice(perms, func(i, j int) bool { return perms[i].PermissionID < perms[j].PermissionID })
	return role, perms, nil
}

// SetRolePermissions updates role->permission mapping.
func (s *Store) SetRolePermissions(_ context.Context, roleID int64, permissionIDs []int64) (domain.Role, []domain.Permission, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	role, ok := s.roles[roleID]
	if !ok {
		return domain.Role{}, nil, domain.ErrNotFound
	}
	set := make(map[int64]struct{})
	for _, permissionID := range permissionIDs {
		if _, exists := s.permissions[permissionID]; exists {
			set[permissionID] = struct{}{}
		}
	}
	s.rolePermissions[roleID] = set

	perms := make([]domain.Permission, 0, len(set))
	for permissionID := range set {
		perms = append(perms, s.permissions[permissionID])
	}
	sort.Slice(perms, func(i, j int) bool { return perms[i].PermissionID < perms[j].PermissionID })
	return role, perms, nil
}

// GetUserPermissions resolves role names and permission types for a user.
func (s *Store) GetUserPermissions(_ context.Context, userID int64) ([]string, []string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, ok := s.users[userID]; !ok {
		return nil, nil, domain.ErrNotFound
	}
	roleSet := s.userRoles[userID]
	roleNames := make([]string, 0, len(roleSet))
	permTypes := make(map[string]struct{})

	for roleID := range roleSet {
		role, ok := s.roles[roleID]
		if !ok {
			continue
		}
		roleNames = append(roleNames, role.RoleName)
		for permissionID := range s.rolePermissions[roleID] {
			permission, ok := s.permissions[permissionID]
			if ok {
				permTypes[permission.PermissionType] = struct{}{}
			}
		}
	}
	if len(roleNames) == 0 {
		roleNames = append(roleNames, "CUSTOMER")
	}
	sort.Strings(roleNames)

	permissions := make([]string, 0, len(permTypes))
	for p := range permTypes {
		permissions = append(permissions, p)
	}
	sort.Strings(permissions)

	return roleNames, permissions, nil
}

// ListOAuthProviders returns oauth providers.
func (s *Store) ListOAuthProviders(_ context.Context) ([]domain.OAuthProvider, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]domain.OAuthProvider, 0, len(s.oauthProviders))
	for _, provider := range s.oauthProviders {
		items = append(items, provider)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ProviderID < items[j].ProviderID })
	return items, nil
}

// CreateOAuthProvider inserts new oauth provider.
func (s *Store) CreateOAuthProvider(_ context.Context, provider domain.OAuthProvider) (domain.OAuthProvider, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	name := strings.ToLower(provider.ProviderName)
	if _, exists := s.oauthByName[name]; exists {
		return domain.OAuthProvider{}, domain.ErrConflict
	}
	provider.ProviderName = name
	provider.ProviderID = s.nextProviderID
	s.nextProviderID++
	s.oauthProviders[provider.ProviderID] = provider
	s.oauthByName[name] = provider.ProviderID
	return provider, nil
}

// UpdateOAuthProvider updates existing oauth provider.
func (s *Store) UpdateOAuthProvider(_ context.Context, provider domain.OAuthProvider) (domain.OAuthProvider, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.oauthProviders[provider.ProviderID]; !exists {
		return domain.OAuthProvider{}, domain.ErrNotFound
	}
	s.oauthProviders[provider.ProviderID] = provider
	return provider, nil
}

// LinkOAuthProvider links user and provider.
func (s *Store) LinkOAuthProvider(_ context.Context, userID, providerID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.users[userID]; !ok {
		return domain.ErrNotFound
	}
	if _, ok := s.oauthProviders[providerID]; !ok {
		return domain.ErrNotFound
	}
	if s.oauthLinks[userID] == nil {
		s.oauthLinks[userID] = make(map[int64]struct{})
	}
	s.oauthLinks[userID][providerID] = struct{}{}
	return nil
}

// ListCustomerContracts returns paged contracts owned by user.
func (s *Store) ListCustomerContracts(_ context.Context, userID int64, status *string, page, limit int) ([]domain.ContractSummary, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]domain.ContractSummary, 0)
	for _, contract := range s.contractsByUser[userID] {
		if status != nil && strings.TrimSpace(*status) != "" {
			if contract.Status != *status {
				continue
			}
		}
		items = append(items, contract)
	}
	total := len(items)
	start := (page - 1) * limit
	if start >= total {
		return []domain.ContractSummary{}, total, nil
	}
	end := start + limit
	if end > total {
		end = total
	}
	return items[start:end], total, nil
}

// Save stores refresh token as active.
func (s *Store) Save(_ context.Context, refreshToken string, userID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refreshTokens[refreshToken] = userID
	return nil
}

// Exists checks whether refresh token is active.
func (s *Store) Exists(_ context.Context, refreshToken string, userID int64) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	owner, ok := s.refreshTokens[refreshToken]
	return ok && owner == userID, nil
}

// Revoke invalidates refresh token.
func (s *Store) Revoke(_ context.Context, refreshToken string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.refreshTokens, refreshToken)
	return nil
}

func cloneUser(user domain.User) domain.User {
	cloned := user
	cloned.RoleIDs = append([]int64(nil), user.RoleIDs...)
	cloned.Roles = append([]domain.Role(nil), user.Roles...)
	return cloned
}

func equalOpt(left, right *string) bool {
	if left == nil && right == nil {
		return true
	}
	if left == nil || right == nil {
		return false
	}
	return strings.EqualFold(*left, *right)
}

func hash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
