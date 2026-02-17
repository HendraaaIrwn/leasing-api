package application

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/hendra/honda-api-v1/internal/storage/domain"
)

var allowedFileTypes = map[string]struct{}{
	"png":  {},
	"jpg":  {},
	"jpeg": {},
	"pdf":  {},
	"doc":  {},
	"docx": {},
}

var allowedPurposes = map[string]struct{}{
	"contract_document": {},
	"task_evidence":     {},
	"motor_asset":       {},
	"customer_document": {},
}

// Service orchestrates storage use cases.
type Service struct {
	signer domain.Signer
}

// NewService builds storage use case service.
func NewService(signer domain.Signer) *Service {
	return &Service{signer: signer}
}

// Presign validates request and returns presigned upload data.
func (s *Service) Presign(input domain.PresignRequest) (domain.PresignData, error) {
	if strings.TrimSpace(input.FileName) == "" {
		return domain.PresignData{}, fmt.Errorf("file_name required: %w", domain.ErrValidation)
	}
	if input.FileSize <= 0 {
		return domain.PresignData{}, fmt.Errorf("file_size must be positive: %w", domain.ErrValidation)
	}

	fileType := strings.TrimSpace(strings.ToLower(input.FileType))
	if _, ok := allowedFileTypes[fileType]; !ok {
		return domain.PresignData{}, fmt.Errorf("file_type invalid: %w", domain.ErrValidation)
	}

	purpose := strings.TrimSpace(strings.ToLower(input.Purpose))
	if _, ok := allowedPurposes[purpose]; !ok {
		return domain.PresignData{}, fmt.Errorf("purpose invalid: %w", domain.ErrValidation)
	}

	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(input.FileName)), ".")
	if ext != "" && ext != fileType {
		return domain.PresignData{}, fmt.Errorf("file extension mismatch: %w", domain.ErrValidation)
	}

	return s.signer.Presign(domain.PresignRequest{
		FileName: strings.TrimSpace(input.FileName),
		FileType: fileType,
		FileSize: input.FileSize,
		Purpose:  purpose,
	})
}

// MapErrorToHTTP maps storage errors to HTTP status and code.
func MapErrorToHTTP(err error) (int, string) {
	switch {
	case err == nil:
		return 200, ""
	case errors.Is(err, domain.ErrValidation):
		return 422, "VALIDATION_ERROR"
	default:
		return 500, "INTERNAL_ERROR"
	}
}
