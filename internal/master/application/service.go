package application

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hendra/honda-api-v1/internal/master/domain"
	"github.com/hendra/honda-api-v1/internal/platform/clock"
)

var allowedAttributeType = map[string]struct{}{
	"file":    {},
	"text":    {},
	"date":    {},
	"boolean": {},
	"number":  {},
}

// Service orchestrates master data use cases.
type Service struct {
	repo  domain.Repository
	clock clock.Clock
}

// NewService creates master use case service.
func NewService(repo domain.Repository, clk clock.Clock) *Service {
	return &Service{repo: repo, clock: clk}
}

// ListProvinces returns all province items.
func (s *Service) ListProvinces(ctx context.Context) ([]domain.Province, error) {
	return s.repo.ListProvinces(ctx)
}

// ListKabupatenByProvID returns kabupaten list by province.
func (s *Service) ListKabupatenByProvID(ctx context.Context, provID int64) ([]domain.Kabupaten, error) {
	if provID <= 0 {
		return nil, fmt.Errorf("prov_id must be positive: %w", domain.ErrValidation)
	}
	return s.repo.ListKabupatenByProvID(ctx, provID)
}

// ListKecamatanByKabID returns kecamatan list by kabupaten.
func (s *Service) ListKecamatanByKabID(ctx context.Context, kabID int64) ([]domain.Kecamatan, error) {
	if kabID <= 0 {
		return nil, fmt.Errorf("kab_id must be positive: %w", domain.ErrValidation)
	}
	return s.repo.ListKecamatanByKabID(ctx, kabID)
}

// ListKelurahanByKecID returns kelurahan list by kecamatan.
func (s *Service) ListKelurahanByKecID(ctx context.Context, kecID int64) ([]domain.Kelurahan, error) {
	if kecID <= 0 {
		return nil, fmt.Errorf("kec_id must be positive: %w", domain.ErrValidation)
	}
	return s.repo.ListKelurahanByKecID(ctx, kecID)
}

// CreateLocation stores location record.
func (s *Service) CreateLocation(ctx context.Context, input CreateLocationInput) (domain.Location, error) {
	if input.KelID <= 0 {
		return domain.Location{}, fmt.Errorf("kel_id required: %w", domain.ErrValidation)
	}

	location := domain.Location{
		StreetAddress: normalizeOptional(input.StreetAddress),
		PostalCode:    normalizeOptional(input.PostalCode),
		Longitude:     input.Longitude,
		Latitude:      input.Latitude,
		KelID:         &input.KelID,
	}
	return s.repo.CreateLocation(ctx, location)
}

// GetLocation returns single location by id.
func (s *Service) GetLocation(ctx context.Context, locationID int64) (domain.Location, error) {
	if locationID <= 0 {
		return domain.Location{}, fmt.Errorf("location id invalid: %w", domain.ErrValidation)
	}
	return s.repo.FindLocationByID(ctx, locationID)
}

// ListTemplateTasks returns all template tasks.
func (s *Service) ListTemplateTasks(ctx context.Context) ([]domain.TemplateTask, error) {
	return s.repo.ListTemplateTasks(ctx)
}

// CreateTemplateTask stores new template task record.
func (s *Service) CreateTemplateTask(ctx context.Context, input CreateTemplateTaskInput) (domain.TemplateTask, error) {
	if strings.TrimSpace(input.TetaName) == "" {
		return domain.TemplateTask{}, fmt.Errorf("teta_name required: %w", domain.ErrValidation)
	}
	if input.TetaRoleID <= 0 {
		return domain.TemplateTask{}, fmt.Errorf("teta_role_id required: %w", domain.ErrValidation)
	}
	if input.SequenceNo <= 0 {
		return domain.TemplateTask{}, fmt.Errorf("sequence_no required: %w", domain.ErrValidation)
	}
	isRequired := true
	if input.IsRequired != nil {
		isRequired = *input.IsRequired
	}

	now := s.clock.Now().UTC().Truncate(time.Second)
	task := domain.TemplateTask{
		TetaName:     strings.TrimSpace(input.TetaName),
		TetaRoleID:   input.TetaRoleID,
		Description:  normalizeOptional(input.Description),
		SequenceNo:   input.SequenceNo,
		IsRequired:   isRequired,
		CallFunction: normalizeOptional(input.CallFunction),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	return s.repo.CreateTemplateTask(ctx, task)
}

// ListTemplateTaskAttributes lists attributes by task id.
func (s *Service) ListTemplateTaskAttributes(ctx context.Context, taskID int64) ([]domain.TemplateTaskAttribute, error) {
	if taskID <= 0 {
		return nil, fmt.Errorf("task id invalid: %w", domain.ErrValidation)
	}
	return s.repo.ListTemplateTaskAttributes(ctx, taskID)
}

// CreateTemplateTaskAttribute adds attribute to existing task.
func (s *Service) CreateTemplateTaskAttribute(ctx context.Context, input CreateTemplateTaskAttributeInput) (domain.TemplateTaskAttribute, error) {
	if input.TaskID <= 0 {
		return domain.TemplateTaskAttribute{}, fmt.Errorf("task id invalid: %w", domain.ErrValidation)
	}
	if strings.TrimSpace(input.TetatName) == "" {
		return domain.TemplateTaskAttribute{}, fmt.Errorf("tetat_name required: %w", domain.ErrValidation)
	}
	attributeType := strings.TrimSpace(strings.ToLower(input.AttributeType))
	if _, ok := allowedAttributeType[attributeType]; !ok {
		return domain.TemplateTaskAttribute{}, fmt.Errorf("attribute_type invalid: %w", domain.ErrValidation)
	}
	isRequired := true
	if input.IsRequired != nil {
		isRequired = *input.IsRequired
	}

	attribute := domain.TemplateTaskAttribute{
		TetatName:     strings.TrimSpace(input.TetatName),
		Description:   normalizeOptional(input.Description),
		IsRequired:    isRequired,
		AttributeType: attributeType,
		CreatedAt:     s.clock.Now().UTC().Truncate(time.Second),
	}
	return s.repo.CreateTemplateTaskAttribute(ctx, input.TaskID, attribute)
}

func normalizeOptional(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

// MapErrorToHTTP maps master errors to status and code.
func MapErrorToHTTP(err error) (int, string) {
	switch {
	case err == nil:
		return 200, ""
	case errors.Is(err, domain.ErrNotFound):
		return 404, "NOT_FOUND"
	case errors.Is(err, domain.ErrValidation):
		return 422, "VALIDATION_ERROR"
	default:
		return 500, "INTERNAL_ERROR"
	}
}
