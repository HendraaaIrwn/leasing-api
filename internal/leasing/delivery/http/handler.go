package httpdelivery

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/hendra/honda-api-v1/internal/leasing/application"
	"github.com/hendra/honda-api-v1/internal/platform/httpx"
	platformmw "github.com/hendra/honda-api-v1/internal/platform/middleware"
	"github.com/hendra/honda-api-v1/internal/platform/web"
)

const (
	permissionCreateContract = "create_contract"
	permissionViewContract   = "view_contract"
)

// Handler exposes leasing endpoints.
type Handler struct {
	service *application.Service
}

// NewHandler creates leasing delivery handler.
func NewHandler(service *application.Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes wires leasing endpoints.
func (h *Handler) RegisterRoutes(router *web.Router) {
	router.Register(http.MethodGet, "/leasing/products", false, "", h.listProducts)
	router.Register(http.MethodPost, "/leasing/simulations", false, permissionCreateContract, h.simulate)
	router.Register(http.MethodPost, "/leasing/contracts", false, permissionCreateContract, h.createContract)
	router.Register(http.MethodGet, "/leasing/contracts/{id}", false, permissionViewContract, h.getContract)
	router.Register(http.MethodPatch, "/leasing/contracts/{id}", false, permissionViewContract, h.patchContract)
	router.Register(http.MethodPost, "/leasing/contracts/{id}/scoring", false, permissionViewContract, h.runScoring)
	router.Register(http.MethodPatch, "/leasing/contracts/{id}/status", false, permissionViewContract, h.patchContractStatus)
	router.Register(http.MethodPost, "/leasing/contracts/{id}/documents", false, permissionViewContract, h.createContractDocument)
	router.Register(http.MethodGet, "/leasing/contracts/{id}/tasks", false, permissionViewContract, h.listContractTasks)
	router.Register(http.MethodPatch, "/leasing/tasks/{task_id}", false, permissionViewContract, h.patchTask)
	router.Register(http.MethodPost, "/leasing/tasks/{task_id}/attributes", false, permissionViewContract, h.createTaskAttribute)
}

func (h *Handler) listProducts(w http.ResponseWriter, r *http.Request) {
	page := parseIntQuery(r, "page", 1)
	limit := parseIntQuery(r, "limit", 20)

	items, total, err := h.service.ListProducts(r.Context(), page, limit)
	if err != nil {
		handleError(w, err)
		return
	}
	meta := map[string]any{"page": page, "limit": limit, "total": total, "total_pages": totalPages(total, limit)}
	httpx.WriteJSON(w, http.StatusOK, httpx.BaseResponse{Success: true, Message: "List product leasing", Data: items, Meta: meta})
}

func (h *Handler) simulate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		MotorID       int64   `json:"motor_id"`
		ProductID     int64   `json:"product_id"`
		DPDibayar     float64 `json:"dp_dibayar"`
		TenorOverride *int    `json:"tenor_override"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
		return
	}

	result, err := h.service.Simulate(r.Context(), application.SimulationInput{
		MotorID:       req.MotorID,
		ProductID:     req.ProductID,
		DPDibayar:     req.DPDibayar,
		TenorOverride: req.TenorOverride,
	})
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "Hasil simulasi", result)
}

func (h *Handler) createContract(w http.ResponseWriter, r *http.Request) {
	idempotencyKey := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if idempotencyKey == "" {
		httpx.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Idempotency-Key wajib diisi", nil)
		return
	}

	var req struct {
		CustomerID     int64   `json:"customer_id"`
		MotorID        int64   `json:"motor_id"`
		ProductID      int64   `json:"product_id"`
		RequestDate    *string `json:"request_date"`
		TenorBulan     int     `json:"tenor_bulan"`
		NilaiKendaraan float64 `json:"nilai_kendaraan"`
		DPDibayar      float64 `json:"dp_dibayar"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
		return
	}

	requestDate, err := parseOptionalDate(req.RequestDate)
	if err != nil {
		httpx.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "request_date tidak valid", nil)
		return
	}

	item, err := h.service.CreateContract(r.Context(), actorFromContext(r.Context()), idempotencyKey, application.CreateContractInput{
		CustomerID:     req.CustomerID,
		MotorID:        req.MotorID,
		ProductID:      req.ProductID,
		RequestDate:    requestDate,
		TenorBulan:     req.TenorBulan,
		NilaiKendaraan: req.NilaiKendaraan,
		DPDibayar:      req.DPDibayar,
	})
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.Created(w, "Kontrak dibuat", item)
}

func (h *Handler) getContract(w http.ResponseWriter, r *http.Request) {
	contractID, ok := parsePathID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid contract id", nil)
		return
	}

	item, err := h.service.GetContractDetail(r.Context(), actorFromContext(r.Context()), contractID)
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "Detail kontrak", item)
}

func (h *Handler) patchContract(w http.ResponseWriter, r *http.Request) {
	contractID, ok := parsePathID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid contract id", nil)
		return
	}

	var req struct {
		MotorID    *int64   `json:"motor_id"`
		ProductID  *int64   `json:"product_id"`
		TenorBulan *int     `json:"tenor_bulan"`
		DPDibayar  *float64 `json:"dp_dibayar"`
		Notes      *string  `json:"notes"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
		return
	}

	item, err := h.service.UpdateContractApplication(r.Context(), actorFromContext(r.Context()), contractID, application.UpdateContractApplicationInput{
		MotorID:    req.MotorID,
		ProductID:  req.ProductID,
		TenorBulan: req.TenorBulan,
		DPDibayar:  req.DPDibayar,
		Notes:      req.Notes,
	})
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "Pengajuan kontrak berhasil diperbarui", item)
}

func (h *Handler) runScoring(w http.ResponseWriter, r *http.Request) {
	contractID, ok := parsePathID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid contract id", nil)
		return
	}

	var req struct {
		ForceDecision *string `json:"force_decision"`
		Notes         *string `json:"notes"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
		return
	}

	item, err := h.service.RunScoringStub(r.Context(), actorFromContext(r.Context()), contractID, application.ScoringStubInput{
		ForceDecision: req.ForceDecision,
		Notes:         req.Notes,
	})
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "Hasil scoring stub", item)
}

func (h *Handler) patchContractStatus(w http.ResponseWriter, r *http.Request) {
	contractID, ok := parsePathID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid contract id", nil)
		return
	}

	var req struct {
		Status string  `json:"status"`
		Reason *string `json:"reason"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
		return
	}
	if strings.TrimSpace(req.Status) == "" {
		httpx.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "status wajib diisi", nil)
		return
	}

	item, err := h.service.UpdateContractStatus(r.Context(), actorFromContext(r.Context()), contractID, application.UpdateContractStatusInput{
		Status: req.Status,
		Reason: req.Reason,
	})
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "Status kontrak terupdate", item)
}

func (h *Handler) createContractDocument(w http.ResponseWriter, r *http.Request) {
	contractID, ok := parsePathID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid contract id", nil)
		return
	}

	var req struct {
		FileName string  `json:"file_name"`
		FileSize float64 `json:"file_size"`
		FileType string  `json:"file_type"`
		FileURL  string  `json:"file_url"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
		return
	}

	item, err := h.service.CreateContractDocument(r.Context(), actorFromContext(r.Context()), contractID, application.CreateContractDocumentInput{
		FileName: req.FileName,
		FileSize: req.FileSize,
		FileType: req.FileType,
		FileURL:  req.FileURL,
	})
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.Created(w, "Dokumen kontrak ditambahkan", item)
}

func (h *Handler) listContractTasks(w http.ResponseWriter, r *http.Request) {
	contractID, ok := parsePathID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid contract id", nil)
		return
	}

	items, err := h.service.ListContractTasks(r.Context(), actorFromContext(r.Context()), contractID)
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "Daftar task kontrak", items)
}

func (h *Handler) patchTask(w http.ResponseWriter, r *http.Request) {
	taskID, ok := parsePathID(r, "task_id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid task id", nil)
		return
	}

	var req struct {
		Status          *string `json:"status"`
		ActualStartDate *string `json:"actual_startdate"`
		ActualEndDate   *string `json:"actual_enddate"`
		CallFunction    *string `json:"call_function"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
		return
	}

	startDate, err := parseOptionalDate(req.ActualStartDate)
	if err != nil {
		httpx.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "actual_startdate tidak valid", nil)
		return
	}
	endDate, err := parseOptionalDate(req.ActualEndDate)
	if err != nil {
		httpx.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "actual_enddate tidak valid", nil)
		return
	}

	item, err := h.service.UpdateTask(r.Context(), actorFromContext(r.Context()), taskID, application.UpdateTaskInput{
		Status:          req.Status,
		ActualStartDate: startDate,
		ActualEndDate:   endDate,
		CallFunction:    req.CallFunction,
	})
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "Task diupdate", item)
}

func (h *Handler) createTaskAttribute(w http.ResponseWriter, r *http.Request) {
	taskID, ok := parsePathID(r, "task_id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid task id", nil)
		return
	}

	var req struct {
		TasaName   string  `json:"tasa_name"`
		TasaValue  *string `json:"tasa_value"`
		TasaStatus *string `json:"tasa_status"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
		return
	}

	item, err := h.service.CreateTaskAttribute(r.Context(), actorFromContext(r.Context()), taskID, application.CreateTaskAttributeInput{
		TasaName:   req.TasaName,
		TasaValue:  req.TasaValue,
		TasaStatus: req.TasaStatus,
	})
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.Created(w, "Atribut task ditambahkan", item)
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
