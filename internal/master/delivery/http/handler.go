package httpdelivery

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/hendra/honda-api-v1/internal/master/application"
	"github.com/hendra/honda-api-v1/internal/platform/httpx"
	"github.com/hendra/honda-api-v1/internal/platform/web"
)

const permissionManageUser = "manage_user"

// Handler exposes master endpoints via HTTP.
type Handler struct {
	service *application.Service
}

// NewHandler creates master delivery handler.
func NewHandler(service *application.Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes wires master endpoints for phase 3.
func (h *Handler) RegisterRoutes(router *web.Router) {
	router.Register(http.MethodGet, "/masters/provinces", false, "", h.listProvinces)
	router.Register(http.MethodGet, "/masters/kabupaten", false, "", h.listKabupaten)
	router.Register(http.MethodGet, "/masters/kecamatan", false, "", h.listKecamatan)
	router.Register(http.MethodGet, "/masters/kelurahan", false, "", h.listKelurahan)
	router.Register(http.MethodPost, "/masters/locations", false, "", h.createLocation)
	router.Register(http.MethodGet, "/masters/locations/{id}", false, "", h.getLocation)
	router.Register(http.MethodGet, "/masters/template-tasks", false, "", h.listTemplateTasks)
	router.Register(http.MethodPost, "/masters/template-tasks", false, permissionManageUser, h.createTemplateTask)
	router.Register(http.MethodGet, "/masters/template-tasks/{id}/attributes", false, "", h.listTemplateTaskAttributes)
	router.Register(http.MethodPost, "/masters/template-tasks/{id}/attributes", false, permissionManageUser, h.createTemplateTaskAttribute)
}

func (h *Handler) listProvinces(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ListProvinces(r.Context())
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "List provinsi", items)
}

func (h *Handler) listKabupaten(w http.ResponseWriter, r *http.Request) {
	provID, ok := parseInt64Query(r, "prov_id")
	if !ok {
		httpx.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "prov_id wajib angka positif", nil)
		return
	}

	items, err := h.service.ListKabupatenByProvID(r.Context(), provID)
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "List kabupaten", items)
}

func (h *Handler) listKecamatan(w http.ResponseWriter, r *http.Request) {
	kabID, ok := parseInt64Query(r, "kab_id")
	if !ok {
		httpx.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "kab_id wajib angka positif", nil)
		return
	}

	items, err := h.service.ListKecamatanByKabID(r.Context(), kabID)
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "List kecamatan", items)
}

func (h *Handler) listKelurahan(w http.ResponseWriter, r *http.Request) {
	kecID, ok := parseInt64Query(r, "kec_id")
	if !ok {
		httpx.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "kec_id wajib angka positif", nil)
		return
	}

	items, err := h.service.ListKelurahanByKecID(r.Context(), kecID)
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "List kelurahan", items)
}

func (h *Handler) createLocation(w http.ResponseWriter, r *http.Request) {
	var req struct {
		StreetAddress *string  `json:"street_address"`
		PostalCode    *string  `json:"postal_code"`
		Longitude     *float64 `json:"longitude"`
		Latitude      *float64 `json:"latitude"`
		KelID         int64    `json:"kel_id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
		return
	}

	item, err := h.service.CreateLocation(r.Context(), application.CreateLocationInput{
		StreetAddress: req.StreetAddress,
		PostalCode:    req.PostalCode,
		Longitude:     req.Longitude,
		Latitude:      req.Latitude,
		KelID:         req.KelID,
	})
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.Created(w, "Lokasi dibuat", item)
}

func (h *Handler) getLocation(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePathID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid location id", nil)
		return
	}

	item, err := h.service.GetLocation(r.Context(), id)
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "Detail lokasi", item)
}

func (h *Handler) listTemplateTasks(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ListTemplateTasks(r.Context())
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "List template task", items)
}

func (h *Handler) createTemplateTask(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TetaName     string  `json:"teta_name"`
		TetaRoleID   int64   `json:"teta_role_id"`
		Description  *string `json:"description"`
		SequenceNo   int     `json:"sequence_no"`
		IsRequired   *bool   `json:"is_required"`
		CallFunction *string `json:"call_function"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
		return
	}

	item, err := h.service.CreateTemplateTask(r.Context(), application.CreateTemplateTaskInput{
		TetaName:     req.TetaName,
		TetaRoleID:   req.TetaRoleID,
		Description:  req.Description,
		SequenceNo:   req.SequenceNo,
		IsRequired:   req.IsRequired,
		CallFunction: req.CallFunction,
	})
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.Created(w, "Template task dibuat", item)
}

func (h *Handler) listTemplateTaskAttributes(w http.ResponseWriter, r *http.Request) {
	taskID, ok := parsePathID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid template task id", nil)
		return
	}

	items, err := h.service.ListTemplateTaskAttributes(r.Context(), taskID)
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.OK(w, "List atribut template task", items)
}

func (h *Handler) createTemplateTaskAttribute(w http.ResponseWriter, r *http.Request) {
	taskID, ok := parsePathID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid template task id", nil)
		return
	}

	var req struct {
		TetatName     string  `json:"tetat_name"`
		Description   *string `json:"description"`
		IsRequired    *bool   `json:"is_required"`
		AttributeType string  `json:"attribute_type"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
		return
	}

	item, err := h.service.CreateTemplateTaskAttribute(r.Context(), application.CreateTemplateTaskAttributeInput{
		TaskID:        taskID,
		TetatName:     req.TetatName,
		Description:   req.Description,
		IsRequired:    req.IsRequired,
		AttributeType: req.AttributeType,
	})
	if err != nil {
		handleError(w, err)
		return
	}
	httpx.Created(w, "Atribut template task ditambahkan", item)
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

func parseInt64Query(r *http.Request, key string) (int64, bool) {
	raw := strings.TrimSpace(r.URL.Query().Get(key))
	if raw == "" {
		return 0, false
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value <= 0 {
		return 0, false
	}
	return value, true
}

func handleError(w http.ResponseWriter, err error) {
	status, code := application.MapErrorToHTTP(err)
	httpx.Error(w, status, code, err.Error(), nil)
}
