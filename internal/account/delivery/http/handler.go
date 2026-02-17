package httpdelivery

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/hendra/honda-api-v1/internal/account/application"
	"github.com/hendra/honda-api-v1/internal/account/domain"
	"github.com/hendra/honda-api-v1/internal/platform/httpx"
	"github.com/hendra/honda-api-v1/internal/platform/middleware"
	"github.com/hendra/honda-api-v1/internal/platform/web"
)

// Handler exposes account domain HTTP endpoints.
type Handler struct {
	service *application.Service
}

// NewHandler creates account HTTP handler.
func NewHandler(service *application.Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes wires phase 2 routes into router.
func (h *Handler) RegisterRoutes(router *web.Router) {
	router.Register(http.MethodPost, "/auth/login", true, "", h.login)
	router.Register(http.MethodPost, "/auth/refresh", true, "", h.refresh)
	router.Register(http.MethodPost, "/auth/logout", false, "", h.logout)
	router.Register(http.MethodGet, "/auth/me", false, "", h.me)

	router.Register(http.MethodGet, "/me/contracts", false, domain.PermissionViewContract, h.myContracts)

	router.Register(http.MethodPost, "/users", false, domain.PermissionManageUser, h.createUser)
	router.Register(http.MethodGet, "/users/{id}", false, domain.PermissionManageUser, h.getUser)
	router.Register(http.MethodPatch, "/users/{id}", false, domain.PermissionManageUser, h.patchUser)
	router.Register(http.MethodPost, "/users/{id}/roles", false, domain.PermissionManageUser, h.assignUserRoles)

	router.Register(http.MethodGet, "/roles", false, domain.PermissionManageUser, h.listRoles)
	router.Register(http.MethodGet, "/permissions", false, domain.PermissionManageUser, h.listPermissions)
	router.Register(http.MethodGet, "/roles/{id}/permissions", false, domain.PermissionManageUser, h.getRolePermissions)
	router.Register(http.MethodPost, "/roles/{id}/permissions", false, domain.PermissionManageUser, h.setRolePermissions)

	router.Register(http.MethodGet, "/oauth/providers", false, domain.PermissionManageOAuth, h.listOAuthProviders)
	router.Register(http.MethodPost, "/oauth/providers", false, domain.PermissionManageOAuth, h.createOAuthProvider)
	router.Register(http.MethodPatch, "/oauth/providers/{id}", false, domain.PermissionManageOAuth, h.patchOAuthProvider)
	router.Register(http.MethodPost, "/oauth/link", false, domain.PermissionManageOAuth, h.linkOAuth)
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Identifier  string  `json:"identifier"`
		Password    *string `json:"password"`
		PIN         *string `json:"pin"`
		LoginMethod string  `json:"login_method"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
		return
	}

	result, err := h.service.Login(r.Context(), application.LoginInput{
		Identifier:  strings.TrimSpace(req.Identifier),
		Password:    req.Password,
		PIN:         req.PIN,
		LoginMethod: strings.TrimSpace(req.LoginMethod),
	})
	if err != nil {
		handleError(w, err)
		return
	}

	httpx.OK(w, "Login berhasil", result)
}

func (h *Handler) refresh(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
		return
	}

	result, err := h.service.Refresh(r.Context(), application.RefreshInput{RefreshToken: req.RefreshToken})
	if err != nil {
		handleError(w, err)
		return
	}

	response := map[string]any{
		"access_token":  result.AccessToken,
		"refresh_token": result.RefreshToken,
		"token_type":    result.TokenType,
		"expires_in":    result.ExpiresIn,
	}
	httpx.OK(w, "Token baru diterbitkan", response)
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken *string `json:"refresh_token"`
	}
	_ = decodeJSON(r, &req)
	if err := h.service.Logout(r.Context(), application.LogoutInput{RefreshToken: req.RefreshToken}); err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "Logout berhasil", map[string]any{})
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	principal, ok := middleware.PrincipalFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "principal not found", nil)
		return
	}
	user, err := h.service.Me(r.Context(), principal.UserID)
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "Profil user", user)
}

func (h *Handler) myContracts(w http.ResponseWriter, r *http.Request) {
	principal, ok := middleware.PrincipalFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "principal not found", nil)
		return
	}

	page := parseIntQuery(r, "page", 1)
	limit := parseIntQuery(r, "limit", 20)
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	var statusPtr *string
	if status != "" {
		statusPtr = &status
	}

	contracts, total, err := h.service.MyContracts(r.Context(), principal.UserID, statusPtr, page, limit)
	if err != nil {
		handleError(w, err)
		return
	}

	meta := map[string]any{
		"page":        page,
		"limit":       limit,
		"total":       total,
		"total_pages": totalPages(total, limit),
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.BaseResponse{Success: true, Message: "List kontrak milik sendiri", Data: contracts, Meta: meta})
}

func (h *Handler) createUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username    *string `json:"username"`
		PhoneNumber string  `json:"phone_number"`
		Email       *string `json:"email"`
		FullName    string  `json:"full_name"`
		Password    *string `json:"password"`
		PIN         *string `json:"pin"`
		IsActive    *bool   `json:"is_active"`
		RoleIDs     []int64 `json:"role_ids"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
		return
	}

	user, err := h.service.CreateUser(r.Context(), application.CreateUserInput{
		Username:    req.Username,
		PhoneNumber: strings.TrimSpace(req.PhoneNumber),
		Email:       req.Email,
		FullName:    strings.TrimSpace(req.FullName),
		Password:    req.Password,
		PIN:         req.PIN,
		IsActive:    req.IsActive,
		RoleIDs:     req.RoleIDs,
	})
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.Created(w, "User berhasil dibuat", user)
}

func (h *Handler) getUser(w http.ResponseWriter, r *http.Request) {
	userID, ok := parsePathID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid user id", nil)
		return
	}

	user, err := h.service.GetUser(r.Context(), userID)
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "Detail user", user)
}

func (h *Handler) patchUser(w http.ResponseWriter, r *http.Request) {
	userID, ok := parsePathID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid user id", nil)
		return
	}
	var req struct {
		Username    *string `json:"username"`
		PhoneNumber *string `json:"phone_number"`
		Email       *string `json:"email"`
		FullName    *string `json:"full_name"`
		IsActive    *bool   `json:"is_active"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
		return
	}

	user, err := h.service.UpdateUser(r.Context(), application.UpdateUserInput{
		UserID:      userID,
		Username:    req.Username,
		PhoneNumber: req.PhoneNumber,
		Email:       req.Email,
		FullName:    req.FullName,
		IsActive:    req.IsActive,
	})
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "User berhasil diupdate", user)
}

func (h *Handler) assignUserRoles(w http.ResponseWriter, r *http.Request) {
	userID, ok := parsePathID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid user id", nil)
		return
	}
	var req struct {
		RoleIDs []int64 `json:"role_ids"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
		return
	}

	user, err := h.service.SetUserRoles(r.Context(), application.SetUserRolesInput{UserID: userID, RoleIDs: req.RoleIDs})
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "Role user terupdate", map[string]any{"user_id": user.UserID, "roles": user.Roles})
}

func (h *Handler) listRoles(w http.ResponseWriter, r *http.Request) {
	roles, err := h.service.ListRoles(r.Context())
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "List role", roles)
}

func (h *Handler) listPermissions(w http.ResponseWriter, r *http.Request) {
	permissions, err := h.service.ListPermissions(r.Context())
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "List permission", permissions)
}

func (h *Handler) getRolePermissions(w http.ResponseWriter, r *http.Request) {
	roleID, ok := parsePathID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid role id", nil)
		return
	}
	role, permissions, err := h.service.GetRolePermissions(r.Context(), roleID)
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "Role permission", map[string]any{"role": role, "permissions": permissions})
}

func (h *Handler) setRolePermissions(w http.ResponseWriter, r *http.Request) {
	roleID, ok := parsePathID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid role id", nil)
		return
	}
	var req struct {
		PermissionIDs []int64 `json:"permission_ids"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
		return
	}

	role, permissions, err := h.service.SetRolePermissions(r.Context(), application.SetRolePermissionsInput{RoleID: roleID, PermissionIDs: req.PermissionIDs})
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "Permission role terupdate", map[string]any{"role": role, "permissions": permissions})
}

func (h *Handler) listOAuthProviders(w http.ResponseWriter, r *http.Request) {
	providers, err := h.service.ListOAuthProviders(r.Context())
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "List provider", providers)
}

func (h *Handler) createOAuthProvider(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProviderName string  `json:"provider_name"`
		ClientID     string  `json:"client_id"`
		ClientSecret string  `json:"client_secret"`
		RedirectURI  string  `json:"redirect_uri"`
		IssuerURL    *string `json:"issuer_url"`
		Active       *bool   `json:"active"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
		return
	}

	provider, err := h.service.CreateOAuthProvider(r.Context(), application.CreateOAuthProviderInput{
		ProviderName: strings.TrimSpace(req.ProviderName),
		ClientID:     strings.TrimSpace(req.ClientID),
		ClientSecret: strings.TrimSpace(req.ClientSecret),
		RedirectURI:  strings.TrimSpace(req.RedirectURI),
		IssuerURL:    req.IssuerURL,
		Active:       req.Active,
	})
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.Created(w, "Provider dibuat", provider)
}

func (h *Handler) patchOAuthProvider(w http.ResponseWriter, r *http.Request) {
	providerID, ok := parsePathID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid provider id", nil)
		return
	}

	var req struct {
		ClientID     *string `json:"client_id"`
		ClientSecret *string `json:"client_secret"`
		RedirectURI  *string `json:"redirect_uri"`
		IssuerURL    *string `json:"issuer_url"`
		Active       *bool   `json:"active"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
		return
	}

	var issuerRef **string
	if req.IssuerURL != nil {
		issuerRef = &req.IssuerURL
	}

	provider, err := h.service.UpdateOAuthProvider(r.Context(), application.UpdateOAuthProviderInput{
		ProviderID:   providerID,
		ClientID:     req.ClientID,
		ClientSecret: req.ClientSecret,
		RedirectURI:  req.RedirectURI,
		IssuerURL:    issuerRef,
		Active:       req.Active,
	})
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "Provider diupdate", provider)
}

func (h *Handler) linkOAuth(w http.ResponseWriter, r *http.Request) {
	principal, ok := middleware.PrincipalFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "principal not found", nil)
		return
	}

	var req struct {
		ProviderID  int64  `json:"provider_id"`
		AuthCode    string `json:"auth_code"`
		RedirectURI string `json:"redirect_uri"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
		return
	}

	err := h.service.LinkOAuth(r.Context(), application.LinkOAuthInput{
		UserID:      principal.UserID,
		ProviderID:  req.ProviderID,
		AuthCode:    req.AuthCode,
		RedirectURI: req.RedirectURI,
	})
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "Link OAuth berhasil", map[string]any{})
}

func decodeJSON(r *http.Request, dest any) error {
	if r.Body == nil {
		return nil
	}
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dest); err != nil {
		if err == http.ErrBodyNotAllowed || err.Error() == "EOF" {
			return nil
		}
		return err
	}
	return nil
}

func parsePathID(r *http.Request, key string) (int64, bool) {
	value := web.PathParam(r.Context(), key)
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil || parsed <= 0 {
		return 0, false
	}
	return parsed, true
}

func parseIntQuery(r *http.Request, key string, fallback int) int {
	value := strings.TrimSpace(r.URL.Query().Get(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func totalPages(total, limit int) int {
	if limit <= 0 {
		return 1
	}
	pages := total / limit
	if total%limit != 0 {
		pages++
	}
	if pages == 0 {
		return 1
	}
	return pages
}

func handleError(w http.ResponseWriter, err error) {
	status, code := application.MapErrorToHTTP(err)
	httpx.Error(w, status, code, err.Error(), nil)
}
