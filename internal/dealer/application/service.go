package application

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hendra/honda-api-v1/internal/dealer/domain"
)

var allowedMotorType = map[string]struct{}{
	"Classic": {},
	"Sport":   {},
	"Matic":   {},
	"Maxi":    {},
	"Bebek":   {},
}

var allowedStatusUnit = map[string]struct{}{
	"ready":    {},
	"booked":   {},
	"leased":   {},
	"returned": {},
	"repo":     {},
}

var allowedFileType = map[string]struct{}{
	"png":  {},
	"jpg":  {},
	"jpeg": {},
	"pdf":  {},
	"doc":  {},
	"docx": {},
}

// Service orchestrates dealer use cases.
type Service struct {
	repo domain.Repository
}

// NewService creates dealer service.
func NewService(repo domain.Repository) *Service {
	return &Service{repo: repo}
}

// ListMotorTypes returns motor type masters.
func (s *Service) ListMotorTypes(ctx context.Context) ([]domain.MotorType, error) {
	return s.repo.ListMotorTypes(ctx)
}

// ListMotors returns filtered motor list.
func (s *Service) ListMotors(ctx context.Context, filter domain.MotorFilter, page, limit int) ([]domain.Motor, int, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	return s.repo.ListMotors(ctx, filter, page, limit)
}

// CreateMotor creates new motor record.
func (s *Service) CreateMotor(ctx context.Context, input CreateMotorInput) (domain.Motor, error) {
	if strings.TrimSpace(input.MotorType) == "" || input.Tahun <= 0 || strings.TrimSpace(input.NomorRangka) == "" || strings.TrimSpace(input.NomorMesin) == "" || input.HargaOTR <= 0 || input.MotorMotyID <= 0 {
		return domain.Motor{}, fmt.Errorf("missing required field: %w", domain.ErrValidation)
	}
	if _, ok := allowedMotorType[input.MotorType]; !ok {
		return domain.Motor{}, fmt.Errorf("motor_type invalid: %w", domain.ErrValidation)
	}

	statusUnit := "ready"
	if input.StatusUnit != nil {
		status := strings.TrimSpace(*input.StatusUnit)
		if _, ok := allowedStatusUnit[status]; !ok {
			return domain.Motor{}, fmt.Errorf("status_unit invalid: %w", domain.ErrValidation)
		}
		statusUnit = status
	}
	merk := "Honda"
	if input.Merk != nil && strings.TrimSpace(*input.Merk) != "" {
		merk = strings.TrimSpace(*input.Merk)
	}
	now := time.Now().UTC().Truncate(time.Second)

	motor := domain.Motor{
		Merk:        merk,
		MotorType:   strings.TrimSpace(input.MotorType),
		Tahun:       input.Tahun,
		Warna:       normalizeOptional(input.Warna),
		NomorRangka: strings.TrimSpace(input.NomorRangka),
		NomorMesin:  strings.TrimSpace(input.NomorMesin),
		CCMesin:     normalizeOptional(input.CCMesin),
		NomorPolisi: normalizeOptional(input.NomorPolisi),
		StatusUnit:  statusUnit,
		HargaOTR:    input.HargaOTR,
		MotorMotyID: input.MotorMotyID,
		CreatedAt:   now,
	}
	return s.repo.CreateMotor(ctx, motor)
}

// GetMotorDetail returns a motor with asset list.
func (s *Service) GetMotorDetail(ctx context.Context, motorID int64) (domain.MotorDetail, error) {
	if motorID <= 0 {
		return domain.MotorDetail{}, fmt.Errorf("motor id invalid: %w", domain.ErrValidation)
	}
	motor, err := s.repo.FindMotorByID(ctx, motorID)
	if err != nil {
		return domain.MotorDetail{}, err
	}
	assets, err := s.repo.ListMotorAssets(ctx, motorID)
	if err != nil {
		return domain.MotorDetail{}, err
	}
	return domain.MotorDetail{Motor: motor, Assets: assets}, nil
}

// UpdateMotor patches mutable motor fields.
func (s *Service) UpdateMotor(ctx context.Context, input UpdateMotorInput) (domain.Motor, error) {
	if input.MotorID <= 0 {
		return domain.Motor{}, fmt.Errorf("motor id invalid: %w", domain.ErrValidation)
	}
	motor, err := s.repo.FindMotorByID(ctx, input.MotorID)
	if err != nil {
		return domain.Motor{}, err
	}
	if input.Warna != nil {
		motor.Warna = normalizeOptional(input.Warna)
	}
	if input.NomorPolisi != nil {
		motor.NomorPolisi = normalizeOptional(input.NomorPolisi)
	}
	if input.StatusUnit != nil {
		status := strings.TrimSpace(*input.StatusUnit)
		if _, ok := allowedStatusUnit[status]; !ok {
			return domain.Motor{}, fmt.Errorf("status_unit invalid: %w", domain.ErrValidation)
		}
		motor.StatusUnit = status
	}
	if input.HargaOTR != nil {
		if *input.HargaOTR <= 0 {
			return domain.Motor{}, fmt.Errorf("harga_otr must be positive: %w", domain.ErrValidation)
		}
		motor.HargaOTR = *input.HargaOTR
	}
	return s.repo.UpdateMotor(ctx, motor)
}

// CreateMotorAsset adds asset to motor unit.
func (s *Service) CreateMotorAsset(ctx context.Context, input CreateMotorAssetInput) (domain.MotorAsset, error) {
	if input.MotorID <= 0 || strings.TrimSpace(input.FileName) == "" || strings.TrimSpace(input.FileURL) == "" || input.FileSize <= 0 {
		return domain.MotorAsset{}, fmt.Errorf("missing required field: %w", domain.ErrValidation)
	}
	fileType := strings.TrimSpace(strings.ToLower(input.FileType))
	if _, ok := allowedFileType[fileType]; !ok {
		return domain.MotorAsset{}, fmt.Errorf("file_type invalid: %w", domain.ErrValidation)
	}

	asset := domain.MotorAsset{
		FileName:  strings.TrimSpace(input.FileName),
		FileSize:  input.FileSize,
		FileType:  fileType,
		FileURL:   strings.TrimSpace(input.FileURL),
		CreatedAt: time.Now().UTC().Truncate(time.Second),
	}
	return s.repo.CreateMotorAsset(ctx, input.MotorID, asset)
}

// CreateCustomer creates new customer record.
func (s *Service) CreateCustomer(ctx context.Context, input CreateCustomerInput) (domain.Customer, error) {
	if len(strings.TrimSpace(input.NIK)) != 16 || strings.TrimSpace(input.NamaLengkap) == "" || strings.TrimSpace(input.NoHP) == "" {
		return domain.Customer{}, fmt.Errorf("missing required field: %w", domain.ErrValidation)
	}

	now := time.Now().UTC().Truncate(time.Second)
	customer := domain.Customer{
		NIK:          strings.TrimSpace(input.NIK),
		NamaLengkap:  strings.TrimSpace(input.NamaLengkap),
		TanggalLahir: input.TanggalLahir,
		NoHP:         strings.TrimSpace(input.NoHP),
		Email:        normalizeOptional(input.Email),
		Pekerjaan:    normalizeOptional(input.Pekerjaan),
		Perusahaan:   normalizeOptional(input.Perusahaan),
		Salary:       input.Salary,
		LocationID:   input.LocationID,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	return s.repo.CreateCustomer(ctx, customer)
}

// GetCustomer returns detail customer by id.
func (s *Service) GetCustomer(ctx context.Context, customerID int64) (domain.Customer, error) {
	if customerID <= 0 {
		return domain.Customer{}, fmt.Errorf("customer id invalid: %w", domain.ErrValidation)
	}
	return s.repo.FindCustomerByID(ctx, customerID)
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

// MapErrorToHTTP maps dealer errors to status and code.
func MapErrorToHTTP(err error) (int, string) {
	switch {
	case err == nil:
		return 200, ""
	case errors.Is(err, domain.ErrNotFound):
		return 404, "NOT_FOUND"
	case errors.Is(err, domain.ErrConflict):
		return 409, "CONFLICT"
	case errors.Is(err, domain.ErrValidation):
		return 422, "VALIDATION_ERROR"
	default:
		return 500, "INTERNAL_ERROR"
	}
}
