package httpdelivery

import (
	"context"
	"net/http"

	"github.com/hendra/honda-api-v1/internal/dashboard/application"
	"github.com/hendra/honda-api-v1/internal/platform/httpx"
	platformmw "github.com/hendra/honda-api-v1/internal/platform/middleware"
	"github.com/hendra/honda-api-v1/internal/platform/web"
)

const permissionViewDashboard = "view_dashboard"

// Handler exposes dashboard endpoints.
type Handler struct {
	service *application.Service
}

// NewHandler creates dashboard delivery handler.
func NewHandler(service *application.Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes wires dashboard endpoint.
func (h *Handler) RegisterRoutes(router *web.Router) {
	router.Register(http.MethodGet, "/dashboard/summary", false, permissionViewDashboard, h.summary)
}

func (h *Handler) summary(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.Summary(r.Context(), actorFromContext(r.Context()))
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "Ringkasan dashboard", result)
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

func handleError(w http.ResponseWriter, err error) {
	status, code := application.MapErrorToHTTP(err)
	httpx.Error(w, status, code, err.Error(), nil)
}
