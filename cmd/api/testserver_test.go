package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	accountapp "github.com/hendra/honda-api-v1/internal/account/application"
	accountdelivery "github.com/hendra/honda-api-v1/internal/account/delivery/http"
	accountmemory "github.com/hendra/honda-api-v1/internal/account/infrastructure/memory"
	dashboardapp "github.com/hendra/honda-api-v1/internal/dashboard/application"
	dashboarddelivery "github.com/hendra/honda-api-v1/internal/dashboard/delivery/http"
	dealerapp "github.com/hendra/honda-api-v1/internal/dealer/application"
	dealerdelivery "github.com/hendra/honda-api-v1/internal/dealer/delivery/http"
	dealermemory "github.com/hendra/honda-api-v1/internal/dealer/infrastructure/memory"
	financeapp "github.com/hendra/honda-api-v1/internal/finance/application"
	financedelivery "github.com/hendra/honda-api-v1/internal/finance/delivery/http"
	inboxapp "github.com/hendra/honda-api-v1/internal/inbox/application"
	inboxdelivery "github.com/hendra/honda-api-v1/internal/inbox/delivery/http"
	leasingapp "github.com/hendra/honda-api-v1/internal/leasing/application"
	leasingdelivery "github.com/hendra/honda-api-v1/internal/leasing/delivery/http"
	masterapp "github.com/hendra/honda-api-v1/internal/master/application"
	masterdelivery "github.com/hendra/honda-api-v1/internal/master/delivery/http"
	mastermemory "github.com/hendra/honda-api-v1/internal/master/infrastructure/memory"
	"github.com/hendra/honda-api-v1/internal/platform/auth"
	"github.com/hendra/honda-api-v1/internal/platform/clock"
	"github.com/hendra/honda-api-v1/internal/platform/middleware"
	"github.com/hendra/honda-api-v1/internal/platform/web"
	storageapp "github.com/hendra/honda-api-v1/internal/storage/application"
	storagedelivery "github.com/hendra/honda-api-v1/internal/storage/delivery/http"
	storagestub "github.com/hendra/honda-api-v1/internal/storage/infrastructure/stub"
)

type apiTestServer struct {
	handler http.Handler
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type apiEnvelope struct {
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
	Meta    json.RawMessage `json:"meta"`
	Error   *apiError       `json:"error"`
}

func newAPITestServer(t *testing.T) *apiTestServer {
	t.Helper()

	accountRepo := accountmemory.NewStore()
	masterRepo := mastermemory.NewStore()
	dealerRepo := dealermemory.NewStore()
	storageSigner := storagestub.NewSigner("", "", 900)

	tokens := auth.NewService("test-secret")
	accountService := accountapp.NewService(accountRepo, accountRepo, tokens, clock.SystemClock{}, 15*time.Minute, 24*time.Hour)
	masterService := masterapp.NewService(masterRepo, clock.SystemClock{})
	dealerService := dealerapp.NewService(dealerRepo)
	leasingService := leasingapp.NewService(dealerRepo)
	financeService := financeapp.NewService(dealerRepo)
	inboxService := inboxapp.NewService(dealerRepo)
	dashboardService := dashboardapp.NewService(dealerRepo)
	storageService := storageapp.NewService(storageSigner)

	accountHandler := accountdelivery.NewHandler(accountService)
	masterHandler := masterdelivery.NewHandler(masterService)
	dealerHandler := dealerdelivery.NewHandler(dealerService)
	leasingHandler := leasingdelivery.NewHandler(leasingService)
	financeHandler := financedelivery.NewHandler(financeService)
	inboxHandler := inboxdelivery.NewHandler(inboxService)
	dashboardHandler := dashboarddelivery.NewHandler(dashboardService)
	storageHandler := storagedelivery.NewHandler(storageService)

	router := web.NewRouter()
	accountHandler.RegisterRoutes(router)
	masterHandler.RegisterRoutes(router)
	dealerHandler.RegisterRoutes(router)
	leasingHandler.RegisterRoutes(router)
	financeHandler.RegisterRoutes(router)
	inboxHandler.RegisterRoutes(router)
	dashboardHandler.RegisterRoutes(router)
	storageHandler.RegisterRoutes(router)

	stack := web.Chain(
		router,
		middleware.Recovery,
		middleware.RequestID("req-test"),
		middleware.Authz(tokens, router),
	)
	handler := mountWithPrefix("/api/v1", stack)
	return &apiTestServer{
		handler: handler,
	}
}

func (s *apiTestServer) loginPIN(t *testing.T, identifier, pin string) string {
	t.Helper()
	resp, body, err := s.requestJSON(http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"identifier":   identifier,
		"pin":          pin,
		"login_method": "pin",
	}, nil)
	if err != nil {
		t.Fatalf("request login: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login status=%d body=%s", resp.StatusCode, string(body))
	}
	env := decodeEnvelope(t, body)
	if !env.Success {
		t.Fatalf("login failed: %s", string(body))
	}
	var tokenData struct {
		AccessToken string `json:"access_token"`
	}
	mustUnmarshal(t, env.Data, &tokenData)
	if tokenData.AccessToken == "" {
		t.Fatalf("missing access token: %s", string(body))
	}
	return tokenData.AccessToken
}

func (s *apiTestServer) requestJSON(method, path, token string, payload any, headers map[string]string) (*http.Response, []byte, error) {
	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return nil, nil, fmt.Errorf("marshal payload: %w", err)
		}
		body = bytes.NewReader(raw)
	}

	req, err := http.NewRequest(method, "http://localhost"+path, body)
	if err != nil {
		return nil, nil, fmt.Errorf("new request: %w", err)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)
	resp := rr.Result()
	defer resp.Body.Close()
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("read body: %w", err)
	}
	return resp, bodyBytes, nil
}

func decodeEnvelope(t *testing.T, body []byte) apiEnvelope {
	t.Helper()
	if len(bytes.TrimSpace(body)) == 0 {
		return apiEnvelope{}
	}
	var env apiEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatalf("decode envelope: %v body=%s", err, string(body))
	}
	return env
}

func mustUnmarshal(t *testing.T, body []byte, dest any) {
	t.Helper()
	if err := json.Unmarshal(body, dest); err != nil {
		t.Fatalf("unmarshal payload: %v body=%s", err, string(body))
	}
}
