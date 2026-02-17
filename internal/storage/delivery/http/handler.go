package httpdelivery

import (
	"encoding/json"
	"net/http"

	"github.com/hendra/honda-api-v1/internal/platform/httpx"
	"github.com/hendra/honda-api-v1/internal/platform/web"
	"github.com/hendra/honda-api-v1/internal/storage/application"
	"github.com/hendra/honda-api-v1/internal/storage/domain"
)

// Handler exposes storage endpoints.
type Handler struct {
	service *application.Service
}

// NewHandler creates storage delivery handler.
func NewHandler(service *application.Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes wires storage endpoint(s) for phase 3.
func (h *Handler) RegisterRoutes(router *web.Router) {
	router.Register(http.MethodPost, "/files/presign", false, "", h.presign)
}

func (h *Handler) presign(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FileName string  `json:"file_name"`
		FileType string  `json:"file_type"`
		FileSize float64 `json:"file_size"`
		Purpose  string  `json:"purpose"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid json body", nil)
		return
	}

	data, err := h.service.Presign(domain.PresignRequest{
		FileName: req.FileName,
		FileType: req.FileType,
		FileSize: req.FileSize,
		Purpose:  req.Purpose,
	})
	if err != nil {
		status, code := application.MapErrorToHTTP(err)
		httpx.Error(w, status, code, err.Error(), nil)
		return
	}

	httpx.OK(w, "Presigned URL berhasil dibuat", data)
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
