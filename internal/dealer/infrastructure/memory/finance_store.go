package memory

import (
	"context"
	"sort"
	"strings"
	"time"

	financedomain "github.com/hendra/honda-api-v1/internal/finance/domain"
)

// FindContractBasisByID returns contract snapshot for finance flow.
func (s *Store) FindContractBasisByID(_ context.Context, contractID int64) (financedomain.ContractBasis, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	contract, ok := s.contracts[contractID]
	if !ok {
		return financedomain.ContractBasis{}, financedomain.ErrNotFound
	}
	return financedomain.ContractBasis{
		ContractID:        contract.ContractID,
		TenorBulan:        contract.TenorBulan,
		PokokPinjaman:     contract.PokokPinjaman,
		TotalPinjaman:     contract.TotalPinjaman,
		CicilanPerBulan:   contract.CicilanPerBulan,
		Status:            contract.Status,
		TanggalAkad:       cloneTimePtr(contract.TanggalAkad),
		TanggalMulaiCicil: cloneTimePtr(contract.TanggalMulaiCicil),
		CreatedByUserID:   contract.CreatedByUserID,
	}, nil
}

// FindScheduleGenerationContractByIdempotencyKey resolves schedule generation key.
func (s *Store) FindScheduleGenerationContractByIdempotencyKey(_ context.Context, key string) (int64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	contractID, ok := s.scheduleByIdempoKey[strings.TrimSpace(key)]
	if !ok {
		return 0, financedomain.ErrNotFound
	}
	return contractID, nil
}

// SaveScheduleGenerationIdempotencyKey stores schedule generation key.
func (s *Store) SaveScheduleGenerationIdempotencyKey(_ context.Context, key string, contractID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	clean := strings.TrimSpace(key)
	if clean == "" {
		return financedomain.ErrValidation
	}
	if _, ok := s.contracts[contractID]; !ok {
		return financedomain.ErrNotFound
	}
	if existing, ok := s.scheduleByIdempoKey[clean]; ok && existing != contractID {
		return financedomain.ErrConflict
	}
	s.scheduleByIdempoKey[clean] = contractID
	return nil
}

// ListSchedulesByContractID returns all schedules for contract.
func (s *Store) ListSchedulesByContractID(_ context.Context, contractID int64) ([]financedomain.PaymentSchedule, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, ok := s.contracts[contractID]; !ok {
		return nil, financedomain.ErrNotFound
	}
	items := make([]financedomain.PaymentSchedule, 0)
	for _, item := range s.paymentSchedules {
		if item.ContractID == contractID {
			items = append(items, cloneSchedule(item))
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].AngsuranKe == items[j].AngsuranKe {
			return items[i].ScheduleID < items[j].ScheduleID
		}
		return items[i].AngsuranKe < items[j].AngsuranKe
	})
	return items, nil
}

// CreateSchedules stores schedule rows.
func (s *Store) CreateSchedules(_ context.Context, contractID int64, schedules []financedomain.PaymentSchedule) ([]financedomain.PaymentSchedule, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.contracts[contractID]; !ok {
		return nil, financedomain.ErrNotFound
	}
	now := time.Now().UTC().Truncate(time.Second)
	items := make([]financedomain.PaymentSchedule, 0, len(schedules))
	for _, item := range schedules {
		item.ScheduleID = s.nextScheduleID
		s.nextScheduleID++
		item.ContractID = contractID
		if item.CreatedAt.IsZero() {
			item.CreatedAt = now
		}
		s.paymentSchedules[item.ScheduleID] = cloneSchedule(item)
		items = append(items, cloneSchedule(item))
	}
	return items, nil
}

// FindScheduleByID returns schedule by id.
func (s *Store) FindScheduleByID(_ context.Context, scheduleID int64) (financedomain.PaymentSchedule, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	item, ok := s.paymentSchedules[scheduleID]
	if !ok {
		return financedomain.PaymentSchedule{}, financedomain.ErrNotFound
	}
	return cloneSchedule(item), nil
}

// UpdateSchedule persists schedule mutation.
func (s *Store) UpdateSchedule(_ context.Context, schedule financedomain.PaymentSchedule) (financedomain.PaymentSchedule, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.paymentSchedules[schedule.ScheduleID]; !ok {
		return financedomain.PaymentSchedule{}, financedomain.ErrNotFound
	}
	s.paymentSchedules[schedule.ScheduleID] = cloneSchedule(schedule)
	return cloneSchedule(schedule), nil
}

// FindPaymentByIdempotencyKey returns payment for idempotent replay.
func (s *Store) FindPaymentByIdempotencyKey(_ context.Context, key string) (financedomain.Payment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	paymentID, ok := s.paymentByIdempoKey[strings.TrimSpace(key)]
	if !ok {
		return financedomain.Payment{}, financedomain.ErrNotFound
	}
	payment, ok := s.payments[paymentID]
	if !ok {
		return financedomain.Payment{}, financedomain.ErrNotFound
	}
	return clonePayment(payment), nil
}

// SavePaymentIdempotencyKey stores payment idempotency key.
func (s *Store) SavePaymentIdempotencyKey(_ context.Context, key string, paymentID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	clean := strings.TrimSpace(key)
	if clean == "" {
		return financedomain.ErrValidation
	}
	if _, ok := s.payments[paymentID]; !ok {
		return financedomain.ErrNotFound
	}
	if existing, ok := s.paymentByIdempoKey[clean]; ok && existing != paymentID {
		return financedomain.ErrConflict
	}
	s.paymentByIdempoKey[clean] = paymentID
	return nil
}

// FindPaymentByNomorBukti returns payment by unique nomor bukti.
func (s *Store) FindPaymentByNomorBukti(_ context.Context, nomorBukti string) (financedomain.Payment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	key := strings.ToLower(strings.TrimSpace(nomorBukti))
	paymentID, ok := s.paymentByNomorBukti[key]
	if !ok {
		return financedomain.Payment{}, financedomain.ErrNotFound
	}
	item, ok := s.payments[paymentID]
	if !ok {
		return financedomain.Payment{}, financedomain.ErrNotFound
	}
	return clonePayment(item), nil
}

// CreatePayment stores payment record.
func (s *Store) CreatePayment(_ context.Context, payment financedomain.Payment) (financedomain.Payment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.contracts[payment.ContractID]; !ok {
		return financedomain.Payment{}, financedomain.ErrNotFound
	}
	if payment.ScheduleID != nil {
		schedule, ok := s.paymentSchedules[*payment.ScheduleID]
		if !ok || schedule.ContractID != payment.ContractID {
			return financedomain.Payment{}, financedomain.ErrValidation
		}
	}

	nomorKey := strings.ToLower(strings.TrimSpace(payment.NomorBukti))
	if nomorKey == "" {
		return financedomain.Payment{}, financedomain.ErrValidation
	}
	if _, exists := s.paymentByNomorBukti[nomorKey]; exists {
		return financedomain.Payment{}, financedomain.ErrConflict
	}

	payment.PaymentID = s.nextPaymentID
	s.nextPaymentID++
	if payment.CreatedAt.IsZero() {
		payment.CreatedAt = time.Now().UTC().Truncate(time.Second)
	}
	s.payments[payment.PaymentID] = clonePayment(payment)
	s.paymentByNomorBukti[nomorKey] = payment.PaymentID
	return clonePayment(payment), nil
}

// ListPaymentsByContractID returns payment history for contract.
func (s *Store) ListPaymentsByContractID(_ context.Context, contractID int64) ([]financedomain.Payment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, ok := s.contracts[contractID]; !ok {
		return nil, financedomain.ErrNotFound
	}
	items := make([]financedomain.Payment, 0)
	for _, item := range s.payments {
		if item.ContractID == contractID {
			items = append(items, clonePayment(item))
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].PaymentID < items[j].PaymentID })
	return items, nil
}

// CreatePaymentAllocations stores allocation split per payment.
func (s *Store) CreatePaymentAllocations(_ context.Context, paymentID int64, allocations []financedomain.PaymentAllocation) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.payments[paymentID]; !ok {
		return financedomain.ErrNotFound
	}
	copied := make([]financedomain.PaymentAllocation, 0, len(allocations))
	for _, item := range allocations {
		if _, ok := s.paymentSchedules[item.ScheduleID]; !ok {
			return financedomain.ErrNotFound
		}
		item.PaymentID = paymentID
		copied = append(copied, clonePaymentAllocation(item))
	}
	s.paymentAllocations[paymentID] = append(s.paymentAllocations[paymentID], copied...)
	return nil
}

// GetAllocatedTotalByScheduleID returns total allocated amount for a schedule.
func (s *Store) GetAllocatedTotalByScheduleID(_ context.Context, scheduleID int64) (float64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, ok := s.paymentSchedules[scheduleID]; !ok {
		return 0, financedomain.ErrNotFound
	}
	total := 0.0
	for _, items := range s.paymentAllocations {
		for _, item := range items {
			if item.ScheduleID == scheduleID {
				total += item.Amount
			}
		}
	}
	return total, nil
}

func cloneSchedule(schedule financedomain.PaymentSchedule) financedomain.PaymentSchedule {
	copy := schedule
	if schedule.TanggalBayar != nil {
		v := *schedule.TanggalBayar
		copy.TanggalBayar = &v
	}
	return copy
}

func clonePayment(payment financedomain.Payment) financedomain.Payment {
	copy := payment
	if payment.Provider != nil {
		v := *payment.Provider
		copy.Provider = &v
	}
	if payment.ScheduleID != nil {
		v := *payment.ScheduleID
		copy.ScheduleID = &v
	}
	return copy
}

func clonePaymentAllocation(item financedomain.PaymentAllocation) financedomain.PaymentAllocation {
	return item
}

func cloneTimePtr(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	v := *value
	return &v
}
