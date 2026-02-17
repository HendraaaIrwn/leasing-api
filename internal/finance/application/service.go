package application

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/hendra/honda-api-v1/internal/finance/domain"
)

var allowedPaymentMethod = map[string]struct{}{
	"transfer":        {},
	"tunai":           {},
	"virtual_account": {},
	"minimarket":      {},
}

const (
	roleSuperAdmin  = "SUPER_ADMIN"
	roleAdminCabang = "ADMIN_CABANG"
	roleSales       = "SALES"
	roleSurveyor    = "SURVEYOR"
	roleCollection  = "COLLECTION"
	roleFinance     = "FINANCE"
	roleCustomer    = "CUSTOMER"
)

// Service orchestrates finance use cases.
type Service struct {
	repo domain.Repository
}

// NewService creates finance use case service.
func NewService(repo domain.Repository) *Service {
	return &Service{repo: repo}
}

// GenerateSchedules builds payment schedule entries based on contract finance values.
func (s *Service) GenerateSchedules(ctx context.Context, actor Actor, contractID int64, idempotencyKey string, input GenerateScheduleInput) ([]domain.PaymentSchedule, error) {
	cleanKey := strings.TrimSpace(idempotencyKey)
	if cleanKey == "" || len(cleanKey) < 8 {
		return nil, fmt.Errorf("invalid idempotency key: %w", domain.ErrValidation)
	}
	if contractID <= 0 {
		return nil, fmt.Errorf("contract id invalid: %w", domain.ErrValidation)
	}

	existingContractID, err := s.repo.FindScheduleGenerationContractByIdempotencyKey(ctx, cleanKey)
	if err == nil {
		if existingContractID != contractID {
			return nil, fmt.Errorf("idempotency key belongs to different contract: %w", domain.ErrConflict)
		}
		return s.repo.ListSchedulesByContractID(ctx, contractID)
	}
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}

	contract, err := s.authorizeContractAccess(ctx, actor, contractID)
	if err != nil {
		return nil, err
	}
	if contract.Status != domain.ContractStatusApproved && contract.Status != domain.ContractStatusActive {
		return nil, fmt.Errorf("contract status must be approved/active: %w", domain.ErrValidation)
	}
	if contract.TenorBulan <= 0 || contract.PokokPinjaman <= 0 || contract.TotalPinjaman <= 0 {
		return nil, fmt.Errorf("contract finance value invalid: %w", domain.ErrValidation)
	}

	existingSchedules, err := s.repo.ListSchedulesByContractID(ctx, contractID)
	if err == nil && len(existingSchedules) > 0 {
		return nil, fmt.Errorf("schedules already generated: %w", domain.ErrValidation)
	}
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}

	startDate := resolveStartDate(contract, input.StartDate)
	built := buildSchedules(contract, startDate)
	created, err := s.repo.CreateSchedules(ctx, contractID, built)
	if err != nil {
		return nil, err
	}
	if err := s.repo.SaveScheduleGenerationIdempotencyKey(ctx, cleanKey, contractID); err != nil {
		if errors.Is(err, domain.ErrConflict) {
			return s.repo.ListSchedulesByContractID(ctx, contractID)
		}
		return nil, err
	}
	return created, nil
}

// ListSchedules returns schedule list by contract id.
func (s *Service) ListSchedules(ctx context.Context, actor Actor, contractID int64) ([]domain.PaymentSchedule, error) {
	if contractID <= 0 {
		return nil, fmt.Errorf("contract id invalid: %w", domain.ErrValidation)
	}
	if _, err := s.authorizeContractAccess(ctx, actor, contractID); err != nil {
		return nil, err
	}
	return s.repo.ListSchedulesByContractID(ctx, contractID)
}

// RecordPayment posts payment and applies allocation oldest due first.
func (s *Service) RecordPayment(ctx context.Context, actor Actor, idempotencyKey string, input CreatePaymentInput) (domain.Payment, error) {
	cleanKey := strings.TrimSpace(idempotencyKey)
	if cleanKey == "" || len(cleanKey) < 8 {
		return domain.Payment{}, fmt.Errorf("invalid idempotency key: %w", domain.ErrValidation)
	}

	existing, err := s.repo.FindPaymentByIdempotencyKey(ctx, cleanKey)
	if err == nil {
		return existing, nil
	}
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return domain.Payment{}, err
	}

	if strings.TrimSpace(input.NomorBukti) == "" || input.JumlahBayar <= 0 || input.ContractID <= 0 || input.TanggalBayar.IsZero() {
		return domain.Payment{}, fmt.Errorf("missing required field: %w", domain.ErrValidation)
	}
	method := strings.TrimSpace(strings.ToLower(input.MetodePembayaran))
	if _, ok := allowedPaymentMethod[method]; !ok {
		return domain.Payment{}, fmt.Errorf("metode_pembayaran invalid: %w", domain.ErrValidation)
	}

	contract, err := s.authorizeContractAccess(ctx, actor, input.ContractID)
	if err != nil {
		return domain.Payment{}, err
	}
	if contract.Status != domain.ContractStatusActive {
		return domain.Payment{}, fmt.Errorf("payment only allowed on active contract: %w", domain.ErrValidation)
	}

	_, err = s.repo.FindPaymentByNomorBukti(ctx, strings.TrimSpace(input.NomorBukti))
	if err == nil {
		return domain.Payment{}, fmt.Errorf("nomor_bukti already exists: %w", domain.ErrConflict)
	}
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return domain.Payment{}, err
	}

	schedules, err := s.repo.ListSchedulesByContractID(ctx, input.ContractID)
	if err != nil {
		return domain.Payment{}, err
	}
	if len(schedules) == 0 {
		return domain.Payment{}, fmt.Errorf("schedule not generated: %w", domain.ErrValidation)
	}

	sort.Slice(schedules, func(i, j int) bool {
		if schedules[i].JatuhTempo.Equal(schedules[j].JatuhTempo) {
			if schedules[i].AngsuranKe == schedules[j].AngsuranKe {
				return schedules[i].ScheduleID < schedules[j].ScheduleID
			}
			return schedules[i].AngsuranKe < schedules[j].AngsuranKe
		}
		return schedules[i].JatuhTempo.Before(schedules[j].JatuhTempo)
	})

	candidates, err := s.pickCandidates(ctx, input.ScheduleID, schedules)
	if err != nil {
		return domain.Payment{}, err
	}
	allocations, err := s.allocateAmount(ctx, candidates, input.JumlahBayar, input.ScheduleID != nil)
	if err != nil {
		return domain.Payment{}, err
	}

	payment := domain.Payment{
		NomorBukti:       strings.TrimSpace(input.NomorBukti),
		JumlahBayar:      round2(input.JumlahBayar),
		TanggalBayar:     dateOnly(input.TanggalBayar),
		MetodePembayaran: method,
		Provider:         normalizeOptional(input.Provider),
		ContractID:       input.ContractID,
		ScheduleID:       input.ScheduleID,
		CreatedAt:        time.Now().UTC().Truncate(time.Second),
	}
	created, err := s.repo.CreatePayment(ctx, payment)
	if err != nil {
		return domain.Payment{}, err
	}
	for i := range allocations {
		allocations[i].PaymentID = created.PaymentID
	}
	if err := s.repo.CreatePaymentAllocations(ctx, created.PaymentID, allocations); err != nil {
		return domain.Payment{}, err
	}

	if err := s.updateScheduleStatuses(ctx, allocations, created.TanggalBayar); err != nil {
		return domain.Payment{}, err
	}
	if err := s.repo.SavePaymentIdempotencyKey(ctx, cleanKey, created.PaymentID); err != nil {
		if errors.Is(err, domain.ErrConflict) {
			return s.repo.FindPaymentByIdempotencyKey(ctx, cleanKey)
		}
		return domain.Payment{}, err
	}
	return created, nil
}

// ListPayments returns payment history per contract.
func (s *Service) ListPayments(ctx context.Context, actor Actor, contractID int64) ([]domain.Payment, error) {
	if contractID <= 0 {
		return nil, fmt.Errorf("contract id invalid: %w", domain.ErrValidation)
	}
	if _, err := s.authorizeContractAccess(ctx, actor, contractID); err != nil {
		return nil, err
	}
	return s.repo.ListPaymentsByContractID(ctx, contractID)
}

func (s *Service) pickCandidates(ctx context.Context, scheduleID *int64, schedules []domain.PaymentSchedule) ([]domain.PaymentSchedule, error) {
	if scheduleID != nil {
		if *scheduleID <= 0 {
			return nil, fmt.Errorf("schedule_id invalid: %w", domain.ErrValidation)
		}
		for _, schedule := range schedules {
			if schedule.ScheduleID == *scheduleID {
				paid, err := s.repo.GetAllocatedTotalByScheduleID(ctx, schedule.ScheduleID)
				if err != nil {
					return nil, err
				}
				if outstanding(schedule.TotalTagihan, paid) <= 0 {
					return nil, fmt.Errorf("schedule already paid: %w", domain.ErrValidation)
				}
				return []domain.PaymentSchedule{schedule}, nil
			}
		}
		return nil, fmt.Errorf("schedule not found in contract: %w", domain.ErrNotFound)
	}

	items := make([]domain.PaymentSchedule, 0, len(schedules))
	for _, schedule := range schedules {
		paid, err := s.repo.GetAllocatedTotalByScheduleID(ctx, schedule.ScheduleID)
		if err != nil {
			return nil, err
		}
		if outstanding(schedule.TotalTagihan, paid) <= 0 {
			continue
		}
		items = append(items, schedule)
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("all schedules already paid: %w", domain.ErrValidation)
	}
	return items, nil
}

func (s *Service) allocateAmount(ctx context.Context, candidates []domain.PaymentSchedule, amount float64, singleSchedule bool) ([]domain.PaymentAllocation, error) {
	remaining := round2(amount)
	allocations := make([]domain.PaymentAllocation, 0)

	for _, schedule := range candidates {
		if remaining <= 0 {
			break
		}
		paid, err := s.repo.GetAllocatedTotalByScheduleID(ctx, schedule.ScheduleID)
		if err != nil {
			return nil, err
		}
		remainSchedule := outstanding(schedule.TotalTagihan, paid)
		if remainSchedule <= 0 {
			continue
		}
		allocated := minFloat(remaining, remainSchedule)
		allocated = round2(allocated)
		if allocated <= 0 {
			continue
		}

		allocations = append(allocations, domain.PaymentAllocation{
			ScheduleID: schedule.ScheduleID,
			Amount:     allocated,
		})
		remaining = round2(remaining - allocated)

		if singleSchedule {
			break
		}
	}

	if remaining > 0 {
		if singleSchedule {
			return nil, fmt.Errorf("jumlah_bayar melebihi outstanding schedule: %w", domain.ErrValidation)
		}
		return nil, fmt.Errorf("jumlah_bayar melebihi outstanding kontrak: %w", domain.ErrValidation)
	}
	if len(allocations) == 0 {
		return nil, fmt.Errorf("no payable schedule found: %w", domain.ErrValidation)
	}
	return allocations, nil
}

func (s *Service) updateScheduleStatuses(ctx context.Context, allocations []domain.PaymentAllocation, paymentDate time.Time) error {
	seen := make(map[int64]struct{}, len(allocations))
	for _, allocation := range allocations {
		if _, ok := seen[allocation.ScheduleID]; ok {
			continue
		}
		seen[allocation.ScheduleID] = struct{}{}

		schedule, err := s.repo.FindScheduleByID(ctx, allocation.ScheduleID)
		if err != nil {
			return err
		}
		paid, err := s.repo.GetAllocatedTotalByScheduleID(ctx, schedule.ScheduleID)
		if err != nil {
			return err
		}
		remaining := outstanding(schedule.TotalTagihan, paid)
		switch {
		case remaining <= 0:
			schedule.StatusPembayaran = domain.ScheduleStatusPaid
			date := dateOnly(paymentDate)
			schedule.TanggalBayar = &date
		case paid > 0:
			schedule.StatusPembayaran = domain.ScheduleStatusPartial
			date := dateOnly(paymentDate)
			schedule.TanggalBayar = &date
		default:
			schedule.StatusPembayaran = domain.ScheduleStatusUnpaid
			schedule.TanggalBayar = nil
		}
		if _, err := s.repo.UpdateSchedule(ctx, schedule); err != nil {
			return err
		}
	}
	return nil
}

func resolveStartDate(contract domain.ContractBasis, requested *time.Time) time.Time {
	if requested != nil {
		return dateOnly(*requested)
	}
	if contract.TanggalMulaiCicil != nil {
		return dateOnly(*contract.TanggalMulaiCicil)
	}
	if contract.TanggalAkad != nil {
		return dateOnly(contract.TanggalAkad.AddDate(0, 1, 0))
	}
	return dateOnly(time.Now().UTC().AddDate(0, 1, 0))
}

func buildSchedules(contract domain.ContractBasis, startDate time.Time) []domain.PaymentSchedule {
	tenor := contract.TenorBulan
	pokokTotal := round2(contract.PokokPinjaman)
	marginTotal := round2(contract.TotalPinjaman - contract.PokokPinjaman)
	pokokPer := round2(pokokTotal / float64(tenor))
	marginPer := round2(marginTotal / float64(tenor))

	out := make([]domain.PaymentSchedule, 0, tenor)
	accPokok := 0.0
	accMargin := 0.0
	now := time.Now().UTC().Truncate(time.Second)
	for i := 1; i <= tenor; i++ {
		pokok := pokokPer
		margin := marginPer
		if i == tenor {
			pokok = round2(pokokTotal - accPokok)
			margin = round2(marginTotal - accMargin)
		}
		total := round2(pokok + margin)
		item := domain.PaymentSchedule{
			AngsuranKe:       i,
			JatuhTempo:       dateOnly(startDate.AddDate(0, i-1, 0)),
			Pokok:            pokok,
			Margin:           margin,
			TotalTagihan:     total,
			StatusPembayaran: domain.ScheduleStatusUnpaid,
			CreatedAt:        now,
		}
		out = append(out, item)
		accPokok = round2(accPokok + pokok)
		accMargin = round2(accMargin + margin)
	}
	return out
}

func (s *Service) authorizeContractAccess(ctx context.Context, actor Actor, contractID int64) (domain.ContractBasis, error) {
	contract, err := s.repo.FindContractBasisByID(ctx, contractID)
	if err != nil {
		return domain.ContractBasis{}, err
	}
	if hasRole(actor, roleCustomer) && !hasAnyRole(actor, roleSuperAdmin, roleAdminCabang, roleSales, roleSurveyor, roleCollection, roleFinance) {
		if contract.CreatedByUserID != actor.UserID {
			return domain.ContractBasis{}, domain.ErrForbidden
		}
	}
	return contract, nil
}

func outstanding(total, paid float64) float64 {
	value := round2(total - paid)
	if value < 0 {
		return 0
	}
	return value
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

func hasRole(actor Actor, role string) bool {
	if role == "" {
		return false
	}
	for _, item := range actor.Roles {
		if strings.EqualFold(strings.TrimSpace(item), strings.TrimSpace(role)) {
			return true
		}
	}
	return false
}

func hasAnyRole(actor Actor, roles ...string) bool {
	for _, role := range roles {
		if hasRole(actor, role) {
			return true
		}
	}
	return false
}

func dateOnly(value time.Time) time.Time {
	t := value.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func round2(value float64) float64 {
	return math.Round(value*100) / 100
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

// MapErrorToHTTP maps finance errors into HTTP status and machine code.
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
	case errors.Is(err, domain.ErrForbidden):
		return 403, "FORBIDDEN"
	default:
		return 500, "INTERNAL_ERROR"
	}
}
