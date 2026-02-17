# Product Requirements Document (PRD)
## REST API Leasing Motor (Golang)

- Versi: 1.2
- Tanggal: 2026-02-17
- Status: Draft untuk eksekusi MVP
- Sumber utama: 
  - `/Users/hendra/Downloads/01-00-schema.sql`
  - `/Users/hendra/Downloads/01-01-user-ddl.sql`
  - `/Users/hendra/Downloads/01-02-user-dml.sql`
  - `/Users/hendra/Downloads/02-01-mst-wilayah.sql`
  - `/Users/hendra/Downloads/02-02-mst-task.sql`
  - `/Users/hendra/Downloads/03-01-dealer-ddl.sql`
  - `/Users/hendra/Downloads/03-02-dealer-dml.sql`
  - `/Users/hendra/Downloads/04-01-leasing-ddl.sql`
  - `/Users/hendra/Downloads/04-02-leasing-dml.sql`
  - ERD, mockup mobile, dan alur proses leasing motor yang dilampirkan

## Keputusan Final MVP (2026-02-17)
- Tidak menambahkan `branch_id` pada MVP.
- OTP ditunda (post-MVP).
- Upload dokumen menggunakan endpoint presigned URL dari backend.
- Auto scoring MVP memakai stub service.
- Status istilah distandardkan ke `cancelled`.
- Nilai finansial kontrak dihitung server (client tidak jadi sumber hitung).
- `bunga_flat` ditetapkan sebagai bunga flat per tahun.
- Alokasi pembayaran: `oldest due first`.
- Endpoint kritikal memakai `Idempotency-Key`.
- Customer hanya melihat kontraknya sendiri via endpoint khusus (`/me/contracts`).
- Customer boleh edit pengajuan selama kontrak masih status `draft`.
- Audit log dikirim ke external log sink.
- Definition MVP berhenti di kontrak status `active`.

## 1. Ringkasan Produk
Sistem ini adalah backend REST API untuk proses leasing motor end-to-end: dari simulasi dan pengajuan, verifikasi dan survei, approval, akad, pembayaran DP, delivery unit, hingga cicilan bulanan. API digunakan oleh aplikasi mobile internal/external sesuai mockup (home, katalog motor, simulasi, order detail, inbox proses, delivery), dan dibangun menggunakan pola N-layer architecture pada backend Golang.

## 2. Latar Belakang dan Masalah
Proses leasing motor umumnya tersebar di banyak channel (sales, surveyor, admin, finance, collection) dan rawan ketidaksinkronan data. Diperlukan satu API terpusat dengan:
- kontrol role/permission yang tegas,
- status kontrak dan task yang dapat ditrack,
- integrasi data master wilayah dan stok motor,
- jadwal angsuran serta pencatatan pembayaran,
- dokumentasi digital (KTP, akad, bukti serah terima).

## 3. Tujuan Produk
- Menyediakan API leasing motor yang konsisten dengan desain database 5 schema: `account`, `mst`, `dealer`, `leasing`, `finance`.
- Memastikan alur bisnis sesuai proses: request -> scoring -> survey -> approval -> akad -> payment -> delivery -> cicilan.
- Menyediakan API mobile-ready untuk list, detail, progress checklist, dan inbox berbasis role.

## 4. Sasaran dan KPI
- 100% endpoint MVP berjalan untuk alur kontrak hingga status `active`.
- Waktu respon p95 endpoint baca (GET list/detail) <= 300 ms.
- Waktu respon p95 endpoint tulis (POST/PATCH) <= 700 ms.
- Error rate API < 1% per hari.
- 0 akses data lintas role yang tidak berizin (RBAC enforcement).

## 5. Persona dan Peran
Mengacu ke `account.roles`:
- `SUPER_ADMIN`: full control (konfigurasi, user management).
- `ADMIN_CABANG`: approve/reject, monitoring cabang.
- `SALES`: input pengajuan, simulasi, follow-up customer.
- `SURVEYOR`: proses survey lapangan dan hasil verifikasi.
- `FINANCE`: verifikasi DP/biaya awal, pembayaran ke dealer.
- `COLLECTION`: monitoring cicilan, follow-up tunggakan.
- `CUSTOMER`: lihat kontrak sendiri, jadwal cicilan, bukti bayar.
- `SYSTEM`: proses otomatis (notifikasi, close process, scheduler).

## 6. Ruang Lingkup
### 6.1 In-Scope (MVP)
- Authentication (phone/email + PIN/password), OAuth provider management.
- RBAC: role, permission, mapping user-role dan role-permission.
- Master data wilayah (provinsi/kabupaten/kecamatan/kelurahan/lokasi).
- Master template task leasing dan atribut task.
- Data customer, motor type, motor, motor assets.
- Product leasing, kontrak leasing, dokumen kontrak.
- Task operasional per kontrak (instansiasi dari template).
- Generate jadwal angsuran, pencatatan pembayaran.
- Inbox/list kontrak berdasarkan status dan role.
- Presigned upload flow untuk dokumen (contract, task evidence, motor assets).
- Endpoint customer self-service untuk lihat kontraknya sendiri (`/me/contracts`).
- Auto scoring menggunakan stub service untuk fase MVP.

### 6.2 Out-of-Scope (fase lanjut)
- Integrasi real-time SLIK OJK production.
- Integrasi payment gateway auto-callback penuh.
- OCR dokumen, face match, dan antifraud lanjutan.
- Penjadwalan route delivery multi-cabang.
- OTP authentication.
- Branch scoping (`branch_id`) lintas entitas.

## 7. Alur Bisnis End-to-End
Alur dari diagram proses:
1. Customer tertarik -> pilih motor -> simulasi.
2. Isi pengajuan + unggah dokumen.
3. Auto scoring awal (SLIK, duplikasi, DSR).
4. Jika lolos: pre-approval. Jika tidak: review manual.
5. Survei/home visit.
6. Approval final (ACC) atau reject/minta syarat tambahan.
7. Akad dan tanda tangan.
8. Bayar DP + admin + asuransi.
9. Leasing bayar dealer (PO pembelian unit).
10. Cek stock: ready -> kirim; tidak ready -> inden.
11. Delivery + serah terima dokumen.
12. Mulai cicilan bulanan.

Implementasi workflow task mengikuti `mst.template_tasks` (sequence 1-11) dan disalin ke `leasing.leasing_tasks` saat kontrak dibuat.

## 8. Kebutuhan Fungsional
### 8.1 Modul Account & Security
- Registrasi user internal/customer.
- Login via phone/email + PIN/password.
- OTP ditunda (belum masuk MVP).
- Opsi OAuth provider (`google`, `apple`, dst) untuk ekstensi login social.
- Locking account berbasis `failed_attempts` dan `locked_until`.
- Assign role ke user dan enforce permission di seluruh endpoint.

### 8.2 Modul Master Wilayah
- API hierarki wilayah: provinsi -> kabupaten -> kecamatan -> kelurahan.
- API lokasi lengkap (alamat, kode pos, latitude, longitude).
- Mendukung pemilihan alamat customer dan verifikasi lokasi survei.

### 8.3 Modul Dealer
- Kelola customer (`dealer.customers`) dengan NIK, kontak, pekerjaan, salary, lokasi.
- Kelola kategori motor (`motor_types`) dan stok motor (`motors`).
- Filter motor berdasar tipe, status unit, harga, tahun.
- Kelola aset motor (foto/brosur dokumen) (`motor_assets`).

### 8.4 Modul Leasing Product dan Simulasi
- Kelola paket leasing (`leasing_product`) dengan tenor, DP min-max, bunga, fee.
- `bunga_flat` ditafsirkan sebagai persentase flat per tahun.
- Simulasi kredit dari motor + produk + DP (nominal/percent).
- Validasi DP harus berada pada rentang `dp_persen_min` s.d `dp_persen_max`.

### 8.5 Modul Kontrak Leasing
- Buat kontrak dari customer, motor, produk.
- Edit pengajuan kontrak saat status `draft`.
- Generate `contract_number` unik.
- Hitung field finansial di server: `pokok_pinjaman`, `total_pinjaman`, `cicilan_per_bulan`.
- Kelola status kontrak: `draft`, `approved`, `active`, `late`, `paid_off`, `repo`, `cancelled`.
- Simpan dokumen kontrak (KTP, akad, foto unit, dll).

### 8.6 Modul Task Leasing
- Saat kontrak dibuat, bootstrap tasks dari `mst.template_tasks` ke `leasing.leasing_tasks`.
- Task memiliki role owner (`role_id`) dan sequence.
- Tiap task memiliki atribut checklist/bukti (`leasing_tasks_attributes`).
- Status task: `inprogress`, `completed`, `cancelled`.

### 8.7 Modul Payment & Collection
- Generate jadwal angsuran ke `finance.payment_schedule`.
- Catat pembayaran ke `finance.payments` (transfer, tunai, VA, minimarket).
- Update status jadwal: `unpaid`, `partial`, `paid`, `overdue`.
- Sinkronkan status kontrak ke `late` jika tunggakan melewati jatuh tempo.
- Strategi alokasi pembayaran: `oldest due first`.

### 8.8 Modul Inbox/Progress (sesuai mockup)
- Endpoint inbox per role dengan tab status: `request`, `progress`, `completed`, `pending`, `cancelled`.
- Endpoint order detail berisi:
  - ringkasan order,
  - rincian pembiayaan,
  - checklist progress per task.
- Endpoint delivery list untuk tahapan kirim unit dan unggah bukti terima.

## 9. Kebutuhan API (High-Level Endpoint)
Base path: `/api/v1`

### 9.1 Auth & User
- `POST /auth/login`
- `POST /auth/refresh`
- `POST /auth/logout`
- `GET /auth/me`
- `GET /me/contracts`
- `POST /users`
- `GET /users/{id}`
- `PATCH /users/{id}`
- `POST /users/{id}/roles`

### 9.2 Role & Permission
- `GET /roles`
- `GET /permissions`
- `GET /roles/{id}/permissions`
- `POST /roles/{id}/permissions`

### 9.3 OAuth Provider
- `GET /oauth/providers`
- `POST /oauth/providers`
- `PATCH /oauth/providers/{id}`
- `POST /oauth/link`

### 9.4 Master Wilayah
- `GET /masters/provinces`
- `GET /masters/kabupaten?prov_id=`
- `GET /masters/kecamatan?kab_id=`
- `GET /masters/kelurahan?kec_id=`
- `POST /masters/locations`
- `GET /masters/locations/{id}`
- `GET /masters/template-tasks`
- `POST /masters/template-tasks`
- `GET /masters/template-tasks/{id}/attributes`
- `POST /masters/template-tasks/{id}/attributes`

### 9.5 Dealer
- `GET /dealer/motor-types`
- `GET /dealer/motors`
- `GET /dealer/motors/{id}`
- `POST /dealer/motors`
- `PATCH /dealer/motors/{id}`
- `POST /dealer/motors/{id}/assets`
- `POST /dealer/customers`
- `GET /dealer/customers/{id}`

### 9.6 Leasing
- `GET /leasing/products`
- `POST /leasing/simulations`
- `POST /leasing/contracts`
- `GET /leasing/contracts/{id}`
- `PATCH /leasing/contracts/{id}` (edit pengajuan, status `draft` saja)
- `POST /leasing/contracts/{id}/scoring` (stub service)
- `PATCH /leasing/contracts/{id}/status`
- `POST /leasing/contracts/{id}/documents`
- `GET /leasing/contracts/{id}/tasks`
- `PATCH /leasing/tasks/{task_id}`
- `POST /leasing/tasks/{task_id}/attributes`

### 9.7 Payment
- `POST /finance/contracts/{id}/schedules/generate`
- `GET /finance/contracts/{id}/schedules`
- `POST /finance/payments`
- `GET /finance/contracts/{id}/payments`

### 9.8 Inbox & Dashboard
- `GET /inbox/contracts?tab=&role=`
- `GET /inbox/contracts/{id}/progress`
- `GET /dashboard/summary`

### 9.9 Storage
- `POST /files/presign`

## 10. Aturan Bisnis Inti
- User aktif (`is_active=true`) saja boleh login.
- `phone_number` wajib unik untuk login utama.
- Kontrak hanya boleh dibuat jika:
  - customer valid,
  - motor status `ready` atau `booked`,
  - DP memenuhi range produk.
- Ketika kontrak `active`, status motor menjadi `leased`.
- Jika kontrak `cancelled` sebelum akad, status motor kembali `ready`.
- Nilai finansial kontrak dihitung server, bukan final value dari client request.
- `bunga_flat` diperlakukan sebagai bunga flat per tahun.
- Header `Idempotency-Key` wajib untuk endpoint kritikal:
  - create contract,
  - generate schedule,
  - record payment.
- Semua upload dokumen dibatasi tipe: `png`, `jpg`, `jpeg`, `pdf`, `doc`, `docx`.
- Task dengan `is_required=true` wajib `completed` sebelum lanjut ke approval final.
- Semua perubahan status wajib tercatat audit trail (siapa, kapan, dari status apa, ke status apa).
- Akses customer wajib terisolasi (customer hanya boleh baca kontraknya sendiri).
- Customer boleh edit data pengajuan hanya ketika kontrak berstatus `draft`.

### 10.1 State Transition (MVP lock)
- Kontrak:
  - `draft -> draft` (edit data pengajuan) oleh `CUSTOMER`, `SALES`, atau `ADMIN_CABANG`
  - `draft -> approved` oleh `ADMIN_CABANG`
  - `draft -> cancelled` oleh `SALES` atau `ADMIN_CABANG`
  - `approved -> active` oleh `FINANCE`
  - `approved -> cancelled` oleh `ADMIN_CABANG`
- Task:
  - `inprogress -> completed` oleh role owner task
  - `inprogress -> cancelled` oleh `ADMIN_CABANG`

## 11. Requirement Non-Fungsional
### 11.1 Keamanan
- JWT access token + refresh token.
- Hash password dan PIN (argon2id/bcrypt).
- RBAC middleware di seluruh endpoint non-public.
- Rate limit pada endpoint login.
- Field sensitif (misal `client_secret`) terenkripsi di level aplikasi.

### 11.2 Performa
- Pagination default di endpoint list.
- Gunakan index yang sudah didefinisikan di SQL.
- Query N+1 harus dihindari pada endpoint detail kontrak.

### 11.3 Reliabilitas
- Soft timeout DB dan retry terbatas untuk operasi idempotent.
- Scheduler harian untuk update `overdue` dan reminder cicilan disiapkan pasca-MVP (setelah fase `active`).
- Monitoring log error + tracing per request.

### 11.4 Observability dan Audit
- Correlation ID per request.
- Audit log untuk login, assign role, approval/reject, pembayaran.
- Audit log dikirim ke external log sink.
- Metric minimal: throughput, latency, error ratio.

## 12. Arsitektur N-Layer (Wajib Implementasi)
### 12.1 Definisi Layer
- `Delivery Layer` (Interface/API): HTTP handler, routing, request validation, response mapping, auth middleware.
- `Application Layer` (Use Case): orkestrasi alur bisnis lintas domain, transaction boundary, policy-level authorization.
- `Domain Layer` (Core Business): entity, value object, business rule, interface/port repository.
- `Infrastructure Layer` (Adapter): implementasi database PostgreSQL, storage dokumen, OAuth client, scheduler, notifier.

### 12.2 Aturan Dependency Antar Layer
- `Delivery` hanya boleh bergantung ke `Application`.
- `Application` hanya boleh bergantung ke `Domain` (dan interface lintas concern yang disepakati).
- `Domain` tidak boleh bergantung ke framework HTTP/ORM/driver DB.
- `Infrastructure` mengimplementasikan kontrak yang dibutuhkan `Domain/Application`, lalu diinjeksi saat bootstrap aplikasi.
- Dependency direction harus inward (menuju domain/core), tidak boleh sebaliknya.

### 12.3 Struktur Folder Golang (Referensi)
```text
cmd/
  api/
    main.go
internal/
  account/
    delivery/http/
    application/
    domain/
    infrastructure/postgres/
  mst/
    delivery/http/
    application/
    domain/
    infrastructure/postgres/
  dealer/
    delivery/http/
    application/
    domain/
    infrastructure/postgres/
  leasing/
    delivery/http/
    application/
    domain/
    infrastructure/postgres/
  finance/
    delivery/http/
    application/
    domain/
    infrastructure/postgres/
  platform/
    config/
    database/
    auth/
    logger/
    observability/
```

### 12.4 Alur Request di N-Layer
1. Request masuk ke `Delivery Layer` (handler + validator + auth context).
2. Handler memanggil `Application Use Case`.
3. Use case menjalankan rule di `Domain` dan memanggil interface repository.
4. Interface direalisasikan oleh `Infrastructure` (PostgreSQL/service adapter).
5. Hasil dikembalikan ke handler untuk response API.

### 12.5 Konsekuensi Teknis
- Semua modul (`account`, `mst`, `dealer`, `leasing`, `finance`) wajib mengikuti pola layer yang sama.
- Unit test fokus di `Application` dan `Domain`; integration test fokus di `Delivery` + `Infrastructure`.
- Migrasi database tetap terpusat, tetapi query/repository dipisah per domain module.

## 13. Data Model Ringkas (sesuai ERD/SQL)
- `account`: users, roles, permissions, user_roles, role_permission, oauth_providers, user_oauth_provider.
- `mst`: province, kabupaten, kecamatan, kelurahan, locations, template_tasks, template_task_attributes.
- `dealer`: customers, motor_types, motors, motor_assets.
- `leasing`: leasing_product, leasing_contract, leasing_tasks, leasing_tasks_attributes, leasing_contract_documents.
- `finance`: payment_schedule, payments.

## 14. Mapping Mockup ke API
- Home app: `GET /dashboard/summary`, `GET /dealer/motors?featured=true`.
- List motor + filter type/harga: `GET /dealer/motors`.
- Detail motor + simulasi: `GET /dealer/motors/{id}` + `POST /leasing/simulations`.
- Upload file: `POST /files/presign` lalu simpan metadata dokumen melalui endpoint domain terkait.
- Order details: `GET /inbox/contracts/{id}/progress`.
- Inbox tab request/progress/completed: `GET /inbox/contracts?tab=`.
- Delivery tab + upload evidence: `PATCH /leasing/tasks/{task_id}` + `POST /leasing/tasks/{task_id}/attributes`.

## 15. Acceptance Criteria MVP
- User dengan role `SALES` dapat membuat pengajuan hingga kontrak `draft`.
- `ADMIN_CABANG` dapat approve/reject kontrak berdasarkan hasil task survei.
- `FINANCE` dapat mencatat pembayaran DP dan generate jadwal angsuran.
- `CUSTOMER` hanya dapat melihat kontrak miliknya sendiri.
- Progress checklist di order detail merefleksikan data `leasing_tasks` real-time.
- Cakupan MVP release berhenti saat kontrak mencapai status `active`.

## 16. Rencana Implementasi (Milestone)
1. Fondasi: setup Golang project, config, DB migration, auth middleware.
2. Fondasi arsitektur N-layer per domain (delivery/application/domain/infrastructure).
3. Master data dan modul account (RBAC lengkap).
4. Modul dealer + leasing product + simulasi.
5. Modul kontrak + task orchestration + dokumen.
6. Modul payment + inbox/dashboard + hardening + UAT.

## 17. Risiko dan Mitigasi
- Risiko: formula scoring belum baku.
  - Mitigasi: abstraksikan ke service interface agar bisa diganti rule engine.
- Risiko: proses status antar role tidak sinkron.
  - Mitigasi: central status-transition guard + integration test.
- Risiko: data dokumen besar dan lambat.
  - Mitigasi: gunakan object storage + signed URL.
- Risiko: boundary antar layer bocor (logic bisnis masuk handler/query langsung).
  - Mitigasi: enforce code review checklist N-layer + lint rule package dependency.

## 18. Open Questions (perlu keputusan bisnis)
- SLA detail tiap task (misal survei 1-4 hari) apakah jadi hard validation.

## 19. Catatan Teknis untuk Tim Golang
- Wajib gunakan N-layer architecture seperti pada bagian 12 untuk semua domain schema (`account`, `mst`, `dealer`, `leasing`, `finance`).
- Gunakan OpenAPI/Swagger sejak awal agar sinkron FE-BE.
- Terapkan transaksi DB untuk operasi lintas tabel kritikal:
  - create contract + create tasks,
  - record payment + update schedule + update contract status.
- Tambahkan test minimum:
  - unit test business rules status transition,
  - integration test endpoint kritikal approval dan payment.
