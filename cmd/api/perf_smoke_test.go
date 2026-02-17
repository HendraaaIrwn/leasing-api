package main

import (
	"fmt"
	"net/http"
	"sort"
	"testing"
	"time"
)

func TestAPI_PerformanceSmoke(t *testing.T) {
	if testing.Short() {
		t.Skip("skip performance smoke in short mode")
	}

	api := newAPITestServer(t)
	salesToken := api.loginPIN(t, "+6281788990011", "112233")
	adminToken := api.loginPIN(t, "+6281556789123", "654321")
	financeToken := api.loginPIN(t, "+6289612345678", "990011")

	getMotorsP95 := measureP95(t, 30, func(i int) {
		resp, body, err := api.requestJSON(http.MethodGet, "/api/v1/dealer/motors?page=1&limit=10", salesToken, nil, nil)
		if err != nil {
			t.Fatalf("motors request: %v", err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("motors status=%d body=%s", resp.StatusCode, string(body))
		}
	})
	getInboxP95 := measureP95(t, 30, func(i int) {
		resp, body, err := api.requestJSON(http.MethodGet, "/api/v1/inbox/contracts?tab=request&page=1&limit=10", salesToken, nil, nil)
		if err != nil {
			t.Fatalf("inbox request: %v", err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("inbox status=%d body=%s", resp.StatusCode, string(body))
		}
	})
	createContractP95 := measureP95(t, 20, func(i int) {
		resp, body, err := api.requestJSON(http.MethodPost, "/api/v1/leasing/contracts", salesToken, map[string]any{
			"customer_id":     1,
			"motor_id":        1,
			"product_id":      1,
			"tenor_bulan":     24,
			"nilai_kendaraan": 0,
			"dp_dibayar":      3000000,
		}, map[string]string{"Idempotency-Key": fmt.Sprintf("perf-contract-%d-%d", i, time.Now().UnixNano())})
		if err != nil {
			t.Fatalf("create contract request: %v", err)
		}
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("create contract status=%d body=%s", resp.StatusCode, string(body))
		}
	})
	recordPaymentP95 := measureP95(t, 10, func(i int) {
		contractID := createAndActivateContractForPerf(t, api, salesToken, adminToken, financeToken, i)
		now := time.Now().UTC().Format("2006-01-02")
		resp, body, err := api.requestJSON(http.MethodPost, fmt.Sprintf("/api/v1/finance/contracts/%d/schedules/generate", contractID), financeToken, map[string]any{
			"start_date": now,
		}, map[string]string{"Idempotency-Key": fmt.Sprintf("perf-schedule-%d-%d", i, time.Now().UnixNano())})
		if err != nil {
			t.Fatalf("generate schedule request: %v", err)
		}
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("generate schedule status=%d body=%s", resp.StatusCode, string(body))
		}
		env := decodeEnvelope(t, body)
		var schedules []struct {
			TotalTagihan float64 `json:"total_tagihan"`
		}
		mustUnmarshal(t, env.Data, &schedules)
		if len(schedules) == 0 {
			t.Fatalf("expected schedule rows")
		}

		resp, body, err = api.requestJSON(http.MethodPost, "/api/v1/finance/payments", financeToken, map[string]any{
			"nomor_bukti":       fmt.Sprintf("PERF-%d-%d", i, time.Now().UnixNano()),
			"jumlah_bayar":      schedules[0].TotalTagihan,
			"tanggal_bayar":     now,
			"metode_pembayaran": "transfer",
			"contract_id":       contractID,
		}, map[string]string{"Idempotency-Key": fmt.Sprintf("perf-payment-%d-%d", i, time.Now().UnixNano())})
		if err != nil {
			t.Fatalf("record payment request: %v", err)
		}
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("record payment status=%d body=%s", resp.StatusCode, string(body))
		}
	})

	t.Logf("performance smoke p95: GET /dealer/motors=%s GET /inbox/contracts=%s POST /leasing/contracts=%s POST /finance/payments=%s",
		getMotorsP95, getInboxP95, createContractP95, recordPaymentP95)

	if getMotorsP95 > 300*time.Millisecond {
		t.Fatalf("GET /dealer/motors p95 exceeded: %s", getMotorsP95)
	}
	if getInboxP95 > 300*time.Millisecond {
		t.Fatalf("GET /inbox/contracts p95 exceeded: %s", getInboxP95)
	}
	if createContractP95 > 700*time.Millisecond {
		t.Fatalf("POST /leasing/contracts p95 exceeded: %s", createContractP95)
	}
	if recordPaymentP95 > 700*time.Millisecond {
		t.Fatalf("POST /finance/payments p95 exceeded: %s", recordPaymentP95)
	}
}

func measureP95(t *testing.T, n int, fn func(i int)) time.Duration {
	t.Helper()
	durations := make([]time.Duration, 0, n)
	for i := 0; i < n; i++ {
		start := time.Now()
		fn(i)
		durations = append(durations, time.Since(start))
	}
	sort.Slice(durations, func(i, j int) bool { return durations[i] < durations[j] })
	if len(durations) == 0 {
		return 0
	}
	idx := int(float64(len(durations))*0.95) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(durations) {
		idx = len(durations) - 1
	}
	return durations[idx]
}

func createAndActivateContractForPerf(t *testing.T, api *apiTestServer, salesToken, adminToken, financeToken string, index int) int64 {
	t.Helper()
	readyMotorIDs := []int64{3, 4, 5, 6, 7, 9, 10, 11, 12, 13}
	motorID := readyMotorIDs[index%len(readyMotorIDs)]

	resp, body, err := api.requestJSON(http.MethodPost, "/api/v1/leasing/contracts", salesToken, map[string]any{
		"customer_id":     1,
		"motor_id":        motorID,
		"product_id":      1,
		"tenor_bulan":     24,
		"nilai_kendaraan": 0,
		"dp_dibayar":      4000000,
	}, map[string]string{"Idempotency-Key": fmt.Sprintf("perf-active-%d", time.Now().UnixNano())})
	if err != nil {
		t.Fatalf("create contract request: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create contract status=%d body=%s", resp.StatusCode, string(body))
	}
	env := decodeEnvelope(t, body)
	var created struct {
		ContractID int64 `json:"contract_id"`
	}
	mustUnmarshal(t, env.Data, &created)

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
	return created.ContractID
}
