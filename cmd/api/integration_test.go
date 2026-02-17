package main

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

func TestAPI_Integration_ContractToPaymentFlow(t *testing.T) {
	api := newAPITestServer(t)

	salesToken := api.loginPIN(t, "+6281788990011", "112233")
	adminToken := api.loginPIN(t, "+6281556789123", "654321")
	financeToken := api.loginPIN(t, "+6289612345678", "990011")

	now := time.Now().UTC().Format("2006-01-02")
	contractKey := fmt.Sprintf("it-contract-%d", time.Now().UnixNano())
	resp, body, err := api.requestJSON(http.MethodPost, "/api/v1/leasing/contracts", salesToken, map[string]any{
		"customer_id":     1,
		"motor_id":        1,
		"product_id":      1,
		"request_date":    now,
		"tenor_bulan":     24,
		"nilai_kendaraan": 0,
		"dp_dibayar":      3000000,
	}, map[string]string{"Idempotency-Key": contractKey})
	if err != nil {
		t.Fatalf("create contract request: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create contract status=%d body=%s", resp.StatusCode, string(body))
	}
	createdEnv := decodeEnvelope(t, body)
	var created struct {
		ContractID int64  `json:"contract_id"`
		Status     string `json:"status"`
	}
	mustUnmarshal(t, createdEnv.Data, &created)
	if created.ContractID <= 0 || created.Status != "draft" {
		t.Fatalf("unexpected create contract payload: %s", string(createdEnv.Data))
	}

	resp, body, err = api.requestJSON(http.MethodPatch, fmt.Sprintf("/api/v1/leasing/contracts/%d/status", created.ContractID), adminToken, map[string]any{
		"status": "approved",
	}, nil)
	if err != nil {
		t.Fatalf("approve contract request: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("approve contract status=%d body=%s", resp.StatusCode, string(body))
	}

	resp, body, err = api.requestJSON(http.MethodPatch, fmt.Sprintf("/api/v1/leasing/contracts/%d/status", created.ContractID), financeToken, map[string]any{
		"status": "active",
	}, nil)
	if err != nil {
		t.Fatalf("activate contract request: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("activate contract status=%d body=%s", resp.StatusCode, string(body))
	}

	generateKey := fmt.Sprintf("it-gensched-%d", time.Now().UnixNano())
	resp, body, err = api.requestJSON(http.MethodPost, fmt.Sprintf("/api/v1/finance/contracts/%d/schedules/generate", created.ContractID), financeToken, map[string]any{
		"start_date": now,
	}, map[string]string{"Idempotency-Key": generateKey})
	if err != nil {
		t.Fatalf("generate schedule request: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("generate schedule status=%d body=%s", resp.StatusCode, string(body))
	}
	genEnv := decodeEnvelope(t, body)
	var schedules []struct {
		ScheduleID       int64   `json:"schedule_id"`
		TotalTagihan     float64 `json:"total_tagihan"`
		StatusPembayaran string  `json:"status_pembayaran"`
	}
	mustUnmarshal(t, genEnv.Data, &schedules)
	if len(schedules) == 0 {
		t.Fatalf("schedule not generated")
	}

	paymentKey := fmt.Sprintf("it-payment-%d", time.Now().UnixNano())
	resp, body, err = api.requestJSON(http.MethodPost, "/api/v1/finance/payments", financeToken, map[string]any{
		"nomor_bukti":       fmt.Sprintf("IT-%d", time.Now().UnixNano()),
		"jumlah_bayar":      schedules[0].TotalTagihan,
		"tanggal_bayar":     now,
		"metode_pembayaran": "transfer",
		"contract_id":       created.ContractID,
	}, map[string]string{"Idempotency-Key": paymentKey})
	if err != nil {
		t.Fatalf("record payment request: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("record payment status=%d body=%s", resp.StatusCode, string(body))
	}

	resp, body, err = api.requestJSON(http.MethodGet, fmt.Sprintf("/api/v1/finance/contracts/%d/schedules", created.ContractID), financeToken, nil, nil)
	if err != nil {
		t.Fatalf("list schedule request: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list schedule status=%d body=%s", resp.StatusCode, string(body))
	}
	listEnv := decodeEnvelope(t, body)
	var updated []struct {
		ScheduleID       int64  `json:"schedule_id"`
		StatusPembayaran string `json:"status_pembayaran"`
	}
	mustUnmarshal(t, listEnv.Data, &updated)
	if len(updated) == 0 || updated[0].StatusPembayaran != "paid" {
		t.Fatalf("expected first schedule paid, got %s", string(listEnv.Data))
	}
}

func TestAPI_Security_UnauthorizedAndForbidden(t *testing.T) {
	api := newAPITestServer(t)

	resp, body, err := api.requestJSON(http.MethodGet, "/api/v1/users/1", "", nil, nil)
	if err != nil {
		t.Fatalf("unauthorized request: %v", err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 got=%d body=%s", resp.StatusCode, string(body))
	}
	if resp.Header.Get("X-Request-ID") == "" {
		t.Fatalf("missing X-Request-ID header")
	}
	env := decodeEnvelope(t, body)
	if env.Error == nil || env.Error.Code != "UNAUTHORIZED" {
		t.Fatalf("expected UNAUTHORIZED error, got=%s", string(body))
	}

	salesToken := api.loginPIN(t, "+6281788990011", "112233")
	resp, body, err = api.requestJSON(http.MethodGet, "/api/v1/users/1", salesToken, nil, nil)
	if err != nil {
		t.Fatalf("forbidden request: %v", err)
	}
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 got=%d body=%s", resp.StatusCode, string(body))
	}
	env = decodeEnvelope(t, body)
	if env.Error == nil || env.Error.Code != "FORBIDDEN" {
		t.Fatalf("expected FORBIDDEN error, got=%s", string(body))
	}
}

func TestAPI_Contract_ResponseEnvelopeAndRequestID(t *testing.T) {
	api := newAPITestServer(t)

	resp, body, err := api.requestJSON(http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"identifier":   "+6281788990011",
		"pin":          "112233",
		"login_method": "pin",
	}, nil)
	if err != nil {
		t.Fatalf("login request: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login status=%d body=%s", resp.StatusCode, string(body))
	}
	if resp.Header.Get("X-Request-ID") == "" {
		t.Fatalf("missing X-Request-ID")
	}
	env := decodeEnvelope(t, body)
	if !env.Success || env.Message == "" || len(env.Data) == 0 {
		t.Fatalf("invalid envelope: %s", string(body))
	}

	salesToken := api.loginPIN(t, "+6281788990011", "112233")
	resp, body, err = api.requestJSON(http.MethodPost, "/api/v1/leasing/contracts", salesToken, map[string]any{
		"customer_id":     1,
		"motor_id":        1,
		"product_id":      1,
		"tenor_bulan":     24,
		"nilai_kendaraan": 0,
		"dp_dibayar":      3000000,
	}, nil)
	if err != nil {
		t.Fatalf("create contract request: %v", err)
	}
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 got=%d body=%s", resp.StatusCode, string(body))
	}
	if resp.Header.Get("X-Request-ID") == "" {
		t.Fatalf("missing X-Request-ID on validation error")
	}
	env = decodeEnvelope(t, body)
	if env.Error == nil || env.Error.Code != "VALIDATION_ERROR" {
		t.Fatalf("expected VALIDATION_ERROR, got=%s", string(body))
	}
}
