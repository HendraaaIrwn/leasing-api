# PLAN.md
## Delivery Plan Implementasi REST API Leasing Motor (N-Layer)

- Tanggal: 2026-02-17
- Dokumen acuan:
  - `/Users/hendra/Documents/learnGo/honda-api-v1/docs/PRD-Leasing-Motor-REST-API.md`
  - `/Users/hendra/Documents/learnGo/honda-api-v1/docs/openapi-leasing-v1.yaml`
- Scope plan: Backend API (Golang) + DB + quality gate + release plan.
- Arsitektur wajib: N-layer (`delivery`, `application`, `domain`, `infrastructure`).

## 0. Keputusan Final Scope (Locked)
- Tidak ada `branch_id` pada MVP.
- OTP ditunda (post-MVP).
- Upload file pakai backend presigned endpoint.
- Auto scoring MVP menggunakan stub service.
- Istilah status distandardkan ke `cancelled`.
- Nilai finansial kontrak wajib dihitung server.
- Allocation payment: `oldest due first`.
- `Idempotency-Key` wajib pada endpoint kritikal.
- Customer contract access via endpoint `/me/contracts`.
- Audit event dikirim ke external log sink.
- Definition release MVP berhenti saat kontrak mencapai `active`.

## 1. Ringkasan Eksekutif
Plan ini menurunkan PRD dan API contract menjadi langkah eksekusi terstruktur dari fase foundation hingga production readiness. Fokus utama:
1. Menjaga konsistensi alur bisnis leasing end-to-end.
2. Menegakkan boundary N-layer per domain (`account`, `mst`, `dealer`, `leasing`, `finance`).
3. Mencapai target MVP: kontrak dapat diproses dari request hingga `active` dengan observability, security, dan test coverage yang layak.

## 2. Hasil Analisa PRD vs OpenAPI

### 2.1 Coverage yang sudah baik
- Endpoint high-level pada PRD section 9 sudah tercermin di OpenAPI.
- OpenAPI tervalidasi (YAML parse OK, ref internal valid).
- Enum status penting sudah didefinisikan (`contract`, `task`, `schedule`, `motor`, `role`).
- Security scheme JWT (`bearerAuth`) sudah ada di global contract.

### 2.1.1 Baseline kuantitatif hasil scan OpenAPI
- Total path: `46`
- Total operation (GET/POST/PATCH): `54`
- Total schema komponen: `116`
- Broken `$ref`: `0`
- Operation secured tanpa deklarasi `401` eksplisit: `49` (perlu standardisasi kontrak)

### 2.2 Gap dan perbaikan prioritas (P0/P1)
1. `P0` - Konsistensi unauthorized/forbidden response:
   - Banyak endpoint secured belum eksplisit mendeklarasikan `401`/`403`.
2. `P0` - Permission matrix belum terikat ke endpoint contract:
   - PRD menekankan RBAC ketat, tapi belum ada mapping endpoint -> role/permission sebagai source of truth delivery.
3. `P0` - State transition matrix belum dituangkan sebagai policy yang testable:
   - termasuk rule edit pengajuan hanya saat `draft`.
4. `P1` - Belum ada endpoint list untuk beberapa entitas operasional:
   - `users` list, `customers` list, `contracts` list (selain inbox) berpotensi dibutuhkan admin/ops.
5. `P1` - OpenAPI belum memasukkan audit/trace metadata di response/header:
   - penting untuk requirement observability/audit PRD.
6. `P1` - Keputusan bisnis tersisa:
   - SLA hard vs soft untuk task survei/home visit.

### 2.2.1 Gap yang sudah ditutup
- Endpoint `template-tasks` dan `template-task-attributes` sudah masuk kontrak.
- Endpoint `POST /files/presign` sudah masuk kontrak.
- Endpoint `GET /me/contracts` sudah masuk kontrak.
- Endpoint scoring stub dan edit pengajuan status `draft` sudah masuk kontrak.
- `Idempotency-Key` sudah ditambahkan untuk endpoint kritikal.
- Server-side calculation sudah dipaksa di kontrak `create contract`.

### 2.3 Implikasi terhadap delivery
- Tanpa menutup gap P0, implementasi bisa berjalan tetapi rawan mismatch bisnis, celah authorization, dan rework dokumentasi API.
- Gap P1 masih bisa ditangani iteratif, tapi harus masuk backlog sprint awal agar tidak mengganggu UAT.

## 3. Prinsip Implementasi

### 3.1 Prinsip arsitektur
- Gunakan N-layer per domain module.
- Larangan: query DB langsung dari handler, dan import framework/web layer ke domain.
- Use case menjadi satu-satunya orchestration point untuk transaction boundary.

### 3.2 Prinsip kontrak API
- Contract-first: perubahan endpoint wajib update OpenAPI dulu, lalu implementasi.
- Semua endpoint secured harus punya respons `401` dan `403`.
- Gunakan response envelope konsisten (`success`, `message`, `data`, `meta`).

### 3.3 Prinsip kualitas
- Test pyramid: unit (domain/application) > integration (repository/http) > E2E smoke.
- Endpoint kritikal harus punya integration test sebelum merge:
  - create contract,
  - approve/reject contract,
  - generate schedule,
  - record payment.

## 4. Scope Delivery MVP (Final)

### 4.1 In-Scope delivery
- Semua endpoint di OpenAPI saat ini.
- Perbaikan gap P0 dan P1 yang sudah teridentifikasi.
- Integrasi DB PostgreSQL sesuai schema SQL yang ada.
- Auth JWT, RBAC middleware, audit log, observability dasar.

### 4.2 Out-of-Scope delivery MVP
- Integrasi SLIK production realtime.
- Payment gateway callback komersial full.
- OCR/fraud detection lanjutan.

## 5. Rencana Workstream

### WS-1: Platform & Foundation (P0)
Output:
- Struktur project N-layer siap pakai.
- Config management, bootstrap app, logger, correlation ID middleware.
- DB connection, migration runner, health endpoints.

Task inti:
- Setup struktur folder domain-per-layer.
- Implement standard error model & response writer.
- Implement middleware auth, authz, request-id, panic recovery.

### WS-2: Security & RBAC (P0)
Output:
- Login/refresh/logout/me stabil.
- Role-permission enforcement per endpoint.

Task inti:
- Implement login via `identifier + (password|pin)`.
- Implement account locking (`failed_attempts`, `locked_until`).
- Buat permission map endpoint-level dan test unauthorized/forbidden.
- Endpoint `/me/contracts` untuk row-level authorization customer.

### WS-3: Master Data (P0)
Output:
- Endpoint wilayah + lokasi.
- Endpoint template task dan template task attributes (tambahan gap P0).
- Presigned upload endpoint untuk dokumen.

Task inti:
- Implement read hierarchy wilayah.
- Implement create/get location.
- Tambahkan endpoint:
  - `GET /masters/template-tasks`
  - `POST /masters/template-tasks`
  - `GET /masters/template-tasks/{id}/attributes`
  - `POST /masters/template-tasks/{id}/attributes`
- Tambahkan endpoint `POST /files/presign`.
- Update OpenAPI sesuai endpoint tambahan.

### WS-4: Dealer & Product (P0)
Output:
- Customer, motor type, motor, motor assets, leasing products, simulation.

Task inti:
- Implement motor list filter + pagination.
- Implement customer create/detail (dan optional list endpoint untuk admin).
- Implement simulasi kredit dengan validasi range DP produk.

### WS-5: Leasing Orchestration (P0)
Output:
- Kontrak leasing dan task orchestration end-to-end.

Task inti:
- Create contract + auto bootstrap tasks dari template via transaction.
- Contract detail + status transition guard (matrix terkunci).
- Integrasi stub scoring service pada tahap pre-approval.
- Seluruh nilai finansial dihitung server-side.
- Fitur edit pengajuan saat status `draft`.
- Upload metadata dokumen kontrak.
- Task update + attribute checklist.

### WS-6: Finance & Collection (P0)
Output:
- Generate schedule + record payment + history.

Task inti:
- Schedule generation sesuai tenor.
- Payment posting dengan update schedule dan status kontrak.
- Allocation engine: `oldest due first`.

### WS-7: Inbox, Dashboard, Reporting (P1)
Output:
- Inbox tab status, progress detail, dashboard summary per role.

Task inti:
- Query agregasi inbox per `tab` + `role`.
- Progress endpoint dengan join contract/customer/motor/task.
- Dashboard metrics minimal sesuai PRD.
- Scheduler overdue/reminder ditempatkan di fase pasca-MVP.

### WS-8: QA, Hardening, Release (P0)
Output:
- Stabilitas, observability, runbook, release readiness.

Task inti:
- Contract test, integration test, performance smoke.
- Security test (authz bypass, brute-force basic).
- Final UAT fix + release checklist.

## 6. Rencana Sprint (8 Sprint, masing-masing 1 minggu)

### Sprint 0 - Inception & Baseline
- Finalisasi keputusan bisnis tersisa (SLA hard/soft untuk task survei).
- Setup repo, CI, lint/test pipeline, migration baseline.
- Freeze v1 scope endpoint + RBAC matrix draft.

### Sprint 1 - Foundation N-layer
- Implement skeleton domain modules.
- Implement middleware inti + error handling standar.
- Implement auth token plumbing.

### Sprint 2 - Account, RBAC, OAuth
- Selesaikan endpoint Auth + Users + RBAC + OAuth.
- Tambahkan 401/403 responses di semua secured paths pada OpenAPI.
- Implement endpoint permission guard per route.

### Sprint 3 - Master Data
- Implement wilayah/lokasi.
- Tambah dan implement endpoint master template tasks/attributes.
- Seed data dan validasi dependency role pada template tasks.

### Sprint 4 - Dealer & Simulation
- Implement dealer motors/assets/customers + leasing products + simulation.
- Tambah list endpoint untuk customer (jika disetujui scope).
- Performance tuning untuk listing/filtering.

### Sprint 5 - Contract & Task Workflow
- Implement create contract + auto task instantiation.
- Implement status transition contract dan task update.
- Integrasi stub scoring service.
- Pastikan perhitungan finansial full server-side.
- Implement contract documents.

### Sprint 6 - Payment & Collection
- Implement generate schedule + payment posting.
- Implement allocation rule `oldest due first`.
- Integration test untuk flow keuangan.

### Sprint 7 - Inbox, Dashboard, UAT
- Implement inbox/progress/dashboard.
- UAT skenario end-to-end per role.
- Bugfix final + hardening + release candidate.
- Overdue scheduler masuk backlog fase berikutnya (bukan release blocker MVP).

## 7. Backlog Prioritas

### 7.1 Prioritas P0 (harus selesai sebelum MVP release)
- [ ] N-layer skeleton + dependency rule enforcement.
- [ ] Auth + RBAC enforcement end-to-end.
- [ ] Endpoint master template task (gap closure).
- [ ] Contract lifecycle core (create/status/detail/tasks/documents).
- [ ] Endpoint edit pengajuan kontrak saat status `draft`.
- [ ] Finance core (schedule generate + payment).
- [ ] Nilai finansial kontrak wajib dihitung server.
- [ ] Allocation payment rule `oldest due first`.
- [ ] Idempotency key untuk create contract/generate schedule/record payment.
- [ ] 401/403 konsisten di semua endpoint secured.
- [ ] Audit log event kritikal.
- [ ] Endpoint `/me/contracts`.

### 7.2 Prioritas P1 (sebelum scale-up)
- [ ] User/customer/contract list endpoint untuk operasional admin.
- [ ] Export/report endpoint lanjutan.
- [ ] Background reminder notifikasi jatuh tempo.

### 7.3 Prioritas P2 (post-MVP)
- [ ] Integrasi eksternal SLIK sandbox.
- [ ] Payment gateway callback otomatis.
- [ ] Fraud scoring/OCR.

## 8. Rencana Perubahan OpenAPI (Immediate)

### 8.1 Patch wajib (P0)
1. Tambah `401` dan `403` response untuk endpoint secured.
2. Tambah extension dokumentasi permission per endpoint (contoh `x-permissions`).
3. Tambah header `X-Request-ID` di response untuk traceability.

### 8.2 Patch penting (P1)
1. Tambah endpoint list operational (`/users`, `/dealer/customers`, `/leasing/contracts`).
2. Tambah contoh payload (`examples`) untuk endpoint kritikal.

### 8.3 Patch yang sudah selesai
1. Endpoint `template-tasks` dan `template-task-attributes`.
2. Endpoint `POST /files/presign`.
3. Endpoint `GET /me/contracts`.
4. Endpoint `PATCH /leasing/contracts/{id}` (edit pengajuan status `draft`).
5. Endpoint `POST /leasing/contracts/{id}/scoring` (stub).
6. Header `Idempotency-Key` untuk endpoint kritikal.
7. Standardisasi enum `cancelled`.

## 9. Desain Data & Migration Plan

### 9.1 Strategy 
- Konversi SQL existing menjadi migration file versioned (`up/down`).
- Satu migration baseline untuk schema + table + index.
- Seed data dipisah dari schema migration (env-aware).

### 9.2 Guardrail
- Tidak mengubah struktur inti tanpa migration terpisah.
- Semua perubahan enum/status harus update serentak:
  - DB constraints,
  - domain constants,
  - OpenAPI enums,
  - test cases.

## 10. Testing Strategy

### 10.1 Unit test (Domain/Application)
- Formula simulasi kredit.
- Validasi DP range.
- Status transition contract/task.
- Payment allocation ke schedule.
- Server-side financial calculation (ignore/override client values).

### 10.2 Integration test
- Auth login/refresh/me.
- Create contract -> tasks generated.
- Record payment -> update schedule + contract status.
- RBAC deny/allow per role.

### 10.3 Contract test
- Validate response shape terhadap OpenAPI.
- Regression check endpoint status code.

### 10.4 Performance smoke
- GET list motors, contracts, inbox (p95 target PRD).
- POST create contract dan record payment (p95 target PRD).

## 11. Security, Audit, Observability

### 11.1 Security controls
- Hash password/PIN (`argon2id`/`bcrypt`).
- Rate limit login + lock account policy.
- Encrypt secret config (oauth `client_secret`).
- Permission middleware wajib di semua endpoint secured.

### 11.2 Audit controls
- Audit event minimum:
  - login success/fail,
  - assign role,
  - contract status changed,
  - payment recorded.
- Simpan actor, timestamp, before/after state (untuk status changes).
- Forward event audit ke external log sink.

### 11.3 Observability controls
- `X-Request-ID` propagation.
- Structured logs + error stack trace.
- Metrics: request rate, latency p95, error ratio, DB slow query.

## 12. Dependency dan Keputusan Bisnis yang Harus Dikunci

### 12.1 Keputusan wajib (minggu awal)
1. SLA hard vs soft untuk task survei/home visit.

### 12.2 Dependency eksternal
- Infrastruktur PostgreSQL dan object storage tersedia.
- Kredensial OAuth sandbox tersedia untuk test.
- Tim mobile siap consume contract versi yang difreeze.

## 13. Risk Register

| Risiko | Dampak | Probabilitas | Mitigasi |
|---|---|---|---|
| Rule edit pengajuan tidak terjaga di status non-draft | Inkonsistensi approval workflow | Medium | Guard status transition + integration test |
| RBAC tidak konsisten antar endpoint | Data exposure | Medium | Endpoint-permission matrix + test authz otomatis |
| Boundary N-layer bocor | Technical debt cepat | Medium | Code review checklist + lint dependency |
| Query list lambat (inbox/dashboard) | KPI p95 gagal | Medium | Index tuning + profiling query dari awal |
| Revisi kontrak API terlambat | FE-BE mismatch | Medium | Contract-first policy + changelog versioning |

## 14. Definition of Done (DoD)
Satu modul dianggap selesai jika:
1. Endpoint implemented sesuai OpenAPI.
2. Unit + integration tests lulus.
3. RBAC guard dan error code konsisten.
4. Logging + metrics minimum tersedia.
5. Dokumentasi endpoint/examples update.
6. UAT scenario modul lulus tanpa blocker.

## 15. Release Gate
MVP release hanya dilakukan jika semua terpenuhi:
- Semua item P0 selesai.
- Tidak ada bug severity `critical/high` open.
- Flow E2E per role lulus:
  - SALES create request,
  - SURVEYOR update survey task,
  - ADMIN_CABANG approve,
  - FINANCE generate schedule + payment,
  - CUSTOMER view own contract.
- Kontrak dapat diproses sampai status `active`.
- KPI performa minimum sesuai PRD tercapai pada smoke test.

## 16. Deliverables Akhir
1. Source code backend N-layer siap deploy.
2. OpenAPI final v1 tersinkron dengan implementasi.
3. Migration + seed scripts terversioning.
4. Test report (unit/integration/contract/perf smoke).
5. Runbook operasional + troubleshooting singkat.

## 17. Next Immediate Actions (48 jam)
1. Finalisasi keputusan bisnis tersisa (section 12.1: SLA task survei).
2. Patch OpenAPI P0 (section 8.1) dan freeze versi `v1.1-draft`.
3. Setup skeleton codebase N-layer + CI checks.
4. Mulai implementasi Sprint 1 (`Auth baseline`, `RBAC middleware`, `error contract`).

## 18. Status Eksekusi Fase 0-8 (Updated 2026-02-17)

### 18.1 Fase 0 - Inception & Baseline
- [x] Keputusan scope MVP dikunci dan dimasukkan ke PRD/PLAN.
- [x] Setup struktur repo backend Go + N-layer skeleton awal.
- [x] CI pipeline dasar dibuat (`gofmt`, `go vet`, `go test`).
- [x] Baseline migration dibuat dari SQL sumber (`migrations/0001_baseline.up.sql`, `migrations/0001_baseline.down.sql`).
- [x] RBAC matrix draft endpoint fase 0-2 dibuat (`docs/rbac-matrix-v1.md`).

### 18.2 Fase 1 - Foundation N-layer
- [x] Struktur layer `delivery/application/domain/infrastructure` terpasang untuk domain `account`.
- [x] Middleware inti tersedia: `request-id`, `recovery`, `authz`.
- [x] Response envelope dan error contract dasar tersedia.
- [x] Token service access/refresh dan config bootstrap aplikasi tersedia.
- [x] Health endpoint siap (`/healthz`, `/readyz`).

### 18.3 Fase 2 - Account, RBAC, OAuth
- [x] Endpoint Auth selesai: `login`, `refresh`, `logout`, `me`.
- [x] Endpoint user & RBAC selesai: `users`, `user roles`, `roles`, `permissions`, `role permissions`.
- [x] Endpoint OAuth selesai: `providers list/create/update`, `oauth link`.
- [x] Endpoint customer self-access selesai: `GET /me/contracts`.
- [x] Guard permission per route aktif via middleware.
- [x] OpenAPI fase 2 dipatch dengan `x-permissions` + `401/403` eksplisit pada endpoint secured fase 2 dan dibekukan di versi `1.1.0-draft`.
- [x] Header trace `X-Request-ID` didokumentasikan pada response phase 2 (success + reusable error responses) di OpenAPI.
- [x] Server runtime disinkronkan ke base path OpenAPI (`APP_API_PREFIX`, default `/api/v1`).
- [x] Verifikasi kualitas lulus: `go test ./...` dan `go vet ./...`.

### 18.4 Fase 3 - Master Data
- [x] Modul `master` N-layer selesai (`domain`, `application`, `infrastructure/memory`, `delivery/http`).
- [x] Endpoint wilayah selesai: `GET /masters/provinces`, `GET /masters/kabupaten`, `GET /masters/kecamatan`, `GET /masters/kelurahan`.
- [x] Endpoint lokasi selesai: `POST /masters/locations`, `GET /masters/locations/{id}`.
- [x] Endpoint template task selesai: `GET /masters/template-tasks`, `POST /masters/template-tasks`.
- [x] Endpoint template task attribute selesai: `GET /masters/template-tasks/{id}/attributes`, `POST /masters/template-tasks/{id}/attributes`.
- [x] Modul `storage` fase MVP stub selesai untuk endpoint `POST /files/presign`.
- [x] RBAC fase 3 diterapkan:
  - endpoint write template task/attribute memakai `manage_user`
  - endpoint master read/location/presign minimal `authenticated`.
- [x] OpenAPI fase 3 disinkronkan (`x-permissions`, `401/403`, `X-Request-ID` header pada success response).
- [x] RBAC matrix diperbarui untuk endpoint fase 3.
- [x] Verifikasi kualitas lulus: `go test ./...`, `go vet ./...`, dan YAML parse OpenAPI.

### 18.5 Fase 4 - Dealer & Simulation
- [x] Modul `dealer` N-layer selesai (`domain`, `application`, `infrastructure/memory`, `delivery/http`).
- [x] Endpoint dealer selesai:
  - `GET /dealer/motor-types`
  - `GET /dealer/motors` (filter + pagination)
  - `POST /dealer/motors`
  - `GET /dealer/motors/{id}` (detail + assets)
  - `PATCH /dealer/motors/{id}`
  - `POST /dealer/motors/{id}/assets`
  - `POST /dealer/customers`
  - `GET /dealer/customers/{id}`
- [x] Modul `leasing` fase 4 selesai untuk:
  - `GET /leasing/products`
  - `POST /leasing/simulations`
- [x] Rule simulasi diterapkan:
  - validasi DP range (`dp_persen_min` s.d `dp_persen_max`)
  - `bunga_flat` dihitung sebagai flat per tahun
  - tenor default dari produk + dukung `tenor_override` (12-60)
- [x] OpenAPI fase 4 disinkronkan (`x-permissions`, `401/403`, `X-Request-ID` success header, dan `404` pada simulation).
- [x] RBAC matrix diperbarui untuk endpoint fase 4.
- [x] Verifikasi kualitas lulus: `go test ./...`, `go vet ./...`, dan YAML parse OpenAPI.

### 18.6 Fase 5 - Contract & Task Workflow
- [x] Modul `leasing` diperluas untuk workflow kontrak end-to-end:
  - `POST /leasing/contracts`
  - `GET /leasing/contracts/{id}`
  - `PATCH /leasing/contracts/{id}`
  - `POST /leasing/contracts/{id}/scoring`
  - `PATCH /leasing/contracts/{id}/status`
  - `POST /leasing/contracts/{id}/documents`
  - `GET /leasing/contracts/{id}/tasks`
  - `PATCH /leasing/tasks/{task_id}`
  - `POST /leasing/tasks/{task_id}/attributes`
- [x] Rule fase 5 diterapkan di application layer:
  - create contract pakai `Idempotency-Key`
  - nilai finansial selalu dihitung server-side
  - `bunga_flat` dihitung sebagai flat per tahun
  - edit pengajuan hanya saat status `draft`
  - guard transisi status kontrak sesuai lock matrix MVP
  - scoring stub service aktif untuk pre-approval MVP
- [x] Bootstrap task kontrak dari template task master di in-memory store saat create contract.
- [x] Metadata dokumen kontrak dan checklist task tersimpan di repository in-memory.
- [x] OpenAPI fase 5 disinkronkan (`x-permissions`, `401/403`, `X-Request-ID` success header).
- [x] RBAC matrix diperbarui untuk endpoint fase 5.
- [x] Test service leasing fase 5 ditambahkan (idempotency, draft edit rule, transition guard, task owner rule).

### 18.7 Fase 6 - Payment & Collection
- [x] Modul `finance` N-layer ditambahkan (`domain`, `application`, `delivery/http`).
- [x] Endpoint finance selesai:
  - `POST /finance/contracts/{id}/schedules/generate`
  - `GET /finance/contracts/{id}/schedules`
  - `POST /finance/payments`
  - `GET /finance/contracts/{id}/payments`
- [x] Rule fase 6 diterapkan:
  - generate schedule berdasar data kontrak (`tenor`, `pokok`, `margin`) dengan fallback tanggal mulai cicilan
  - `Idempotency-Key` untuk generate schedule dan record payment
  - payment allocation `oldest due first`
  - update status schedule `unpaid`/`partial`/`paid` setelah alokasi
- [x] Adapter in-memory diperluas untuk persistence payment schedule, payment, allocation, dan idempotency key.
- [x] OpenAPI fase 6 disinkronkan (`x-permissions`, `401/403`, `X-Request-ID` success header).
- [x] RBAC matrix diperbarui untuk endpoint fase 6.
- [x] Test service finance ditambahkan (schedule idempotency dan allocation oldest-due-first).

### 18.8 Fase 7 - Inbox & Dashboard
- [x] Modul `inbox` N-layer dilengkapi (`domain`, `application`, `delivery/http`) untuk endpoint:
  - `GET /inbox/contracts`
  - `GET /inbox/contracts/{id}/progress`
- [x] Modul `dashboard` N-layer ditambahkan (`domain`, `application`, `delivery/http`) untuk endpoint:
  - `GET /dashboard/summary`
- [x] Adapter in-memory diperluas untuk query agregasi inbox dan dashboard.
- [x] Rule fase 7 diterapkan:
  - filter inbox berbasis `tab` + `role`,
  - progress detail join contract/customer/motor/product/tasks,
  - summary dashboard menghitung `total_contracts`, `active_contracts`, `overdue_contracts`, `pending_tasks`, `due_today`, `total_collection_today`,
  - customer scope isolation tetap dijaga.
- [x] Wiring endpoint fase 7 aktif di bootstrap API (`cmd/api/main.go`).
- [x] OpenAPI fase 7 disinkronkan (`x-permissions`, `401/403`, `X-Request-ID` success header).
- [x] RBAC matrix diperbarui untuk endpoint fase 7.
- [x] Test service fase 7 ditambahkan untuk inbox dan dashboard.

### 18.9 Fase 8 - QA, Hardening, Release
- [x] Integration test HTTP endpoint kritikal ditambahkan:
  - create contract,
  - approve/activate contract,
  - generate schedule,
  - record payment.
- [x] Contract-response test ditambahkan untuk validasi envelope, status code, dan `X-Request-ID`.
- [x] Performance smoke test ditambahkan untuk endpoint target PRD (p95 GET/POST).
- [x] Security hardening test ditambahkan:
  - brute-force login lock (`5 failed attempts -> locked`),
  - authz unauthorized/forbidden/public-bypass/allow coverage.
- [x] CI hardening: `go test -race ./...` ditambahkan.
- [x] Artefak release readiness ditambahkan:
  - runbook operasional (`docs/runbook-mvp.md`)
  - release checklist (`docs/release-checklist-mvp.md`)
  - test report fase 8 (`docs/test-report-phase8.md`)
