# Test Report Phase 8

- Tanggal: 2026-02-17
- Scope: QA, hardening, release readiness (fase 8)

## 1. Ringkasan
Fase 8 menutup quality gate dengan:
- integration test HTTP untuk endpoint kritikal,
- contract-response test (envelope + status + header trace),
- performance smoke test p95,
- security hardening test (authz + brute-force lock),
- race test di CI.

## 2. Test Suite Baru/Update

### 2.1 Integration/Contract/Perf
- `/Users/hendra/Documents/learnGo/honda-api-v1/cmd/api/testserver_test.go`
- `/Users/hendra/Documents/learnGo/honda-api-v1/cmd/api/integration_test.go`
- `/Users/hendra/Documents/learnGo/honda-api-v1/cmd/api/perf_smoke_test.go`

### 2.2 Security
- `/Users/hendra/Documents/learnGo/honda-api-v1/internal/account/application/service_test.go`
  - tambah test lock account setelah 5 gagal login.
- `/Users/hendra/Documents/learnGo/honda-api-v1/internal/platform/middleware/authz_test.go`
  - tambah test unauthorized/public bypass/allow with permission.

## 3. Hasil Eksekusi Lokal
Perintah:

```bash
cd /Users/hendra/Documents/learnGo/honda-api-v1
go test ./...
go test -race ./...
go vet ./...
```

Status:
- `go test ./...` -> PASS
- `go test -race ./...` -> PASS
- `go vet ./...` -> PASS

OpenAPI syntax check:

```bash
ruby -e "require 'yaml'; YAML.load_file('docs/openapi-leasing-v1.yaml'); puts 'openapi parse: OK'"
```

Status:
- `openapi parse: OK`

## 4. Catatan
- Performance smoke menggunakan threshold PRD (`GET <= 300 ms`, `POST/PATCH <= 700 ms`) pada server in-memory.
- Audit sink external tetap dalam mode stub sesuai keputusan MVP sebelumnya.

## 5. Snapshot Perf Smoke (lokal)
Hasil run:

```bash
go test ./cmd/api -run TestAPI_PerformanceSmoke -v
```

P95:
- `GET /dealer/motors` = `107.041µs`
- `GET /inbox/contracts` = `22.042µs`
- `POST /leasing/contracts` = `32.583µs`
- `POST /finance/payments` = `360.791µs`
