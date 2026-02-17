package httpdelivery

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/hendra/honda-api-v1/internal/dealer/application"
	"github.com/hendra/honda-api-v1/internal/dealer/domain"
	"github.com/hendra/honda-api-v1/internal/platform/httpx"
	"github.com/hendra/honda-api-v1/internal/platform/web"
)

const (
	permissionManageUser     = "manage_user"
	permissionCreateContract = "create_contract"
	permissionViewContract   = "view_contract"
)

// Handler exposes dealer endpoints.
type Handler struct {
	service *application.Service
}

// NewHandler creates dealer HTTP handler.
func NewHandler(service *application.Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes wires dealer endpoints for phase 4.
func (h *Handler) RegisterRoutes(router *web.Router) {
	router.Register(http.MethodGet, "/dealer/motor-types", false, "", h.listMotorTypes)
	router.Register(http.MethodGet, "/dealer/motors", false, "", h.listMotors)
	router.Register(http.MethodPost, "/dealer/motors", false, permissionManageUser, h.createMotor)
	router.Register(http.MethodGet, "/dealer/motors/{id}", false, "", h.getMotor)
	router.Register(http.MethodPatch, "/dealer/motors/{id}", false, permissionManageUser, h.patchMotor)
	router.Register(http.MethodPost, "/dealer/motors/{id}/assets", false, permissionManageUser, h.createMotorAsset)
	router.Register(http.MethodPost, "/dealer/customers", false, permissionCreateContract, h.createCustomer)
	router.Register(http.MethodGet, "/dealer/customers/{id}", false, permissionViewContract, h.getCustomer)
}

func (h *Handler) listMotorTypes(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ListMotorTypes(r.Context())
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "List tipe motor", items)
}

func (h *Handler) listMotors(w http.ResponseWriter, r *http.Request) {
	page := parseIntQuery(r, "page", 1)
	limit := parseIntQuery(r, "limit", 20)

	filter := domain.MotorFilter{}
	if q := strings.TrimSpace(r.URL.Query().Get("q")); q != "" {
		filter.Q = &q
	}
	if motorType := strings.TrimSpace(r.URL.Query().Get("motor_type")); motorType != "" {
		filter.MotorType = &motorType
	}
	if status := strings.TrimSpace(r.URL.Query().Get("status_unit")); status != "" {
		filter.Status = &status
	}
	if yearRaw := strings.TrimSpace(r.URL.Query().Get("year")); yearRaw != "" {
		year, err := strconv.Atoi(yearRaw)
		if err != nil || year <= 0 {
			httpx.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "year tidak valid", nil)
			return
		}
		filter.Year = &year
	}
	if minRaw := strings.TrimSpace(r.URL.Query().Get("min_price")); minRaw != "" {
		min, err := strconv.ParseFloat(minRaw, 64)
		if err != nil {
			httpx.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "min_price tidak valid", nil)
			return
		}
		filter.MinPrice = &min
	}
	if maxRaw := strings.TrimSpace(r.URL.Query().Get("max_price")); maxRaw != "" {
		max, err := strconv.ParseFloat(maxRaw, 64)
		if err != nil {
			httpx.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "max_price tidak valid", nil)
			return
		}
		filter.MaxPrice = &max
	}

	items, total, err := h.service.ListMotors(r.Context(), filter, page, limit)
	if err != nil {
		handleError(w, err)
		return
	}
	meta := map[string]any{"page": page, "limit": limit, "total": total, "total_pages": totalPages(total, limit)}
	httpx.WriteJSON(w, http.StatusOK, httpx.BaseResponse{Success: true, Message: "List motor", Data: items, Meta: meta})
}

func (h *Handler) createMotor(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Merk        *string `json:"merk"`
		MotorType   string  `json:"motor_type"`
		Tahun       int     `json:"tahun"`
		Warna       *string `json:"warna"`
		NomorRangka string  `json:"nomor_rangka"`
		NomorMesin  string  `json:"nomor_mesin"`
		CCMesin     *string `json:"cc_mesin"`
		NomorPolisi *string `json:"nomor_polisi"`
		StatusUnit  *string `json:"status_unit"`
		HargaOTR    float64 `json:"harga_otr"`
		MotorMotyID int64   `json:"motor_moty_id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
		return
	}

	motor, err := h.service.CreateMotor(r.Context(), application.CreateMotorInput{
		Merk:        req.Merk,
		MotorType:   strings.TrimSpace(req.MotorType),
		Tahun:       req.Tahun,
		Warna:       req.Warna,
		NomorRangka: strings.TrimSpace(req.NomorRangka),
		NomorMesin:  strings.TrimSpace(req.NomorMesin),
		CCMesin:     req.CCMesin,
		NomorPolisi: req.NomorPolisi,
		StatusUnit:  req.StatusUnit,
		HargaOTR:    req.HargaOTR,
		MotorMotyID: req.MotorMotyID,
	})
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.Created(w, "Motor dibuat", motor)
}

func (h *Handler) getMotor(w http.ResponseWriter, r *http.Request) {
	motorID, ok := parsePathID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid motor id", nil)
		return
	}

	item, err := h.service.GetMotorDetail(r.Context(), motorID)
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "Detail motor", item)
}

func (h *Handler) patchMotor(w http.ResponseWriter, r *http.Request) {
	motorID, ok := parsePathID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid motor id", nil)
		return
	}

	var req struct {
		Warna       *string  `json:"warna"`
		NomorPolisi *string  `json:"nomor_polisi"`
		StatusUnit  *string  `json:"status_unit"`
		HargaOTR    *float64 `json:"harga_otr"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
		return
	}

	item, err := h.service.UpdateMotor(r.Context(), application.UpdateMotorInput{
		MotorID:     motorID,
		Warna:       req.Warna,
		NomorPolisi: req.NomorPolisi,
		StatusUnit:  req.StatusUnit,
		HargaOTR:    req.HargaOTR,
	})
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "Motor diupdate", item)
}

func (h *Handler) createMotorAsset(w http.ResponseWriter, r *http.Request) {
	motorID, ok := parsePathID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid motor id", nil)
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

	item, err := h.service.CreateMotorAsset(r.Context(), application.CreateMotorAssetInput{
		MotorID:  motorID,
		FileName: strings.TrimSpace(req.FileName),
		FileSize: req.FileSize,
		FileType: strings.TrimSpace(req.FileType),
		FileURL:  strings.TrimSpace(req.FileURL),
	})
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.Created(w, "Asset dibuat", item)
}

func (h *Handler) createCustomer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		NIK          string   `json:"nik"`
		NamaLengkap  string   `json:"nama_lengkap"`
		TanggalLahir *string  `json:"tanggal_lahir"`
		NoHP         string   `json:"no_hp"`
		Email        *string  `json:"email"`
		Pekerjaan    *string  `json:"pekerjaan"`
		Perusahaan   *string  `json:"perusahaan"`
		Salary       *float64 `json:"salary"`
		LocationID   *int64   `json:"location_id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
		return
	}

	var dob *time.Time
	if req.TanggalLahir != nil {
		parsed, err := time.Parse("2006-01-02", strings.TrimSpace(*req.TanggalLahir))
		if err != nil {
			httpx.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "tanggal_lahir tidak valid", nil)
			return
		}
		parsed = parsed.UTC()
		dob = &parsed
	}

	customer, err := h.service.CreateCustomer(r.Context(), application.CreateCustomerInput{
		NIK:          strings.TrimSpace(req.NIK),
		NamaLengkap:  strings.TrimSpace(req.NamaLengkap),
		TanggalLahir: dob,
		NoHP:         strings.TrimSpace(req.NoHP),
		Email:        req.Email,
		Pekerjaan:    req.Pekerjaan,
		Perusahaan:   req.Perusahaan,
		Salary:       req.Salary,
		LocationID:   req.LocationID,
	})
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.Created(w, "Customer dibuat", customer)
}

func (h *Handler) getCustomer(w http.ResponseWriter, r *http.Request) {
	customerID, ok := parsePathID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid customer id", nil)
		return
	}

	customer, err := h.service.GetCustomer(r.Context(), customerID)
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "Detail customer", customer)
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
