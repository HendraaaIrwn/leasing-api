package httpdelivery

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/hendra/honda-api-v1/internal/finance/application"
	"github.com/hendra/honda-api-v1/internal/platform/httpx"
	platformmw "github.com/hendra/honda-api-v1/internal/platform/middleware"
	"github.com/hendra/honda-api-v1/internal/platform/web"
)

const (
	permissionViewPayment   = "view_payment"
	permissionRecordPayment = "record_payment"
)

// Handler exposes finance endpoints.
type Handler struct {
	service *application.Service
}

// NewHandler creates finance delivery handler.
func NewHandler(service *application.Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes wires finance endpoints.
func (h *Handler) RegisterRoutes(router *web.Router) {
	router.Register(http.MethodPost, "/finance/contracts/{id}/schedules/generate", false, permissionRecordPayment, h.generateSchedules)
	router.Register(http.MethodGet, "/finance/contracts/{id}/schedules", false, permissionViewPayment, h.listSchedules)
	router.Register(http.MethodPost, "/finance/payments", false, permissionRecordPayment, h.createPayment)
	router.Register(http.MethodGet, "/finance/contracts/{id}/payments", false, permissionViewPayment, h.listPayments)
}

func (h *Handler) generateSchedules(w http.ResponseWriter, r *http.Request) {
	contractID, ok := parsePathID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid contract id", nil)
		return
	}
	idempotencyKey := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if idempotencyKey == "" {
		httpx.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Idempotency-Key wajib diisi", nil)
		return
	}

	var req struct {
		StartDate *string `json:"start_date"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
		return
	}
	startDate, err := parseOptionalDate(req.StartDate)
	if err != nil {
		httpx.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "start_date tidak valid", nil)
		return
	}

	items, err := h.service.GenerateSchedules(r.Context(), actorFromContext(r.Context()), contractID, idempotencyKey, application.GenerateScheduleInput{
		StartDate: startDate,
	})
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.Created(w, "Schedule berhasil digenerate", items)
}

func (h *Handler) listSchedules(w http.ResponseWriter, r *http.Request) {
	contractID, ok := parsePathID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid contract id", nil)
		return
	}

	items, err := h.service.ListSchedules(r.Context(), actorFromContext(r.Context()), contractID)
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "List jadwal bayar", items)
}

func (h *Handler) createPayment(w http.ResponseWriter, r *http.Request) {
	idempotencyKey := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if idempotencyKey == "" {
		httpx.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Idempotency-Key wajib diisi", nil)
		return
	}

	var req struct {
		NomorBukti       string  `json:"nomor_bukti"`
		JumlahBayar      float64 `json:"jumlah_bayar"`
		TanggalBayar     string  `json:"tanggal_bayar"`
		MetodePembayaran string  `json:"metode_pembayaran"`
		Provider         *string `json:"provider"`
		ContractID       int64   `json:"contract_id"`
		ScheduleID       *int64  `json:"schedule_id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
		return
	}
	tanggalBayar, err := time.Parse("2006-01-02", strings.TrimSpace(req.TanggalBayar))
	if err != nil {
		httpx.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "tanggal_bayar tidak valid", nil)
		return
	}
	tanggalBayar = tanggalBayar.UTC()

	item, err := h.service.RecordPayment(r.Context(), actorFromContext(r.Context()), idempotencyKey, application.CreatePaymentInput{
		NomorBukti:       req.NomorBukti,
		JumlahBayar:      req.JumlahBayar,
		TanggalBayar:     tanggalBayar,
		MetodePembayaran: req.MetodePembayaran,
		Provider:         req.Provider,
		ContractID:       req.ContractID,
		ScheduleID:       req.ScheduleID,
	})
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.Created(w, "Pembayaran tercatat", item)
}

func (h *Handler) listPayments(w http.ResponseWriter, r *http.Request) {
	contractID, ok := parsePathID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid contract id", nil)
		return
	}

	items, err := h.service.ListPayments(r.Context(), actorFromContext(r.Context()), contractID)
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "List pembayaran", items)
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

func parseOptionalDate(value *string) (*time.Time, error) {
	if value == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil, nil
	}
	parsed, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return nil, err
	}
	parsed = parsed.UTC()
	return &parsed, nil
}

func handleError(w http.ResponseWriter, err error) {
	status, code := application.MapErrorToHTTP(err)
	httpx.Error(w, status, code, err.Error(), nil)
}
