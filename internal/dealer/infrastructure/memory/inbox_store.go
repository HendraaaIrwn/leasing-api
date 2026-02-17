package memory

import (
	"context"
	"sort"
	"time"

	dealerdomain "github.com/hendra/honda-api-v1/internal/dealer/domain"
	inboxdomain "github.com/hendra/honda-api-v1/internal/inbox/domain"
	leasingdomain "github.com/hendra/honda-api-v1/internal/leasing/domain"
)

// ListInboxContracts returns all contracts for inbox listing.
func (s *Store) ListInboxContracts(_ context.Context) ([]inboxdomain.Contract, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]inboxdomain.Contract, 0, len(s.contracts))
	for _, item := range s.contracts {
		items = append(items, toInboxContract(item))
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ContractID < items[j].ContractID })
	return items, nil
}

// FindInboxContractByID returns contract by id for inbox progress detail.
func (s *Store) FindInboxContractByID(_ context.Context, contractID int64) (inboxdomain.Contract, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	item, ok := s.contracts[contractID]
	if !ok {
		return inboxdomain.Contract{}, inboxdomain.ErrNotFound
	}
	return toInboxContract(item), nil
}

// FindInboxCustomerByID returns customer detail for inbox.
func (s *Store) FindInboxCustomerByID(_ context.Context, customerID int64) (inboxdomain.Customer, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	item, ok := s.customers[customerID]
	if !ok {
		return inboxdomain.Customer{}, inboxdomain.ErrNotFound
	}
	return toInboxCustomer(item), nil
}

// FindInboxMotorByID returns motor detail for inbox.
func (s *Store) FindInboxMotorByID(_ context.Context, motorID int64) (inboxdomain.Motor, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	item, ok := s.motors[motorID]
	if !ok {
		return inboxdomain.Motor{}, inboxdomain.ErrNotFound
	}
	return toInboxMotor(item), nil
}

// FindInboxProductByID returns leasing product detail for inbox.
func (s *Store) FindInboxProductByID(_ context.Context, productID int64) (inboxdomain.Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	item, ok := s.products[productID]
	if !ok {
		return inboxdomain.Product{}, inboxdomain.ErrNotFound
	}
	return toInboxProduct(item), nil
}

// ListInboxTasksByContractID returns workflow task list for contract.
func (s *Store) ListInboxTasksByContractID(_ context.Context, contractID int64) ([]inboxdomain.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, ok := s.contracts[contractID]; !ok {
		return nil, inboxdomain.ErrNotFound
	}
	items := make([]inboxdomain.Task, 0)
	for _, item := range s.tasks {
		if item.ContractID == contractID {
			items = append(items, toInboxTask(item))
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].SequenceNo == items[j].SequenceNo {
			return items[i].TaskID < items[j].TaskID
		}
		return items[i].SequenceNo < items[j].SequenceNo
	})
	return items, nil
}

func toInboxContract(contract leasingdomain.Contract) inboxdomain.Contract {
	return inboxdomain.Contract{
		ContractID:        contract.ContractID,
		ContractNumber:    copyStringPtr(contract.ContractNumber),
		RequestDate:       contract.RequestDate,
		TanggalAkad:       copyTimePtr(contract.TanggalAkad),
		TanggalMulaiCicil: copyTimePtr(contract.TanggalMulaiCicil),
		TenorBulan:        contract.TenorBulan,
		NilaiKendaraan:    contract.NilaiKendaraan,
		DPDibayar:         contract.DPDibayar,
		PokokPinjaman:     contract.PokokPinjaman,
		TotalPinjaman:     contract.TotalPinjaman,
		CicilanPerBulan:   contract.CicilanPerBulan,
		Status:            contract.Status,
		CustomerID:        contract.CustomerID,
		MotorID:           contract.MotorID,
		ProductID:         contract.ProductID,
		CreatedAt:         contract.CreatedAt,
		UpdatedAt:         contract.UpdatedAt,
		CreatedByUserID:   contract.CreatedByUserID,
	}
}

func toInboxCustomer(customer dealerdomain.Customer) inboxdomain.Customer {
	return inboxdomain.Customer{
		CustomerID:   customer.CustomerID,
		NIK:          customer.NIK,
		NamaLengkap:  customer.NamaLengkap,
		TanggalLahir: copyTimePtr(customer.TanggalLahir),
		NoHP:         customer.NoHP,
		Email:        copyStringPtr(customer.Email),
		Pekerjaan:    copyStringPtr(customer.Pekerjaan),
		Perusahaan:   copyStringPtr(customer.Perusahaan),
		Salary:       copyFloat64Ptr(customer.Salary),
		LocationID:   copyInt64Ptr(customer.LocationID),
		CreatedAt:    customer.CreatedAt,
		UpdatedAt:    customer.UpdatedAt,
	}
}

func toInboxMotor(motor dealerdomain.Motor) inboxdomain.Motor {
	return inboxdomain.Motor{
		MotorID:     motor.MotorID,
		Merk:        motor.Merk,
		MotorType:   motor.MotorType,
		Tahun:       motor.Tahun,
		Warna:       copyStringPtr(motor.Warna),
		NomorRangka: motor.NomorRangka,
		NomorMesin:  motor.NomorMesin,
		CCMesin:     copyStringPtr(motor.CCMesin),
		NomorPolisi: copyStringPtr(motor.NomorPolisi),
		StatusUnit:  motor.StatusUnit,
		HargaOTR:    motor.HargaOTR,
		MotorMotyID: motor.MotorMotyID,
		CreatedAt:   motor.CreatedAt,
	}
}

func toInboxProduct(product leasingdomain.LeasingProduct) inboxdomain.Product {
	return inboxdomain.Product{
		ProductID:   product.ProductID,
		KodeProduk:  product.KodeProduk,
		NamaProduk:  product.NamaProduk,
		TenorBulan:  product.TenorBulan,
		DPPersenMin: product.DPPersenMin,
		DPPersenMax: product.DPPersenMax,
		BungaFlat:   product.BungaFlat,
		AdminFee:    product.AdminFee,
		Asuransi:    product.Asuransi,
		CreatedAt:   product.CreatedAt,
	}
}

func toInboxTask(task leasingdomain.LeasingTask) inboxdomain.Task {
	return inboxdomain.Task{
		TaskID:          task.TaskID,
		TaskName:        task.TaskName,
		StartDate:       copyTimePtr(task.StartDate),
		EndDate:         copyTimePtr(task.EndDate),
		ActualStartDate: copyTimePtr(task.ActualStartDate),
		ActualEndDate:   copyTimePtr(task.ActualEndDate),
		Status:          task.Status,
		ContractID:      task.ContractID,
		RoleID:          task.RoleID,
		SequenceNo:      task.SequenceNo,
		CallFunction:    copyStringPtr(task.CallFunction),
		CreatedAt:       task.CreatedAt,
	}
}

func copyStringPtr(value *string) *string {
	if value == nil {
		return nil
	}
	v := *value
	return &v
}

func copyFloat64Ptr(value *float64) *float64 {
	if value == nil {
		return nil
	}
	v := *value
	return &v
}

func copyInt64Ptr(value *int64) *int64 {
	if value == nil {
		return nil
	}
	v := *value
	return &v
}

func copyTimePtr(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	v := *value
	return &v
}
