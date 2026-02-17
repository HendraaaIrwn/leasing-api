# Runbook Operasional MVP

Dokumen ini menjadi panduan menjalankan, memverifikasi, dan troubleshooting API Leasing Motor MVP (fase 0-8).

## 1. Prasyarat
- Go `1.22+`
- Port aplikasi default tersedia di `:8080`
- Akses source code di `/Users/hendra/Documents/learnGo/honda-api-v1`

## 2. Konfigurasi Environment
Variabel yang dipakai runtime:
- `APP_ADDRESS` (default `:8080`)
- `APP_API_PREFIX` (default `/api/v1`)
- `APP_JWT_SECRET` (default `dev-secret-change-me`)
- `APP_ACCESS_TOKEN_MINUTES` (default `15`)
- `APP_REFRESH_TOKEN_MINUTES` (default `10080`)
- `APP_ENV` (default `development`)
- `APP_DEFAULT_REQUEST_ID` (default `req-local`)
- `APP_READ_TIMEOUT_SECONDS` (default `10`)

Contoh:

```bash
export APP_ADDRESS=":8080"
export APP_API_PREFIX="/api/v1"
export APP_JWT_SECRET="replace-in-prod"
```

## 3. Menjalankan Service

```bash
cd /Users/hendra/Documents/learnGo/honda-api-v1
go run ./cmd/api
```

Health checks:

```bash
curl -i http://localhost:8080/api/v1/healthz
curl -i http://localhost:8080/api/v1/readyz
```

## 4. Smoke Verification (Manual)
1. Login SALES:

```bash
curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"identifier":"+6281788990011","pin":"112233","login_method":"pin"}'
```

2. Create contract (wajib `Idempotency-Key`).
3. Approve contract dengan role `ADMIN_CABANG`.
4. Activate contract dengan role `FINANCE`.
5. Generate schedule.
6. Record payment.
7. Verifikasi schedule pertama berubah ke `paid`.

Catatan:
- Semua response harus mengembalikan header `X-Request-ID`.
- Error auth harus konsisten: `401` untuk unauthorized, `403` untuk forbidden.

## 5. Quality Gate Wajib Sebelum Release

```bash
cd /Users/hendra/Documents/learnGo/honda-api-v1
gofmt -w $(rg --files -g '*.go')
go test ./...
go test -race ./...
go vet ./...
ruby -e "require 'yaml'; YAML.load_file('docs/openapi-leasing-v1.yaml'); puts 'openapi parse: OK'"
```

## 6. Troubleshooting Cepat
- Gejala: `401 missing bearer token`
  - Cek header `Authorization: Bearer <token>`.
- Gejala: `403 insufficient permission`
  - Cek permission route di `/Users/hendra/Documents/learnGo/honda-api-v1/docs/rbac-matrix-v1.md`.
- Gejala: `VALIDATION_ERROR Idempotency-Key wajib diisi`
  - Tambahkan header `Idempotency-Key` pada endpoint kritikal.
- Gejala: `423 USER_LOCKED`
  - User terkunci setelah 5 gagal login, tunggu masa lock berakhir.
- Gejala: OpenAPI parse gagal
  - Validasi syntax YAML dan referensi schema di `docs/openapi-leasing-v1.yaml`.
