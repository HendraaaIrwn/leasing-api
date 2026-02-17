# Release Checklist MVP

Checklist release ini mengacu ke PRD + PLAN dan status implementasi fase 0-8.

## 1. Scope & Business Gate
- [ ] Scope MVP tetap tanpa `branch_id`.
- [ ] OTP tetap ditunda.
- [ ] Flow release berhenti di kontrak status `active`.
- [ ] `bunga_flat` diterapkan sebagai flat per tahun.
- [ ] Payment allocation `oldest due first`.

## 2. API & Contract Gate
- [ ] Endpoint OpenAPI sinkron dengan implementasi runtime.
- [ ] Endpoint secured mendeklarasikan `401` + `403`.
- [ ] Header `X-Request-ID` tersedia pada success/error response.
- [ ] Endpoint kritikal mewajibkan `Idempotency-Key`.
- [ ] OpenAPI parse valid:

```bash
ruby -e "require 'yaml'; YAML.load_file('docs/openapi-leasing-v1.yaml')"
```

## 3. Security Gate
- [ ] Login lock policy tervalidasi (5 gagal -> locked).
- [ ] Unauthorized request menghasilkan `401`.
- [ ] Forbidden request menghasilkan `403`.
- [ ] RBAC matrix final terbarui (`docs/rbac-matrix-v1.md`).

## 4. Test Gate
- [ ] Unit test lulus.
- [ ] Integration test endpoint kritikal lulus:
  - create contract
  - approve/activate contract
  - generate schedule
  - record payment
- [ ] Performance smoke lulus terhadap target PRD:
  - p95 GET <= 300 ms
  - p95 POST/PATCH <= 700 ms
- [ ] Race test lulus (`go test -race ./...`).
- [ ] Vet lulus (`go vet ./...`).

## 5. Operasional Gate
- [ ] Runbook tersedia (`docs/runbook-mvp.md`).
- [ ] Dokumen test report tersedia (`docs/test-report-phase8.md`).
- [ ] CI menjalankan format, vet, test, race test.
- [ ] Health endpoint `healthz/readyz` lolos.

## 6. Final Sign-off
- [ ] Tidak ada bug severity `critical/high` open.
- [ ] UAT role utama lulus:
  - SALES
  - ADMIN_CABANG
  - FINANCE
  - CUSTOMER
- [ ] Approval release dari owner produk.
