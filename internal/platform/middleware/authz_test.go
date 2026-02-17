package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/hendra/honda-api-v1/internal/platform/auth"
	"github.com/hendra/honda-api-v1/internal/platform/web"
)

func TestAuthz_ForbiddenWithoutPermission(t *testing.T) {
	tokens := auth.NewService("secret")
	router := web.NewRouter()
	router.Register(http.MethodGet, "/protected", false, "manage_user", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handler := web.Chain(router, Authz(tokens, router))

	token, err := tokens.Generate(auth.Claims{Sub: 1, Typ: "access", Permissions: []string{"view_contract"}}, time.Minute)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 got %d", rr.Code)
	}
}

func TestAuthz_UnauthorizedWithoutBearer(t *testing.T) {
	tokens := auth.NewService("secret")
	router := web.NewRouter()
	router.Register(http.MethodGet, "/protected", false, "view_contract", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handler := web.Chain(router, Authz(tokens, router))
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 got %d", rr.Code)
	}
}

func TestAuthz_PublicRouteBypass(t *testing.T) {
	tokens := auth.NewService("secret")
	router := web.NewRouter()
	router.Register(http.MethodGet, "/public", true, "", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handler := web.Chain(router, Authz(tokens, router))
	req := httptest.NewRequest(http.MethodGet, "/public", nil)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d", rr.Code)
	}
}

func TestAuthz_AllowWithPermission(t *testing.T) {
	tokens := auth.NewService("secret")
	router := web.NewRouter()
	router.Register(http.MethodGet, "/allowed", false, "view_contract", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handler := web.Chain(router, Authz(tokens, router))
	token, err := tokens.Generate(auth.Claims{Sub: 1, Typ: "access", Permissions: []string{"view_contract"}}, time.Minute)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/allowed", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d", rr.Code)
	}
}
