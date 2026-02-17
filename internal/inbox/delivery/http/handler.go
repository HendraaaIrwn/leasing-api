package httpdelivery

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/hendra/honda-api-v1/internal/inbox/application"
	"github.com/hendra/honda-api-v1/internal/platform/httpx"
	platformmw "github.com/hendra/honda-api-v1/internal/platform/middleware"
	"github.com/hendra/honda-api-v1/internal/platform/web"
)

const permissionViewContract = "view_contract"

// Handler exposes inbox endpoints.
type Handler struct {
	service *application.Service
}

// NewHandler creates inbox delivery handler.
func NewHandler(service *application.Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes wires inbox endpoints.
func (h *Handler) RegisterRoutes(router *web.Router) {
	router.Register(http.MethodGet, "/inbox/contracts", false, permissionViewContract, h.listContracts)
	router.Register(http.MethodGet, "/inbox/contracts/{id}/progress", false, permissionViewContract, h.getProgress)
}

func (h *Handler) listContracts(w http.ResponseWriter, r *http.Request) {
	tab := strings.TrimSpace(r.URL.Query().Get("tab"))
	role := strings.TrimSpace(r.URL.Query().Get("role"))
	page := parseIntQuery(r, "page", 1)
	limit := parseIntQuery(r, "limit", 20)

	var rolePtr *string
	if role != "" {
		rolePtr = &role
	}

	items, total, err := h.service.ListContracts(r.Context(), actorFromContext(r.Context()), tab, rolePtr, page, limit)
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
	httpx.WriteJSON(w, http.StatusOK, httpx.BaseResponse{
		Success: true,
		Message: "List inbox kontrak",
		Data:    items,
		Meta:    meta,
	})
}

func (h *Handler) getProgress(w http.ResponseWriter, r *http.Request) {
	contractID, ok := parsePathID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid contract id", nil)
		return
	}

	item, err := h.service.GetProgress(r.Context(), actorFromContext(r.Context()), contractID)
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "Progress kontrak", item)
}

func actorFromContext(ctx context.Context) application.Actor {
	principal, ok := platformmw.PrincipalFromContext(ctx)
	if !ok {
		return application.Actor{}
	}
	return application.Actor{
		UserID: principal.UserID,
		Roles:  principal.Roles,
	}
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
	raw := strings.TrimSpace(r.URL.Query().Get(key))
	if raw == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return parsed
}

func totalPages(total, limit int) int {
	if limit <= 0 {
		return 0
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
