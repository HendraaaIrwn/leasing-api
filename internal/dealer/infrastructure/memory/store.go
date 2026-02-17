package memory

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	dealerdomain "github.com/hendra/honda-api-v1/internal/dealer/domain"
	financedomain "github.com/hendra/honda-api-v1/internal/finance/domain"
	leasingdomain "github.com/hendra/honda-api-v1/internal/leasing/domain"
)

// Store is in-memory repository for dealer, leasing, and finance MVP needs.
type Store struct {
	mu sync.RWMutex

	nextMotorID    int64
	nextAssetID    int64
	nextCustomerID int64
	nextContractID int64
	nextDocID      int64
	nextTaskID     int64
	nextTaskAttrID int64
	nextScheduleID int64
	nextPaymentID  int64

	motorTypes map[int64]dealerdomain.MotorType
	motyByName map[string]int64

	motors      map[int64]dealerdomain.Motor
	motorAssets map[int64]dealerdomain.MotorAsset

	motorByRangka map[string]int64
	motorByMesin  map[string]int64
	motorByPolisi map[string]int64

	customers       map[int64]dealerdomain.Customer
	customerByNIK   map[string]int64
	customerByPhone map[string]int64
	customerByEmail map[string]int64

	products map[int64]leasingdomain.LeasingProduct

	contracts           map[int64]leasingdomain.Contract
	contractByIdempoKey map[string]int64
	contractDocuments   map[int64]leasingdomain.ContractDocument
	tasks               map[int64]leasingdomain.LeasingTask
	taskAttributes      map[int64]leasingdomain.LeasingTaskAttribute

	templateTasks      map[int64]leasingdomain.TemplateTask
	templateAttributes map[int64]leasingdomain.TemplateTaskAttribute

	paymentSchedules    map[int64]financedomain.PaymentSchedule
	payments            map[int64]financedomain.Payment
	paymentAllocations  map[int64][]financedomain.PaymentAllocation
	paymentByNomorBukti map[string]int64
	paymentByIdempoKey  map[string]int64
	scheduleByIdempoKey map[string]int64
}

// NewStore creates in-memory dealer/leasing store with seed data.
func NewStore() *Store {
	s := &Store{
		nextMotorID:         1,
		nextAssetID:         1,
		nextCustomerID:      1,
		nextContractID:      1,
		nextDocID:           1,
		nextTaskID:          1,
		nextTaskAttrID:      1,
		nextScheduleID:      1,
		nextPaymentID:       1,
		motorTypes:          make(map[int64]dealerdomain.MotorType),
		motyByName:          make(map[string]int64),
		motors:              make(map[int64]dealerdomain.Motor),
		motorAssets:         make(map[int64]dealerdomain.MotorAsset),
		motorByRangka:       make(map[string]int64),
		motorByMesin:        make(map[string]int64),
		motorByPolisi:       make(map[string]int64),
		customers:           make(map[int64]dealerdomain.Customer),
		customerByNIK:       make(map[string]int64),
		customerByPhone:     make(map[string]int64),
		customerByEmail:     make(map[string]int64),
		products:            make(map[int64]leasingdomain.LeasingProduct),
		contracts:           make(map[int64]leasingdomain.Contract),
		contractByIdempoKey: make(map[string]int64),
		contractDocuments:   make(map[int64]leasingdomain.ContractDocument),
		tasks:               make(map[int64]leasingdomain.LeasingTask),
		taskAttributes:      make(map[int64]leasingdomain.LeasingTaskAttribute),
		templateTasks:       make(map[int64]leasingdomain.TemplateTask),
		templateAttributes:  make(map[int64]leasingdomain.TemplateTaskAttribute),
		paymentSchedules:    make(map[int64]financedomain.PaymentSchedule),
		payments:            make(map[int64]financedomain.Payment),
		paymentAllocations:  make(map[int64][]financedomain.PaymentAllocation),
		paymentByNomorBukti: make(map[string]int64),
		paymentByIdempoKey:  make(map[string]int64),
		scheduleByIdempoKey: make(map[string]int64),
	}
	s.seed()
	s.seedLeasingTemplates()
	return s
}

func (s *Store) seed() {
	now := time.Now().UTC().Truncate(time.Second)

	typeNames := []string{"Matic", "Sport", "Classic", "Bebek", "Maxi"}
	for i, name := range typeNames {
		id := int64(i + 1)
		s.motorTypes[id] = dealerdomain.MotorType{MotyID: id, MotyName: name}
		s.motyByName[strings.ToLower(name)] = id
	}

	seedMotors := []dealerdomain.Motor{
		{Merk: "Honda", MotorType: "Matic", Tahun: 2026, Warna: strPtr("Hitam"), NomorRangka: "MH1JF41-001", NomorMesin: "JF41E-001", CCMesin: strPtr("109.5 cc"), NomorPolisi: strPtr("D 1234 ABC"), StatusUnit: "ready", HargaOTR: 18975000, MotorMotyID: s.motyByName["matic"], CreatedAt: now},
		{Merk: "Honda", MotorType: "Matic", Tahun: 2026, Warna: strPtr("Merah"), NomorRangka: "MH1JF41-002", NomorMesin: "JF41E-002", CCMesin: strPtr("109.5 cc"), NomorPolisi: strPtr("D 5678 DEF"), StatusUnit: "ready", HargaOTR: 19775000, MotorMotyID: s.motyByName["matic"], CreatedAt: now},
		{Merk: "Honda", MotorType: "Matic", Tahun: 2026, Warna: strPtr("Putih"), NomorRangka: "MH1JF41-003", NomorMesin: "JF41E-003", CCMesin: strPtr("109.5 cc"), NomorPolisi: nil, StatusUnit: "booked", HargaOTR: 20575000, MotorMotyID: s.motyByName["matic"], CreatedAt: now},
		{Merk: "Honda", MotorType: "Matic", Tahun: 2026, Warna: strPtr("Abu-abu"), NomorRangka: "MH1JF41-004", NomorMesin: "JF41E-004", CCMesin: strPtr("109.5 cc"), NomorPolisi: strPtr("D 9012 GHI"), StatusUnit: "ready", HargaOTR: 20075000, MotorMotyID: s.motyByName["matic"], CreatedAt: now},
		{Merk: "Honda", MotorType: "Matic", Tahun: 2026, Warna: strPtr("Biru"), NomorRangka: "MH1JF50-001", NomorMesin: "JF50E-001", CCMesin: strPtr("110 cc"), NomorPolisi: strPtr("D 3456 JKL"), StatusUnit: "ready", HargaOTR: 20175000, MotorMotyID: s.motyByName["matic"], CreatedAt: now},
		{Merk: "Honda", MotorType: "Matic", Tahun: 2026, Warna: strPtr("Hitam Metalik"), NomorRangka: "MH1JF50-002", NomorMesin: "JF50E-002", CCMesin: strPtr("110 cc"), NomorPolisi: nil, StatusUnit: "ready", HargaOTR: 23000000, MotorMotyID: s.motyByName["matic"], CreatedAt: now},
		{Merk: "Honda", MotorType: "Matic", Tahun: 2026, Warna: strPtr("Merah Doff"), NomorRangka: "MH1JF60-001", NomorMesin: "JF60E-001", CCMesin: strPtr("124.8 cc"), NomorPolisi: strPtr("D 7890 MNO"), StatusUnit: "ready", HargaOTR: 23775000, MotorMotyID: s.motyByName["matic"], CreatedAt: now},
		{Merk: "Honda", MotorType: "Matic", Tahun: 2026, Warna: strPtr("Hitam"), NomorRangka: "MH1JF60-002", NomorMesin: "JF60E-002", CCMesin: strPtr("124.8 cc"), NomorPolisi: strPtr("D 1122 PQR"), StatusUnit: "leased", HargaOTR: 25600000, MotorMotyID: s.motyByName["matic"], CreatedAt: now},
		{Merk: "Honda", MotorType: "Matic", Tahun: 2026, Warna: strPtr("Putih"), NomorRangka: "MH1JF70-001", NomorMesin: "JF70E-001", CCMesin: strPtr("156.9 cc"), NomorPolisi: nil, StatusUnit: "ready", HargaOTR: 28050000, MotorMotyID: s.motyByName["matic"], CreatedAt: now},
		{Merk: "Honda", MotorType: "Matic", Tahun: 2026, Warna: strPtr("Abu-abu"), NomorRangka: "MH1JF70-002", NomorMesin: "JF70E-002", CCMesin: strPtr("156.9 cc"), NomorPolisi: strPtr("D 3344 STU"), StatusUnit: "ready", HargaOTR: 31075000, MotorMotyID: s.motyByName["matic"], CreatedAt: now},
		{Merk: "Honda", MotorType: "Classic", Tahun: 2026, Warna: strPtr("Krem"), NomorRangka: "MH1JF80-001", NomorMesin: "JF80E-001", CCMesin: strPtr("156.9 cc"), NomorPolisi: nil, StatusUnit: "ready", HargaOTR: 28900000, MotorMotyID: s.motyByName["classic"], CreatedAt: now},
		{Merk: "Honda", MotorType: "Matic", Tahun: 2026, Warna: strPtr("Hitam"), NomorRangka: "MH1JF90-001", NomorMesin: "JF90E-001", CCMesin: strPtr("156.9 cc"), NomorPolisi: strPtr("D 5566 VWX"), StatusUnit: "ready", HargaOTR: 37459000, MotorMotyID: s.motyByName["matic"], CreatedAt: now},
		{Merk: "Honda", MotorType: "Maxi", Tahun: 2026, Warna: strPtr("Hitam Metalik"), NomorRangka: "MH1JF100-001", NomorMesin: "JF100E-001", CCMesin: strPtr("156.9 cc"), NomorPolisi: nil, StatusUnit: "ready", HargaOTR: 33400000, MotorMotyID: s.motyByName["maxi"], CreatedAt: now},
	}
	for _, seed := range seedMotors {
		_, _ = s.CreateMotor(context.Background(), seed)
	}

	seedAssets := []dealerdomain.MotorAsset{
		{FileName: "beat_cbs_hitam_2026.jpg", FileSize: 1250000, FileType: "jpg", FileURL: "https://storage.dealer.id/assets/beat_hitam.jpg"},
		{FileName: "vario160_abs_putih_side.jpg", FileSize: 1800000, FileType: "jpg", FileURL: "https://storage.dealer.id/assets/vario160_abs.jpg"},
		{FileName: "stylo_krem_retro_front.jpg", FileSize: 2100000, FileType: "jpg", FileURL: "https://storage.dealer.id/assets/stylo_krem.jpg"},
		{FileName: "pcx160_hitam_3d_view.pdf", FileSize: 850000, FileType: "pdf", FileURL: "https://storage.dealer.id/docs/pcx160_brosur.pdf"},
		{FileName: "adv160_hitam_action.jpg", FileSize: 1500000, FileType: "jpg", FileURL: "https://storage.dealer.id/assets/adv160.jpg"},
	}
	motorIDs := []int64{1, 10, 11, 12, 12}
	for i := range seedAssets {
		_, _ = s.CreateMotorAsset(context.Background(), motorIDs[i], seedAssets[i])
	}

	customer1DOB := parseDate("1990-05-15")
	customer2DOB := parseDate("1985-08-20")
	customer1Email := "kangdian@gmail.co.id"
	customer2Email := "winona@gmail.co.id"
	customer1Job := "Programmer"
	customer2Job := "Tiktok influecer"
	customer1Company := "PT. Codeid"
	customer2Company := "-"
	salary1 := 150000000.0
	salary2 := 120000000.0
	loc1 := int64(1)
	loc2 := int64(1)

	_, _ = s.CreateCustomer(context.Background(), dealerdomain.Customer{NIK: "3273010101010001", NamaLengkap: "Kang Dian", TanggalLahir: customer1DOB, NoHP: "0221234567", Email: &customer1Email, Pekerjaan: &customer1Job, Perusahaan: &customer1Company, Salary: &salary1, LocationID: &loc1, CreatedAt: now, UpdatedAt: now})
	_, _ = s.CreateCustomer(context.Background(), dealerdomain.Customer{NIK: "3273010202020002", NamaLengkap: "Winona", TanggalLahir: customer2DOB, NoHP: "081234567890", Email: &customer2Email, Pekerjaan: &customer2Job, Perusahaan: &customer2Company, Salary: &salary2, LocationID: &loc2, CreatedAt: now, UpdatedAt: now})

	seedProducts := []leasingdomain.LeasingProduct{
		{ProductID: 1, KodeProduk: "DP-RINGAN-24", NamaProduk: "DP Ringan 24 Bulan", TenorBulan: 24, DPPersenMin: 10.00, DPPersenMax: 20.00, BungaFlat: 1.20, AdminFee: 350000, Asuransi: true, CreatedAt: now},
		{ProductID: 2, KodeProduk: "SUPER-KILAT-12", NamaProduk: "Super Kilat 12 Bulan", TenorBulan: 12, DPPersenMin: 25.00, DPPersenMax: 40.00, BungaFlat: 1.00, AdminFee: 500000, Asuransi: true, CreatedAt: now},
		{ProductID: 3, KodeProduk: "BEBAS-1TH-36", NamaProduk: "Bebas Angsuran 1 Tahun Pertama (36 bln)", TenorBulan: 36, DPPersenMin: 15.00, DPPersenMax: 30.00, BungaFlat: 1.15, AdminFee: 400000, Asuransi: true, CreatedAt: now},
		{ProductID: 4, KodeProduk: "STANDAR-48", NamaProduk: "Standar Tenor Panjang 48 Bulan", TenorBulan: 48, DPPersenMin: 20.00, DPPersenMax: 35.00, BungaFlat: 1.30, AdminFee: 300000, Asuransi: true, CreatedAt: now},
		{ProductID: 5, KodeProduk: "LOW-DP-36", NamaProduk: "Low DP Mulai 500rb (promo Beat)", TenorBulan: 36, DPPersenMin: 5.00, DPPersenMax: 15.00, BungaFlat: 1.25, AdminFee: 450000, Asuransi: true, CreatedAt: now},
	}
	for _, product := range seedProducts {
		s.products[product.ProductID] = product
	}
}

// ListMotorTypes returns all motor types.
func (s *Store) ListMotorTypes(_ context.Context) ([]dealerdomain.MotorType, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]dealerdomain.MotorType, 0, len(s.motorTypes))
	for _, item := range s.motorTypes {
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].MotyID < items[j].MotyID })
	return items, nil
}

// ListMotors returns filtered motors with pagination.
func (s *Store) ListMotors(_ context.Context, filter dealerdomain.MotorFilter, page, limit int) ([]dealerdomain.Motor, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]dealerdomain.Motor, 0, len(s.motors))
	for _, motor := range s.motors {
		if !matchFilter(motor, filter) {
			continue
		}
		items = append(items, cloneMotor(motor))
	}
	sort.Slice(items, func(i, j int) bool { return items[i].MotorID < items[j].MotorID })

	total := len(items)
	start := (page - 1) * limit
	if start >= total {
		return []dealerdomain.Motor{}, total, nil
	}
	end := start + limit
	if end > total {
		end = total
	}
	return items[start:end], total, nil
}

// CreateMotor stores motor and enforces unique identity fields.
func (s *Store) CreateMotor(_ context.Context, motor dealerdomain.Motor) (dealerdomain.Motor, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.motorTypes[motor.MotorMotyID]; !ok {
		return dealerdomain.Motor{}, dealerdomain.ErrValidation
	}
	motyName := s.motorTypes[motor.MotorMotyID].MotyName
	if motor.MotorType != motyName {
		return dealerdomain.Motor{}, dealerdomain.ErrValidation
	}
	if _, exists := s.motorByRangka[motor.NomorRangka]; exists {
		return dealerdomain.Motor{}, dealerdomain.ErrConflict
	}
	if _, exists := s.motorByMesin[motor.NomorMesin]; exists {
		return dealerdomain.Motor{}, dealerdomain.ErrConflict
	}
	if motor.NomorPolisi != nil {
		plate := strings.ToLower(strings.TrimSpace(*motor.NomorPolisi))
		if plate != "" {
			if _, exists := s.motorByPolisi[plate]; exists {
				return dealerdomain.Motor{}, dealerdomain.ErrConflict
			}
		}
	}

	motor.MotorID = s.nextMotorID
	s.nextMotorID++
	s.motors[motor.MotorID] = cloneMotor(motor)
	s.motorByRangka[motor.NomorRangka] = motor.MotorID
	s.motorByMesin[motor.NomorMesin] = motor.MotorID
	if motor.NomorPolisi != nil {
		plate := strings.ToLower(strings.TrimSpace(*motor.NomorPolisi))
		if plate != "" {
			s.motorByPolisi[plate] = motor.MotorID
		}
	}
	return cloneMotor(motor), nil
}

// FindMotorByID returns motor by id.
func (s *Store) FindMotorByID(_ context.Context, motorID int64) (dealerdomain.Motor, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	motor, ok := s.motors[motorID]
	if !ok {
		return dealerdomain.Motor{}, dealerdomain.ErrNotFound
	}
	return cloneMotor(motor), nil
}

// UpdateMotor persists motor changes.
func (s *Store) UpdateMotor(_ context.Context, motor dealerdomain.Motor) (dealerdomain.Motor, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	current, ok := s.motors[motor.MotorID]
	if !ok {
		return dealerdomain.Motor{}, dealerdomain.ErrNotFound
	}

	if !equalOptional(current.NomorPolisi, motor.NomorPolisi) {
		if current.NomorPolisi != nil {
			delete(s.motorByPolisi, strings.ToLower(strings.TrimSpace(*current.NomorPolisi)))
		}
		if motor.NomorPolisi != nil {
			plate := strings.ToLower(strings.TrimSpace(*motor.NomorPolisi))
			if owner, exists := s.motorByPolisi[plate]; exists && owner != motor.MotorID {
				return dealerdomain.Motor{}, dealerdomain.ErrConflict
			}
			if plate != "" {
				s.motorByPolisi[plate] = motor.MotorID
			}
		}
	}

	s.motors[motor.MotorID] = cloneMotor(motor)
	return cloneMotor(motor), nil
}

// ListMotorAssets returns assets for motor id.
func (s *Store) ListMotorAssets(_ context.Context, motorID int64) ([]dealerdomain.MotorAsset, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, ok := s.motors[motorID]; !ok {
		return nil, dealerdomain.ErrNotFound
	}
	items := make([]dealerdomain.MotorAsset, 0)
	for _, item := range s.motorAssets {
		if item.MoasMotorID == motorID {
			items = append(items, cloneAsset(item))
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].MoasID < items[j].MoasID })
	return items, nil
}

// CreateMotorAsset adds asset to motor.
func (s *Store) CreateMotorAsset(_ context.Context, motorID int64, asset dealerdomain.MotorAsset) (dealerdomain.MotorAsset, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.motors[motorID]; !ok {
		return dealerdomain.MotorAsset{}, dealerdomain.ErrNotFound
	}
	asset.MoasID = s.nextAssetID
	asset.MoasMotorID = motorID
	if asset.CreatedAt.IsZero() {
		asset.CreatedAt = time.Now().UTC().Truncate(time.Second)
	}
	s.nextAssetID++
	s.motorAssets[asset.MoasID] = cloneAsset(asset)
	return cloneAsset(asset), nil
}

// CreateCustomer stores customer with unique checks.
func (s *Store) CreateCustomer(_ context.Context, customer dealerdomain.Customer) (dealerdomain.Customer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.customerByNIK[customer.NIK]; exists {
		return dealerdomain.Customer{}, dealerdomain.ErrConflict
	}
	if _, exists := s.customerByPhone[customer.NoHP]; exists {
		return dealerdomain.Customer{}, dealerdomain.ErrConflict
	}
	if customer.Email != nil {
		email := strings.ToLower(strings.TrimSpace(*customer.Email))
		if email != "" {
			if _, exists := s.customerByEmail[email]; exists {
				return dealerdomain.Customer{}, dealerdomain.ErrConflict
			}
		}
	}

	customer.CustomerID = s.nextCustomerID
	s.nextCustomerID++
	s.customers[customer.CustomerID] = cloneCustomer(customer)
	s.customerByNIK[customer.NIK] = customer.CustomerID
	s.customerByPhone[customer.NoHP] = customer.CustomerID
	if customer.Email != nil {
		email := strings.ToLower(strings.TrimSpace(*customer.Email))
		if email != "" {
			s.customerByEmail[email] = customer.CustomerID
		}
	}
	return cloneCustomer(customer), nil
}

// FindCustomerByID returns customer by id.
func (s *Store) FindCustomerByID(_ context.Context, customerID int64) (dealerdomain.Customer, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	customer, ok := s.customers[customerID]
	if !ok {
		return dealerdomain.Customer{}, dealerdomain.ErrNotFound
	}
	return cloneCustomer(customer), nil
}

// ListProducts returns leasing products for phase-4 listing.
func (s *Store) ListProducts(_ context.Context, page, limit int) ([]leasingdomain.LeasingProduct, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]leasingdomain.LeasingProduct, 0, len(s.products))
	for _, item := range s.products {
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ProductID < items[j].ProductID })

	total := len(items)
	start := (page - 1) * limit
	if start >= total {
		return []leasingdomain.LeasingProduct{}, total, nil
	}
	end := start + limit
	if end > total {
		end = total
	}
	return items[start:end], total, nil
}

// FindProductByID returns leasing product by id.
func (s *Store) FindProductByID(_ context.Context, productID int64) (leasingdomain.LeasingProduct, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	item, ok := s.products[productID]
	if !ok {
		return leasingdomain.LeasingProduct{}, leasingdomain.ErrNotFound
	}
	return item, nil
}

// FindMotorBasisByID returns motor fields needed for simulation.
func (s *Store) FindMotorBasisByID(_ context.Context, motorID int64) (leasingdomain.MotorBasis, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	motor, ok := s.motors[motorID]
	if !ok {
		return leasingdomain.MotorBasis{}, leasingdomain.ErrNotFound
	}
	return leasingdomain.MotorBasis{MotorID: motor.MotorID, HargaOTR: motor.HargaOTR, StatusUnit: motor.StatusUnit}, nil
}

func matchFilter(motor dealerdomain.Motor, filter dealerdomain.MotorFilter) bool {
	if filter.Q != nil {
		q := strings.ToLower(strings.TrimSpace(*filter.Q))
		if q != "" {
			pool := []string{motor.Merk, motor.MotorType, motor.NomorRangka, motor.NomorMesin}
			if motor.Warna != nil {
				pool = append(pool, *motor.Warna)
			}
			if motor.NomorPolisi != nil {
				pool = append(pool, *motor.NomorPolisi)
			}
			matched := false
			for _, item := range pool {
				if strings.Contains(strings.ToLower(item), q) {
					matched = true
					break
				}
			}
			if !matched {
				return false
			}
		}
	}
	if filter.MotorType != nil && strings.TrimSpace(*filter.MotorType) != "" {
		if !strings.EqualFold(motor.MotorType, strings.TrimSpace(*filter.MotorType)) {
			return false
		}
	}
	if filter.Status != nil && strings.TrimSpace(*filter.Status) != "" {
		if !strings.EqualFold(motor.StatusUnit, strings.TrimSpace(*filter.Status)) {
			return false
		}
	}
	if filter.Year != nil && motor.Tahun != *filter.Year {
		return false
	}
	if filter.MinPrice != nil && motor.HargaOTR < *filter.MinPrice {
		return false
	}
	if filter.MaxPrice != nil && motor.HargaOTR > *filter.MaxPrice {
		return false
	}
	return true
}

func cloneMotor(motor dealerdomain.Motor) dealerdomain.Motor {
	copy := motor
	if motor.Warna != nil {
		v := *motor.Warna
		copy.Warna = &v
	}
	if motor.CCMesin != nil {
		v := *motor.CCMesin
		copy.CCMesin = &v
	}
	if motor.NomorPolisi != nil {
		v := *motor.NomorPolisi
		copy.NomorPolisi = &v
	}
	return copy
}

func cloneAsset(asset dealerdomain.MotorAsset) dealerdomain.MotorAsset {
	return asset
}

func cloneCustomer(customer dealerdomain.Customer) dealerdomain.Customer {
	copy := customer
	if customer.TanggalLahir != nil {
		v := *customer.TanggalLahir
		copy.TanggalLahir = &v
	}
	if customer.Email != nil {
		v := *customer.Email
		copy.Email = &v
	}
	if customer.Pekerjaan != nil {
		v := *customer.Pekerjaan
		copy.Pekerjaan = &v
	}
	if customer.Perusahaan != nil {
		v := *customer.Perusahaan
		copy.Perusahaan = &v
	}
	if customer.Salary != nil {
		v := *customer.Salary
		copy.Salary = &v
	}
	if customer.LocationID != nil {
		v := *customer.LocationID
		copy.LocationID = &v
	}
	return copy
}

func equalOptional(a, b *string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return strings.TrimSpace(*a) == strings.TrimSpace(*b)
}

func strPtr(value string) *string {
	return &value
}

func parseDate(value string) *time.Time {
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return nil
	}
	parsed = parsed.UTC()
	return &parsed
}
