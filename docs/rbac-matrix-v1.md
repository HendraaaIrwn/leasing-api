# RBAC Matrix Draft v1

Dokumen ini mengunci mapping endpoint phase 0-7 ke permission untuk enforce authorization middleware.

| Endpoint | Method | Permission | Role utama |
|---|---|---|---|
| /auth/login | POST | Public | Semua |
| /auth/refresh | POST | Public | Semua |
| /auth/logout | POST | Authenticated | Semua |
| /auth/me | GET | Authenticated | Semua |
| /me/contracts | GET | view_contract | CUSTOMER |
| /users | POST | manage_user | SUPER_ADMIN, ADMIN_CABANG |
| /users/{id} | GET | manage_user | SUPER_ADMIN, ADMIN_CABANG |
| /users/{id} | PATCH | manage_user | SUPER_ADMIN, ADMIN_CABANG |
| /users/{id}/roles | POST | manage_user | SUPER_ADMIN, ADMIN_CABANG |
| /roles | GET | manage_user | SUPER_ADMIN, ADMIN_CABANG |
| /permissions | GET | manage_user | SUPER_ADMIN, ADMIN_CABANG |
| /roles/{id}/permissions | GET | manage_user | SUPER_ADMIN, ADMIN_CABANG |
| /roles/{id}/permissions | POST | manage_user | SUPER_ADMIN |
| /oauth/providers | GET | manage_oauth | SUPER_ADMIN |
| /oauth/providers | POST | manage_oauth | SUPER_ADMIN |
| /oauth/providers/{id} | PATCH | manage_oauth | SUPER_ADMIN |
| /oauth/link | POST | manage_oauth | SUPER_ADMIN |
| /masters/provinces | GET | Authenticated | Semua user login |
| /masters/kabupaten | GET | Authenticated | Semua user login |
| /masters/kecamatan | GET | Authenticated | Semua user login |
| /masters/kelurahan | GET | Authenticated | Semua user login |
| /masters/locations | POST | Authenticated | Semua user login |
| /masters/locations/{id} | GET | Authenticated | Semua user login |
| /masters/template-tasks | GET | Authenticated | Semua user login |
| /masters/template-tasks | POST | manage_user | SUPER_ADMIN, ADMIN_CABANG |
| /masters/template-tasks/{id}/attributes | GET | Authenticated | Semua user login |
| /masters/template-tasks/{id}/attributes | POST | manage_user | SUPER_ADMIN, ADMIN_CABANG |
| /files/presign | POST | Authenticated | Semua user login |
| /dealer/motor-types | GET | Authenticated | Semua user login |
| /dealer/motors | GET | Authenticated | Semua user login |
| /dealer/motors | POST | manage_user | SUPER_ADMIN, ADMIN_CABANG |
| /dealer/motors/{id} | GET | Authenticated | Semua user login |
| /dealer/motors/{id} | PATCH | manage_user | SUPER_ADMIN, ADMIN_CABANG |
| /dealer/motors/{id}/assets | POST | manage_user | SUPER_ADMIN, ADMIN_CABANG |
| /dealer/customers | POST | create_contract | SALES, ADMIN_CABANG, SUPER_ADMIN |
| /dealer/customers/{id} | GET | view_contract | SALES, SURVEYOR, FINANCE, COLLECTION, ADMIN_CABANG, SUPER_ADMIN, CUSTOMER (own scope) |
| /leasing/products | GET | Authenticated | Semua user login |
| /leasing/simulations | POST | create_contract | SALES, ADMIN_CABANG, SUPER_ADMIN |
| /leasing/contracts | POST | create_contract | SALES, ADMIN_CABANG, SUPER_ADMIN |
| /leasing/contracts/{id} | GET | view_contract | SALES, SURVEYOR, COLLECTION, FINANCE, ADMIN_CABANG, SUPER_ADMIN |
| /leasing/contracts/{id} | PATCH | view_contract | CUSTOMER, SALES, ADMIN_CABANG, SUPER_ADMIN (hanya saat `draft`) |
| /leasing/contracts/{id}/scoring | POST | view_contract | ADMIN_CABANG, SUPER_ADMIN (service guard) |
| /leasing/contracts/{id}/status | PATCH | view_contract | ADMIN_CABANG, SALES, FINANCE, SUPER_ADMIN (service guard transition) |
| /leasing/contracts/{id}/documents | POST | view_contract | SALES, SURVEYOR, FINANCE, ADMIN_CABANG, SUPER_ADMIN |
| /leasing/contracts/{id}/tasks | GET | view_contract | SALES, SURVEYOR, COLLECTION, FINANCE, ADMIN_CABANG, SUPER_ADMIN |
| /leasing/tasks/{task_id} | PATCH | view_contract | Role owner task, ADMIN_CABANG, SUPER_ADMIN (service guard) |
| /leasing/tasks/{task_id}/attributes | POST | view_contract | Role owner task, ADMIN_CABANG, SUPER_ADMIN (service guard) |
| /finance/contracts/{id}/schedules/generate | POST | record_payment | FINANCE, ADMIN_CABANG, SUPER_ADMIN |
| /finance/contracts/{id}/schedules | GET | view_payment | FINANCE, COLLECTION, ADMIN_CABANG, SUPER_ADMIN, CUSTOMER (own scope) |
| /finance/payments | POST | record_payment | FINANCE, COLLECTION, ADMIN_CABANG, SUPER_ADMIN |
| /finance/contracts/{id}/payments | GET | view_payment | FINANCE, COLLECTION, ADMIN_CABANG, SUPER_ADMIN, CUSTOMER (own scope) |
| /inbox/contracts | GET | view_contract | SALES, SURVEYOR, COLLECTION, FINANCE, ADMIN_CABANG, SUPER_ADMIN, CUSTOMER (own scope) |
| /inbox/contracts/{id}/progress | GET | view_contract | SALES, SURVEYOR, COLLECTION, FINANCE, ADMIN_CABANG, SUPER_ADMIN, CUSTOMER (own scope) |
| /dashboard/summary | GET | view_dashboard | SALES, SURVEYOR, COLLECTION, FINANCE, ADMIN_CABANG, SUPER_ADMIN, CUSTOMER (own scope) |
| /healthz | GET | Public | Semua |
| /readyz | GET | Public | Semua |
