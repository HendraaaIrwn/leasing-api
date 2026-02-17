package memory

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/hendra/honda-api-v1/internal/master/domain"
)

// Store implements master.Repository in memory for MVP/stub phase.
type Store struct {
	mu sync.RWMutex

	nextLocationID int64
	nextTaskID     int64
	nextAttrID     int64

	provinces  map[int64]domain.Province
	kabupaten  map[int64]domain.Kabupaten
	kecamatan  map[int64]domain.Kecamatan
	kelurahan  map[int64]domain.Kelurahan
	locations  map[int64]domain.Location
	tasks      map[int64]domain.TemplateTask
	attributes map[int64]domain.TemplateTaskAttribute

	roleIDs map[int64]struct{}
}

// NewStore creates seeded in-memory master store.
func NewStore() *Store {
	s := &Store{
		nextLocationID: 1,
		nextTaskID:     1,
		nextAttrID:     1,
		provinces:      make(map[int64]domain.Province),
		kabupaten:      make(map[int64]domain.Kabupaten),
		kecamatan:      make(map[int64]domain.Kecamatan),
		kelurahan:      make(map[int64]domain.Kelurahan),
		locations:      make(map[int64]domain.Location),
		tasks:          make(map[int64]domain.TemplateTask),
		attributes:     make(map[int64]domain.TemplateTaskAttribute),
		roleIDs:        make(map[int64]struct{}),
	}
	s.seed()
	return s
}

func (s *Store) seed() {
	for _, roleID := range []int64{1, 2, 3, 4, 5, 6, 7, 8} {
		s.roleIDs[roleID] = struct{}{}
	}

	s.provinces[1] = domain.Province{ProvID: 1, ProvName: "Jawa Barat"}

	kabupatenNames := []string{
		"Kabupaten Bandung",
		"Kabupaten Bandung Barat",
		"Kabupaten Bekasi",
		"Kabupaten Bogor",
		"Kabupaten Ciamis",
		"Kabupaten Cianjur",
		"Kabupaten Cirebon",
		"Kabupaten Garut",
		"Kabupaten Indramayu",
		"Kabupaten Karawang",
		"Kabupaten Kuningan",
		"Kabupaten Majalengka",
		"Kabupaten Pangandaran",
		"Kabupaten Purwakarta",
		"Kabupaten Subang",
		"Kabupaten Sukabumi",
		"Kabupaten Sumedang",
		"Kabupaten Tasikmalaya",
		"Kota Bandung",
		"Kota Bekasi",
		"Kota Bogor",
		"Kota Cimahi",
		"Kota Cirebon",
		"Kota Depok",
		"Kota Sukabumi",
		"Kota Tasikmalaya",
		"Kota Banjar",
	}
	for i, name := range kabupatenNames {
		id := int64(i + 1)
		s.kabupaten[id] = domain.Kabupaten{KabID: id, KabName: name, ProvID: 1}
	}

	s.kecamatan[1] = domain.Kecamatan{KecID: 1, KecName: "Andir", KabID: 19}
	s.kecamatan[2] = domain.Kecamatan{KecID: 2, KecName: "Antapani", KabID: 19}
	s.kecamatan[3] = domain.Kecamatan{KecID: 3, KecName: "Arcamanik", KabID: 19}
	s.kecamatan[4] = domain.Kecamatan{KecID: 4, KecName: "Astanaanyar", KabID: 19}
	s.kecamatan[5] = domain.Kecamatan{KecID: 5, KecName: "Bandung Kulon", KabID: 19}

	kelurahanNames := []string{"Caringin", "Cibuntu", "Cijerah", "Gempolsari", "Cigondewah Kaler", "Cigondewah Kidul", "Warung Muncang", "Cigondewah Rahayu"}
	for i, name := range kelurahanNames {
		id := int64(i + 1)
		s.kelurahan[id] = domain.Kelurahan{KelID: id, KelName: name, KecID: 5}
	}

	addr1 := "Jl. Soekarno Hatta No. 123, Caringin"
	postal1 := "40212"
	lng1 := 107.612345
	lat1 := -6.912345
	kel1 := int64(1)
	s.locations[1] = domain.Location{
		LocationID:    1,
		StreetAddress: &addr1,
		PostalCode:    &postal1,
		Longitude:     &lng1,
		Latitude:      &lat1,
		KelID:         &kel1,
	}

	addr2 := "Jl. Terusan Buahbatu No. 45, Cijerah"
	postal2 := "40213"
	lng2 := 107.598765
	lat2 := -6.923456
	kel2 := int64(3)
	s.locations[2] = domain.Location{LocationID: 2, StreetAddress: &addr2, PostalCode: &postal2, Longitude: &lng2, Latitude: &lat2, KelID: &kel2}

	addr3 := "Komplek Griya Bandung Indah, Warung Muncang"
	postal3 := "40211"
	lng3 := 107.585678
	lat3 := -6.935678
	kel3 := int64(7)
	s.locations[3] = domain.Location{LocationID: 3, StreetAddress: &addr3, PostalCode: &postal3, Longitude: &lng3, Latitude: &lat3, KelID: &kel3}
	s.nextLocationID = 4

	now := time.Now().UTC().Truncate(time.Second)
	tasks := []domain.TemplateTask{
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
	for _, task := range tasks {
		s.tasks[task.TetaID] = task
	}
	s.nextTaskID = 12

	attrs := []domain.TemplateTaskAttribute{
		{TetatID: 1, TetatName: "Upload KTP", TetatTetaID: 1, Description: strPtr("Foto KTP asli"), IsRequired: true, AttributeType: "file", CreatedAt: now},
		{TetatID: 2, TetatName: "Upload KK", TetatTetaID: 1, Description: strPtr("Kartu Keluarga"), IsRequired: true, AttributeType: "file", CreatedAt: now},
		{TetatID: 3, TetatName: "Slip Gaji / Bukti Penghasilan", TetatTetaID: 1, Description: strPtr("3 bulan terakhir atau surat usaha"), IsRequired: true, AttributeType: "file", CreatedAt: now},
		{TetatID: 4, TetatName: "Foto Rumah Depan & Sekitar", TetatTetaID: 3, Description: strPtr("Minimal 3-5 foto"), IsRequired: true, AttributeType: "file", CreatedAt: now},
		{TetatID: 5, TetatName: "Foto Selfie + KTP di Lokasi", TetatTetaID: 3, Description: strPtr("Verifikasi identitas"), IsRequired: true, AttributeType: "file", CreatedAt: now},
		{TetatID: 6, TetatName: "Catatan Wawancara", TetatTetaID: 3, Description: strPtr("Pekerjaan, penghasilan, kondisi rumah"), IsRequired: true, AttributeType: "text", CreatedAt: now},
		{TetatID: 7, TetatName: "Tanda Tangan Digital / Fisik", TetatTetaID: 6, Description: strPtr("Perjanjian pembiayaan"), IsRequired: true, AttributeType: "file", CreatedAt: now},
		{TetatID: 8, TetatName: "Foto Serah Terima Unit", TetatTetaID: 9, Description: strPtr("Customer terima motor + kunci"), IsRequired: true, AttributeType: "file", CreatedAt: now},
	}
	for _, attr := range attrs {
		s.attributes[attr.TetatID] = attr
	}
	s.nextAttrID = 9
}

// ListProvinces returns all provinces.
func (s *Store) ListProvinces(_ context.Context) ([]domain.Province, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]domain.Province, 0, len(s.provinces))
	for _, item := range s.provinces {
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ProvID < items[j].ProvID })
	return items, nil
}

// ListKabupatenByProvID returns kabupaten by province id.
func (s *Store) ListKabupatenByProvID(_ context.Context, provID int64) ([]domain.Kabupaten, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]domain.Kabupaten, 0)
	for _, item := range s.kabupaten {
		if item.ProvID == provID {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].KabID < items[j].KabID })
	return items, nil
}

// ListKecamatanByKabID returns kecamatan by kabupaten id.
func (s *Store) ListKecamatanByKabID(_ context.Context, kabID int64) ([]domain.Kecamatan, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]domain.Kecamatan, 0)
	for _, item := range s.kecamatan {
		if item.KabID == kabID {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].KecID < items[j].KecID })
	return items, nil
}

// ListKelurahanByKecID returns kelurahan by kecamatan id.
func (s *Store) ListKelurahanByKecID(_ context.Context, kecID int64) ([]domain.Kelurahan, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]domain.Kelurahan, 0)
	for _, item := range s.kelurahan {
		if item.KecID == kecID {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].KelID < items[j].KelID })
	return items, nil
}

// CreateLocation persists a location.
func (s *Store) CreateLocation(_ context.Context, location domain.Location) (domain.Location, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if location.KelID == nil || *location.KelID <= 0 {
		return domain.Location{}, domain.ErrValidation
	}
	if _, ok := s.kelurahan[*location.KelID]; !ok {
		return domain.Location{}, domain.ErrValidation
	}

	location.LocationID = s.nextLocationID
	s.nextLocationID++
	s.locations[location.LocationID] = cloneLocation(location)
	return cloneLocation(location), nil
}

// FindLocationByID returns location by id.
func (s *Store) FindLocationByID(_ context.Context, locationID int64) (domain.Location, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	item, ok := s.locations[locationID]
	if !ok {
		return domain.Location{}, domain.ErrNotFound
	}
	return cloneLocation(item), nil
}

// ListTemplateTasks returns all template tasks.
func (s *Store) ListTemplateTasks(_ context.Context) ([]domain.TemplateTask, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]domain.TemplateTask, 0, len(s.tasks))
	for _, item := range s.tasks {
		items = append(items, cloneTask(item))
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].SequenceNo == items[j].SequenceNo {
			return items[i].TetaID < items[j].TetaID
		}
		return items[i].SequenceNo < items[j].SequenceNo
	})
	return items, nil
}

// CreateTemplateTask persists template task record.
func (s *Store) CreateTemplateTask(_ context.Context, task domain.TemplateTask) (domain.TemplateTask, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.roleIDs[task.TetaRoleID]; !ok {
		return domain.TemplateTask{}, domain.ErrValidation
	}

	task.TetaID = s.nextTaskID
	s.nextTaskID++
	s.tasks[task.TetaID] = cloneTask(task)
	return cloneTask(task), nil
}

// ListTemplateTaskAttributes returns attributes by task id.
func (s *Store) ListTemplateTaskAttributes(_ context.Context, taskID int64) ([]domain.TemplateTaskAttribute, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, ok := s.tasks[taskID]; !ok {
		return nil, domain.ErrNotFound
	}

	items := make([]domain.TemplateTaskAttribute, 0)
	for _, item := range s.attributes {
		if item.TetatTetaID == taskID {
			items = append(items, cloneAttribute(item))
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].TetatID < items[j].TetatID })
	return items, nil
}

// CreateTemplateTaskAttribute persists attribute for task.
func (s *Store) CreateTemplateTaskAttribute(_ context.Context, taskID int64, attribute domain.TemplateTaskAttribute) (domain.TemplateTaskAttribute, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.tasks[taskID]; !ok {
		return domain.TemplateTaskAttribute{}, domain.ErrNotFound
	}

	attribute.TetatID = s.nextAttrID
	attribute.TetatTetaID = taskID
	s.nextAttrID++
	s.attributes[attribute.TetatID] = cloneAttribute(attribute)
	return cloneAttribute(attribute), nil
}

func cloneLocation(location domain.Location) domain.Location {
	copy := location
	if location.StreetAddress != nil {
		v := *location.StreetAddress
		copy.StreetAddress = &v
	}
	if location.PostalCode != nil {
		v := *location.PostalCode
		copy.PostalCode = &v
	}
	if location.Longitude != nil {
		v := *location.Longitude
		copy.Longitude = &v
	}
	if location.Latitude != nil {
		v := *location.Latitude
		copy.Latitude = &v
	}
	if location.KelID != nil {
		v := *location.KelID
		copy.KelID = &v
	}
	return copy
}

func cloneTask(task domain.TemplateTask) domain.TemplateTask {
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

func cloneAttribute(attribute domain.TemplateTaskAttribute) domain.TemplateTaskAttribute {
	copy := attribute
	if attribute.Description != nil {
		v := *attribute.Description
		copy.Description = &v
	}
	return copy
}

func strPtr(value string) *string {
	return &value
}
