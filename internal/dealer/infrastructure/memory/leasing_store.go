package memory

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	dealerdomain "github.com/hendra/honda-api-v1/internal/dealer/domain"
	leasingdomain "github.com/hendra/honda-api-v1/internal/leasing/domain"
)

// ListTemplateTasks returns leasing template task sequence.
func (s *Store) ListTemplateTasks(_ context.Context) ([]leasingdomain.TemplateTask, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]leasingdomain.TemplateTask, 0, len(s.templateTasks))
	for _, item := range s.templateTasks {
		items = append(items, cloneTemplateTask(item))
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].SequenceNo == items[j].SequenceNo {
			return items[i].TetaID < items[j].TetaID
		}
		return items[i].SequenceNo < items[j].SequenceNo
	})
	return items, nil
}

// ListTemplateTaskAttributesByTaskID returns template attributes by template task id.
func (s *Store) ListTemplateTaskAttributesByTaskID(_ context.Context, templateTaskID int64) ([]leasingdomain.TemplateTaskAttribute, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, ok := s.templateTasks[templateTaskID]; !ok {
		return nil, leasingdomain.ErrNotFound
	}
	items := make([]leasingdomain.TemplateTaskAttribute, 0)
	for _, item := range s.templateAttributes {
		if item.TetatTetaID == templateTaskID {
			items = append(items, cloneTemplateTaskAttribute(item))
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].TetatID < items[j].TetatID })
	return items, nil
}

// FindMotorInfoByID returns full motor information for contract detail.
func (s *Store) FindMotorInfoByID(_ context.Context, motorID int64) (leasingdomain.MotorInfo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	motor, ok := s.motors[motorID]
	if !ok {
		return leasingdomain.MotorInfo{}, leasingdomain.ErrNotFound
	}
	return toLeasingMotorInfo(motor), nil
}

// FindCustomerInfoByID returns customer information for contract detail.
func (s *Store) FindCustomerInfoByID(_ context.Context, customerID int64) (leasingdomain.CustomerInfo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	customer, ok := s.customers[customerID]
	if !ok {
		return leasingdomain.CustomerInfo{}, leasingdomain.ErrNotFound
	}
	return toLeasingCustomerInfo(customer), nil
}

// SetMotorStatus updates motor status.
func (s *Store) SetMotorStatus(_ context.Context, motorID int64, status string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	motor, ok := s.motors[motorID]
	if !ok {
		return leasingdomain.ErrNotFound
	}
	motor.StatusUnit = strings.TrimSpace(strings.ToLower(status))
	s.motors[motorID] = motor
	return nil
}

// CreateContract stores new leasing contract.
func (s *Store) CreateContract(_ context.Context, contract leasingdomain.Contract) (leasingdomain.Contract, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.customers[contract.CustomerID]; !ok {
		return leasingdomain.Contract{}, leasingdomain.ErrValidation
	}
	if _, ok := s.motors[contract.MotorID]; !ok {
		return leasingdomain.Contract{}, leasingdomain.ErrValidation
	}
	if _, ok := s.products[contract.ProductID]; !ok {
		return leasingdomain.Contract{}, leasingdomain.ErrValidation
	}

	contract.ContractID = s.nextContractID
	s.nextContractID++
	if contract.CreatedAt.IsZero() {
		contract.CreatedAt = time.Now().UTC().Truncate(time.Second)
	}
	if contract.UpdatedAt.IsZero() {
		contract.UpdatedAt = contract.CreatedAt
	}
	if contract.ContractNumber == nil {
		number := fmt.Sprintf("CTR-%s-%05d", contract.CreatedAt.UTC().Format("20060102"), contract.ContractID)
		contract.ContractNumber = &number
	}
	s.contracts[contract.ContractID] = cloneContract(contract)
	return cloneContract(contract), nil
}

// FindContractByID returns contract by id.
func (s *Store) FindContractByID(_ context.Context, contractID int64) (leasingdomain.Contract, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	item, ok := s.contracts[contractID]
	if !ok {
		return leasingdomain.Contract{}, leasingdomain.ErrNotFound
	}
	return cloneContract(item), nil
}

// UpdateContract persists contract changes.
func (s *Store) UpdateContract(_ context.Context, contract leasingdomain.Contract) (leasingdomain.Contract, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.contracts[contract.ContractID]; !ok {
		return leasingdomain.Contract{}, leasingdomain.ErrNotFound
	}
	contract.UpdatedAt = time.Now().UTC().Truncate(time.Second)
	s.contracts[contract.ContractID] = cloneContract(contract)
	return cloneContract(contract), nil
}

// FindContractByIdempotencyKey returns contract by idempotency key.
func (s *Store) FindContractByIdempotencyKey(_ context.Context, key string) (leasingdomain.Contract, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	contractID, ok := s.contractByIdempoKey[strings.TrimSpace(key)]
	if !ok {
		return leasingdomain.Contract{}, leasingdomain.ErrNotFound
	}
	contract, ok := s.contracts[contractID]
	if !ok {
		return leasingdomain.Contract{}, leasingdomain.ErrNotFound
	}
	return cloneContract(contract), nil
}

// SaveContractIdempotencyKey stores idempotency key linkage.
func (s *Store) SaveContractIdempotencyKey(_ context.Context, key string, contractID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	clean := strings.TrimSpace(key)
	if clean == "" {
		return leasingdomain.ErrValidation
	}
	if _, ok := s.contracts[contractID]; !ok {
		return leasingdomain.ErrNotFound
	}
	if existingID, ok := s.contractByIdempoKey[clean]; ok && existingID != contractID {
		return leasingdomain.ErrConflict
	}
	s.contractByIdempoKey[clean] = contractID
	return nil
}

// CreateContractDocument stores contract document metadata.
func (s *Store) CreateContractDocument(_ context.Context, contractID int64, document leasingdomain.ContractDocument) (leasingdomain.ContractDocument, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.contracts[contractID]; !ok {
		return leasingdomain.ContractDocument{}, leasingdomain.ErrNotFound
	}
	document.LdocID = s.nextDocID
	document.ContractID = contractID
	if document.CreatedAt.IsZero() {
		document.CreatedAt = time.Now().UTC().Truncate(time.Second)
	}
	s.nextDocID++
	s.contractDocuments[document.LdocID] = cloneContractDocument(document)
	return cloneContractDocument(document), nil
}

// ListContractDocuments returns documents by contract id.
func (s *Store) ListContractDocuments(_ context.Context, contractID int64) ([]leasingdomain.ContractDocument, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, ok := s.contracts[contractID]; !ok {
		return nil, leasingdomain.ErrNotFound
	}
	items := make([]leasingdomain.ContractDocument, 0)
	for _, item := range s.contractDocuments {
		if item.ContractID == contractID {
			items = append(items, cloneContractDocument(item))
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].LdocID < items[j].LdocID })
	return items, nil
}

// CreateTask stores leasing task instance.
func (s *Store) CreateTask(_ context.Context, task leasingdomain.LeasingTask) (leasingdomain.LeasingTask, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.contracts[task.ContractID]; !ok {
		return leasingdomain.LeasingTask{}, leasingdomain.ErrNotFound
	}
	task.TaskID = s.nextTaskID
	s.nextTaskID++
	if task.CreatedAt.IsZero() {
		task.CreatedAt = time.Now().UTC().Truncate(time.Second)
	}
	s.tasks[task.TaskID] = cloneTask(task)
	return cloneTask(task), nil
}

// FindTaskByID returns leasing task by id.
func (s *Store) FindTaskByID(_ context.Context, taskID int64) (leasingdomain.LeasingTask, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	item, ok := s.tasks[taskID]
	if !ok {
		return leasingdomain.LeasingTask{}, leasingdomain.ErrNotFound
	}
	return cloneTask(item), nil
}

// UpdateTask persists leasing task mutation.
func (s *Store) UpdateTask(_ context.Context, task leasingdomain.LeasingTask) (leasingdomain.LeasingTask, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.tasks[task.TaskID]; !ok {
		return leasingdomain.LeasingTask{}, leasingdomain.ErrNotFound
	}
	s.tasks[task.TaskID] = cloneTask(task)
	return cloneTask(task), nil
}

// ListTasksByContractID returns all tasks by contract id.
func (s *Store) ListTasksByContractID(_ context.Context, contractID int64) ([]leasingdomain.LeasingTask, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, ok := s.contracts[contractID]; !ok {
		return nil, leasingdomain.ErrNotFound
	}
	items := make([]leasingdomain.LeasingTask, 0)
	for _, item := range s.tasks {
		if item.ContractID == contractID {
			items = append(items, cloneTask(item))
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

// CreateTaskAttribute stores checklist/evidence payload.
func (s *Store) CreateTaskAttribute(_ context.Context, taskID int64, attribute leasingdomain.LeasingTaskAttribute) (leasingdomain.LeasingTaskAttribute, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.tasks[taskID]; !ok {
		return leasingdomain.LeasingTaskAttribute{}, leasingdomain.ErrNotFound
	}
	attribute.TasaID = s.nextTaskAttrID
	s.nextTaskAttrID++
	attribute.TasaTaskID = taskID
	if attribute.CreatedAt.IsZero() {
		attribute.CreatedAt = time.Now().UTC().Truncate(time.Second)
	}
	s.taskAttributes[attribute.TasaID] = cloneTaskAttribute(attribute)
	return cloneTaskAttribute(attribute), nil
}

// ListTaskAttributesByTaskID returns attributes by task id.
func (s *Store) ListTaskAttributesByTaskID(_ context.Context, taskID int64) ([]leasingdomain.LeasingTaskAttribute, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, ok := s.tasks[taskID]; !ok {
		return nil, leasingdomain.ErrNotFound
	}
	items := make([]leasingdomain.LeasingTaskAttribute, 0)
	for _, item := range s.taskAttributes {
		if item.TasaTaskID == taskID {
			items = append(items, cloneTaskAttribute(item))
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].TasaID < items[j].TasaID })
	return items, nil
}

func (s *Store) seedLeasingTemplates() {
	now := time.Now().UTC().Truncate(time.Second)
	tasks := []leasingdomain.TemplateTask{
		{TetaID: 1, TetaName: "Input Pengajuan & Unggah Dokumen", TetaRoleID: 3, Description: strPtr("Isi form pengajuan, unggah KTP, KK, slip gaji/foto usaha"), SequenceNo: 1, IsRequired: true, CreatedAt: now, UpdatedAt: now},
		{TetaID: 2, TetaName: "Auto Scoring Awal & Pre-Approval", TetaRoleID: 2, Description: strPtr("Sistem cek SLIK OJK, DSR, duplikasi data"), SequenceNo: 2, IsRequired: true, CreatedAt: now, UpdatedAt: now},
		{TetaID: 3, TetaName: "Survei Lapangan / Home Visit", TetaRoleID: 4, Description: strPtr("Kunjungi alamat, verifikasi, foto rumah, wawancara"), SequenceNo: 3, IsRequired: true, CreatedAt: now, UpdatedAt: now},
		{TetaID: 4, TetaName: "Input Hasil Survei & Rekomendasi", TetaRoleID: 4, Description: strPtr("Upload hasil survei & dokumen pendukung ke sistem"), SequenceNo: 4, IsRequired: true, CreatedAt: now, UpdatedAt: now},
		{TetaID: 5, TetaName: "Review & Approval Final (ACC/Reject)", TetaRoleID: 2, Description: strPtr("Analisis hasil survei + scoring, beri keputusan ACC"), SequenceNo: 5, IsRequired: true, CreatedAt: now, UpdatedAt: now},
		{TetaID: 6, TetaName: "Akad & Tanda Tangan Kontrak", TetaRoleID: 3, Description: strPtr("Customer tanda tangan perjanjian, polis asuransi di dealer/cabang"), SequenceNo: 6, IsRequired: true, CreatedAt: now, UpdatedAt: now},
		{TetaID: 7, TetaName: "Pembayaran DP + Biaya Awal", TetaRoleID: 6, Description: strPtr("Verifikasi pembayaran DP, admin, asuransi, fidusia"), SequenceNo: 7, IsRequired: true, CreatedAt: now, UpdatedAt: now},
		{TetaID: 8, TetaName: "Proses PO & Pembelian Unit ke Dealer", TetaRoleID: 6, Description: strPtr("Leasing bayar ke dealer, terbitkan PO"), SequenceNo: 8, IsRequired: true, CreatedAt: now, UpdatedAt: now},
		{TetaID: 9, TetaName: "Delivery Motor ke Rumah Customer", TetaRoleID: 3, Description: strPtr("Unit dikirim, serah terima + dokumen (STNK sementara)"), SequenceNo: 9, IsRequired: true, CreatedAt: now, UpdatedAt: now},
		{TetaID: 10, TetaName: "Mulai Cicilan & Monitoring Pembayaran", TetaRoleID: 5, Description: strPtr("Generate schedule angsuran, follow up pembayaran bulanan"), SequenceNo: 10, IsRequired: true, CreatedAt: now, UpdatedAt: now},
		{TetaID: 11, TetaName: "System Closed", TetaRoleID: 8, Description: strPtr("System automatically closed"), SequenceNo: 11, IsRequired: false, CreatedAt: now, UpdatedAt: now},
	}
	for _, item := range tasks {
		s.templateTasks[item.TetaID] = cloneTemplateTask(item)
	}

	attrs := []leasingdomain.TemplateTaskAttribute{
		{TetatID: 1, TetatName: "Upload KTP", TetatTetaID: 1, Description: strPtr("Foto KTP asli"), IsRequired: true, AttributeType: "file", CreatedAt: now},
		{TetatID: 2, TetatName: "Upload KK", TetatTetaID: 1, Description: strPtr("Kartu Keluarga"), IsRequired: true, AttributeType: "file", CreatedAt: now},
		{TetatID: 3, TetatName: "Slip Gaji / Bukti Penghasilan", TetatTetaID: 1, Description: strPtr("3 bulan terakhir atau surat usaha"), IsRequired: true, AttributeType: "file", CreatedAt: now},
		{TetatID: 4, TetatName: "Foto Rumah Depan & Sekitar", TetatTetaID: 3, Description: strPtr("Minimal 3-5 foto"), IsRequired: true, AttributeType: "file", CreatedAt: now},
		{TetatID: 5, TetatName: "Foto Selfie + KTP di Lokasi", TetatTetaID: 3, Description: strPtr("Verifikasi identitas"), IsRequired: true, AttributeType: "file", CreatedAt: now},
		{TetatID: 6, TetatName: "Catatan Wawancara", TetatTetaID: 3, Description: strPtr("Pekerjaan, penghasilan, kondisi rumah"), IsRequired: true, AttributeType: "text", CreatedAt: now},
		{TetatID: 7, TetatName: "Tanda Tangan Digital / Fisik", TetatTetaID: 6, Description: strPtr("Perjanjian pembiayaan"), IsRequired: true, AttributeType: "file", CreatedAt: now},
		{TetatID: 8, TetatName: "Foto Serah Terima Unit", TetatTetaID: 9, Description: strPtr("Customer terima motor + kunci"), IsRequired: true, AttributeType: "file", CreatedAt: now},
	}
	for _, item := range attrs {
		s.templateAttributes[item.TetatID] = cloneTemplateTaskAttribute(item)
	}
}

func toLeasingMotorInfo(motor dealerdomain.Motor) leasingdomain.MotorInfo {
	info := leasingdomain.MotorInfo{
		MotorID:     motor.MotorID,
		Merk:        motor.Merk,
		MotorType:   motor.MotorType,
		Tahun:       motor.Tahun,
		NomorRangka: motor.NomorRangka,
		NomorMesin:  motor.NomorMesin,
		StatusUnit:  motor.StatusUnit,
		HargaOTR:    motor.HargaOTR,
		MotorMotyID: motor.MotorMotyID,
		CreatedAt:   motor.CreatedAt,
	}
	if motor.Warna != nil {
		v := *motor.Warna
		info.Warna = &v
	}
	if motor.CCMesin != nil {
		v := *motor.CCMesin
		info.CCMesin = &v
	}
	if motor.NomorPolisi != nil {
		v := *motor.NomorPolisi
		info.NomorPolisi = &v
	}
	return info
}

func toLeasingCustomerInfo(customer dealerdomain.Customer) leasingdomain.CustomerInfo {
	info := leasingdomain.CustomerInfo{
		CustomerID:  customer.CustomerID,
		NIK:         customer.NIK,
		NamaLengkap: customer.NamaLengkap,
		NoHP:        customer.NoHP,
		CreatedAt:   customer.CreatedAt,
		UpdatedAt:   customer.UpdatedAt,
	}
	if customer.TanggalLahir != nil {
		v := *customer.TanggalLahir
		info.TanggalLahir = &v
	}
	if customer.Email != nil {
		v := *customer.Email
		info.Email = &v
	}
	if customer.Pekerjaan != nil {
		v := *customer.Pekerjaan
		info.Pekerjaan = &v
	}
	if customer.Perusahaan != nil {
		v := *customer.Perusahaan
		info.Perusahaan = &v
	}
	if customer.Salary != nil {
		v := *customer.Salary
		info.Salary = &v
	}
	if customer.LocationID != nil {
		v := *customer.LocationID
		info.LocationID = &v
	}
	return info
}

func cloneContract(contract leasingdomain.Contract) leasingdomain.Contract {
	copy := contract
	if contract.ContractNumber != nil {
		v := *contract.ContractNumber
		copy.ContractNumber = &v
	}
	if contract.TanggalAkad != nil {
		v := *contract.TanggalAkad
		copy.TanggalAkad = &v
	}
	if contract.TanggalMulaiCicil != nil {
		v := *contract.TanggalMulaiCicil
		copy.TanggalMulaiCicil = &v
	}
	return copy
}

func cloneContractDocument(document leasingdomain.ContractDocument) leasingdomain.ContractDocument {
	return document
}

func cloneTask(task leasingdomain.LeasingTask) leasingdomain.LeasingTask {
	copy := task
	if task.StartDate != nil {
		v := *task.StartDate
		copy.StartDate = &v
	}
	if task.EndDate != nil {
		v := *task.EndDate
		copy.EndDate = &v
	}
	if task.ActualStartDate != nil {
		v := *task.ActualStartDate
		copy.ActualStartDate = &v
	}
	if task.ActualEndDate != nil {
		v := *task.ActualEndDate
		copy.ActualEndDate = &v
	}
	if task.CallFunction != nil {
		v := *task.CallFunction
		copy.CallFunction = &v
	}
	return copy
}

func cloneTaskAttribute(attribute leasingdomain.LeasingTaskAttribute) leasingdomain.LeasingTaskAttribute {
	copy := attribute
	if attribute.TasaValue != nil {
		v := *attribute.TasaValue
		copy.TasaValue = &v
	}
	return copy
}

func cloneTemplateTask(task leasingdomain.TemplateTask) leasingdomain.TemplateTask {
	copy := task
	if task.Description != nil {
		v := *task.Description
		copy.Description = &v
	}
	if task.CallFunction != nil {
		v := *task.CallFunction
		copy.CallFunction = &v
	}
	return copy
}

func cloneTemplateTaskAttribute(attribute leasingdomain.TemplateTaskAttribute) leasingdomain.TemplateTaskAttribute {
	copy := attribute
	if attribute.Description != nil {
		v := *attribute.Description
		copy.Description = &v
	}
	return copy
}
