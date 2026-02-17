#!/usr/bin/env bash

set -u -o pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"

BASE_URL="${BASE_URL:-http://localhost:8080/api/v1}"
BASE_URL="${BASE_URL%/}"
if [[ -z "${BASE_URL}" ]]; then
  BASE_URL="http://localhost:8080/api/v1"
fi
LOG_FILE="${LOG_FILE:-${ROOT_DIR}/api-test.log}"
CURL_TIMEOUT="${CURL_TIMEOUT:-30}"

PASS_COUNT=0
FAIL_COUNT=0
MISSING_COUNT=0
LAST_STATUS=""
LAST_BODY=""
LAST_HEADERS=""
FAIL_OPS=()

COVERAGE_FILE="$(mktemp)"
trap 'rm -f "${COVERAGE_FILE}"' EXIT

EXPECTED_OPS=(
  "GET /auth/me"
  "GET /dashboard/summary"
  "GET /dealer/customers/{id}"
  "GET /dealer/motor-types"
  "GET /dealer/motors"
  "GET /dealer/motors/{id}"
  "GET /finance/contracts/{id}/payments"
  "GET /finance/contracts/{id}/schedules"
  "GET /inbox/contracts"
  "GET /inbox/contracts/{id}/progress"
  "GET /leasing/contracts/{id}"
  "GET /leasing/contracts/{id}/tasks"
  "GET /leasing/products"
  "GET /masters/kabupaten"
  "GET /masters/kecamatan"
  "GET /masters/kelurahan"
  "GET /masters/locations/{id}"
  "GET /masters/provinces"
  "GET /masters/template-tasks"
  "GET /masters/template-tasks/{id}/attributes"
  "GET /me/contracts"
  "GET /oauth/providers"
  "GET /permissions"
  "GET /roles"
  "GET /roles/{id}/permissions"
  "GET /users/{id}"
  "PATCH /dealer/motors/{id}"
  "PATCH /leasing/contracts/{id}"
  "PATCH /leasing/contracts/{id}/status"
  "PATCH /leasing/tasks/{task_id}"
  "PATCH /oauth/providers/{id}"
  "PATCH /users/{id}"
  "POST /auth/login"
  "POST /auth/logout"
  "POST /auth/refresh"
  "POST /dealer/customers"
  "POST /dealer/motors"
  "POST /dealer/motors/{id}/assets"
  "POST /files/presign"
  "POST /finance/contracts/{id}/schedules/generate"
  "POST /finance/payments"
  "POST /leasing/contracts"
  "POST /leasing/contracts/{id}/documents"
  "POST /leasing/contracts/{id}/scoring"
  "POST /leasing/simulations"
  "POST /leasing/tasks/{task_id}/attributes"
  "POST /masters/locations"
  "POST /masters/template-tasks"
  "POST /masters/template-tasks/{id}/attributes"
  "POST /oauth/link"
  "POST /oauth/providers"
  "POST /roles/{id}/permissions"
  "POST /users"
  "POST /users/{id}/roles"
)

require_cmd() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "Missing dependency: $1" >&2
    exit 1
  fi
}

log_line() {
  echo "$1" | tee -a "${LOG_FILE}"
}

mark_covered() {
  echo "$1" >> "${COVERAGE_FILE}"
}

json_extract() {
  local expr="$1"
  echo "${LAST_BODY}" | jq -er "${expr}" 2>/dev/null || return 1
}

first_non_empty() {
  for value in "$@"; do
    if [[ -n "${value}" && "${value}" != "null" ]]; then
      echo "${value}"
      return 0
    fi
  done
  echo ""
}

idempotency_key() {
  local suffix="$1"
  echo "idem-${RUN_ID}-${suffix}-${RANDOM}"
}

api_call() {
  local op="$1"
  local method="$2"
  local path="$3"
  local expected_regex="$4"
  local token="$5"
  local body="${6:-}"
  shift 6 || true

  mark_covered "${op}"

  local url="${BASE_URL}${path}"
  local body_file headers_file
  body_file="$(mktemp)"
  headers_file="$(mktemp)"

  local cmd=(
    curl -sS -X "${method}" "${url}"
    -D "${headers_file}" -o "${body_file}"
    --max-time "${CURL_TIMEOUT}"
  )
  if [[ -n "${token}" ]]; then
    cmd+=(-H "Authorization: Bearer ${token}")
  fi
  if [[ -n "${body}" ]]; then
    cmd+=(-H "Content-Type: application/json" --data "${body}")
  fi
  local hdr
  for hdr in "$@"; do
    if [[ -n "${hdr}" ]]; then
      cmd+=(-H "${hdr}")
    fi
  done

  local curl_rc=0
  "${cmd[@]}" || curl_rc=$?

  local status="000"
  if [[ -s "${headers_file}" ]]; then
    status="$(awk 'toupper($1) ~ /^HTTP\// { code=$2 } END { if (code == "") print "000"; else print code }' "${headers_file}")"
  fi

  LAST_STATUS="${status}"
  LAST_BODY="$(cat "${body_file}")"
  LAST_HEADERS="$(cat "${headers_file}")"

  {
    echo "================================================================"
    echo "OPERATION: ${op}"
    echo "REQUEST: ${method} ${url}"
    echo "EXPECTED_STATUS_REGEX: ${expected_regex}"
    if [[ -n "${token}" ]]; then
      echo "AUTH: bearer-present"
    else
      echo "AUTH: none"
    fi
    if [[ -n "${body}" ]]; then
      echo "REQUEST_BODY: ${body}"
    fi
    if [[ $# -gt 0 ]]; then
      echo "EXTRA_HEADERS: $*"
    fi
    echo "CURL_EXIT: ${curl_rc}"
    echo "HTTP_STATUS: ${status}"
    echo "--- RESPONSE_HEADERS ---"
    cat "${headers_file}"
    echo "--- RESPONSE_BODY ---"
    cat "${body_file}"
    echo
  } >> "${LOG_FILE}"

  rm -f "${body_file}" "${headers_file}"

  if [[ ${curl_rc} -eq 0 && "${status}" =~ ^(${expected_regex})$ ]]; then
    PASS_COUNT=$((PASS_COUNT + 1))
    echo "[PASS] ${op} -> ${status}"
    return 0
  fi

  FAIL_COUNT=$((FAIL_COUNT + 1))
  FAIL_OPS+=("${op} (status=${status}, expected=${expected_regex}, curl_rc=${curl_rc})")
  echo "[FAIL] ${op} -> ${status} (expected ${expected_regex})" >&2
  return 1
}

preflight_check() {
  local health_url="${BASE_URL}/healthz"
  local ready_url="${BASE_URL}/readyz"
  local health_status ready_status
  health_status="$(curl -sS -o /dev/null -w "%{http_code}" --max-time "${CURL_TIMEOUT}" "${health_url}" || true)"
  ready_status="$(curl -sS -o /dev/null -w "%{http_code}" --max-time "${CURL_TIMEOUT}" "${ready_url}" || true)"

  {
    echo "================================================================"
    echo "PREFLIGHT"
    echo "BASE_URL: ${BASE_URL}"
    echo "HEALTHZ: ${health_url} -> ${health_status}"
    echo "READYZ: ${ready_url} -> ${ready_status}"
    echo
  } >> "${LOG_FILE}"

  if [[ "${health_status}" != "200" || "${ready_status}" != "200" ]]; then
    echo "Preflight failed. Pastikan server jalan di ${BASE_URL} (healthz/readyz harus 200)." >&2
    exit 1
  fi
}

finalize() {
  log_line ""
  log_line "============================== SUMMARY =============================="
  log_line "Base URL      : ${BASE_URL}"
  log_line "Log file      : ${LOG_FILE}"
  log_line "Passed calls  : ${PASS_COUNT}"
  log_line "Failed calls  : ${FAIL_COUNT}"

  local op
  for op in "${EXPECTED_OPS[@]}"; do
    if ! grep -Fxq "${op}" "${COVERAGE_FILE}"; then
      MISSING_COUNT=$((MISSING_COUNT + 1))
      log_line "[MISSING] ${op}"
    fi
  done
  log_line "Missing ops   : ${MISSING_COUNT}"

  if [[ ${#FAIL_OPS[@]} -gt 0 ]]; then
    log_line "Failed details:"
    for op in "${FAIL_OPS[@]}"; do
      log_line "- ${op}"
    done
  fi

  if [[ ${FAIL_COUNT} -eq 0 && ${MISSING_COUNT} -eq 0 ]]; then
    log_line "RESULT        : SUCCESS (all OpenAPI endpoints covered)"
    return 0
  fi

  log_line "RESULT        : FAILED"
  return 1
}

main() {
  require_cmd curl
  require_cmd jq

  RUN_ID="$(date +%s)"
  NOW_DATE="$(date +%F)"
  NOW_TS="$(date -u +%Y-%m-%dT%H:%M:%SZ)"

  : > "${LOG_FILE}"
  log_line "API test started at ${NOW_TS}"
  log_line "Run ID: ${RUN_ID}"
  log_line "Base URL: ${BASE_URL}"

  preflight_check

  # ---------------------------------------------------------------------------
  # Auth bootstrap
  # ---------------------------------------------------------------------------
  api_call "POST /auth/login" "POST" "/auth/login" "200" "" \
    "{\"identifier\":\"+6281212345678\",\"pin\":\"123456\",\"login_method\":\"pin\"}" || true
  SUPER_TOKEN="$(json_extract '.data.access_token' || true)"
  SUPER_REFRESH="$(json_extract '.data.refresh_token' || true)"

  api_call "POST /auth/login" "POST" "/auth/login" "200" "" \
    "{\"identifier\":\"+6281788990011\",\"pin\":\"112233\",\"login_method\":\"pin\"}" || true
  SALES_TOKEN="$(json_extract '.data.access_token' || true)"

  api_call "POST /auth/login" "POST" "/auth/login" "200" "" \
    "{\"identifier\":\"+6281556789123\",\"pin\":\"654321\",\"login_method\":\"pin\"}" || true
  ADMIN_TOKEN="$(json_extract '.data.access_token' || true)"

  api_call "POST /auth/login" "POST" "/auth/login" "200" "" \
    "{\"identifier\":\"+6289612345678\",\"pin\":\"990011\",\"login_method\":\"pin\"}" || true
  FINANCE_TOKEN="$(json_extract '.data.access_token' || true)"

  api_call "POST /auth/login" "POST" "/auth/login" "200" "" \
    "{\"identifier\":\"+6281314151617\",\"pin\":\"121212\",\"login_method\":\"pin\"}" || true
  CUSTOMER_TOKEN="$(json_extract '.data.access_token' || true)"

  api_call "POST /auth/refresh" "POST" "/auth/refresh" "200" "" \
    "{\"refresh_token\":\"${SUPER_REFRESH}\"}" || true
  SUPER_REFRESH_2="$(first_non_empty "$(json_extract '.data.refresh_token' || true)" "${SUPER_REFRESH}")"

  api_call "GET /auth/me" "GET" "/auth/me" "200" "${SUPER_TOKEN}" "" || true
  api_call "GET /me/contracts" "GET" "/me/contracts?page=1&limit=10" "200" "${CUSTOMER_TOKEN}" "" || true

  # ---------------------------------------------------------------------------
  # Account, RBAC, OAuth
  # ---------------------------------------------------------------------------
  USER_PHONE="+6299${RUN_ID: -8}"
  USER_EMAIL="api-user-${RUN_ID}@example.com"
  USER_USERNAME="apiuser${RUN_ID}"

  api_call "POST /users" "POST" "/users" "201" "${SUPER_TOKEN}" \
    "{\"username\":\"${USER_USERNAME}\",\"phone_number\":\"${USER_PHONE}\",\"email\":\"${USER_EMAIL}\",\"full_name\":\"API User ${RUN_ID}\",\"pin\":\"123123\",\"role_ids\":[3]}" || true
  NEW_USER_ID="$(json_extract '.data.user_id' || true)"
  NEW_USER_ID="$(first_non_empty "${NEW_USER_ID}" "1")"

  api_call "GET /users/{id}" "GET" "/users/${NEW_USER_ID}" "200" "${SUPER_TOKEN}" "" || true
  api_call "PATCH /users/{id}" "PATCH" "/users/${NEW_USER_ID}" "200" "${SUPER_TOKEN}" \
    "{\"full_name\":\"API User Updated ${RUN_ID}\",\"is_active\":true}" || true
  api_call "POST /users/{id}/roles" "POST" "/users/${NEW_USER_ID}/roles" "200" "${SUPER_TOKEN}" \
    "{\"role_ids\":[3,4]}" || true

  api_call "GET /roles" "GET" "/roles" "200" "${SUPER_TOKEN}" "" || true
  api_call "GET /permissions" "GET" "/permissions" "200" "${SUPER_TOKEN}" "" || true
  api_call "GET /roles/{id}/permissions" "GET" "/roles/8/permissions" "200" "${SUPER_TOKEN}" "" || true
  api_call "POST /roles/{id}/permissions" "POST" "/roles/8/permissions" "200" "${SUPER_TOKEN}" \
    "{\"permission_ids\":[11,12]}" || true

  api_call "GET /oauth/providers" "GET" "/oauth/providers" "200" "${SUPER_TOKEN}" "" || true
  EXIST_KEYCLOAK_ID="$(json_extract '.data[] | select(.provider_name == "keycloak") | .provider_id' || true)"
  PROVIDER_NAME="keycloak"
  if [[ -n "${EXIST_KEYCLOAK_ID}" ]]; then
    PROVIDER_NAME="facebook"
  fi
  api_call "POST /oauth/providers" "POST" "/oauth/providers" "201|409" "${SUPER_TOKEN}" \
    "{\"provider_name\":\"${PROVIDER_NAME}\",\"client_id\":\"${PROVIDER_NAME}-client-${RUN_ID}\",\"client_secret\":\"secret-${RUN_ID}\",\"redirect_uri\":\"https://example.com/${PROVIDER_NAME}/callback\",\"issuer_url\":\"https://issuer.example.com/${PROVIDER_NAME}\",\"active\":true}" || true
  api_call "GET /oauth/providers" "GET" "/oauth/providers" "200" "${SUPER_TOKEN}" "" || true
  OAUTH_PROVIDER_ID="$(json_extract ".data[] | select(.provider_name == \"${PROVIDER_NAME}\") | .provider_id" || true)"
  OAUTH_PROVIDER_ID="$(first_non_empty "${OAUTH_PROVIDER_ID}" "$(json_extract '.data[0].provider_id' || true)" "1")"
  api_call "PATCH /oauth/providers/{id}" "PATCH" "/oauth/providers/${OAUTH_PROVIDER_ID}" "200" "${SUPER_TOKEN}" \
    "{\"redirect_uri\":\"https://example.com/${PROVIDER_NAME}/callback-updated\",\"active\":true}" || true
  api_call "POST /oauth/link" "POST" "/oauth/link" "200" "${SUPER_TOKEN}" \
    "{\"provider_id\":${OAUTH_PROVIDER_ID},\"auth_code\":\"auth-code-${RUN_ID}\",\"redirect_uri\":\"https://example.com/${PROVIDER_NAME}/callback-updated\"}" || true

  # ---------------------------------------------------------------------------
  # Master + Storage
  # ---------------------------------------------------------------------------
  api_call "GET /masters/provinces" "GET" "/masters/provinces" "200" "${SUPER_TOKEN}" "" || true
  PROV_ID="$(first_non_empty "$(json_extract '.data[0].prov_id' || true)" "1")"
  api_call "GET /masters/kabupaten" "GET" "/masters/kabupaten?prov_id=${PROV_ID}" "200" "${SUPER_TOKEN}" "" || true
  KAB_ID="$(first_non_empty "$(json_extract '.data[0].kab_id' || true)" "1")"
  api_call "GET /masters/kecamatan" "GET" "/masters/kecamatan?kab_id=${KAB_ID}" "200" "${SUPER_TOKEN}" "" || true
  KEC_ID="$(first_non_empty "$(json_extract '.data[0].kec_id' || true)" "1")"
  api_call "GET /masters/kelurahan" "GET" "/masters/kelurahan?kec_id=${KEC_ID}" "200" "${SUPER_TOKEN}" "" || true
  KEL_ID="$(first_non_empty "$(json_extract '.data[0].kel_id' || true)" "1")"

  api_call "POST /masters/locations" "POST" "/masters/locations" "201" "${SUPER_TOKEN}" \
    "{\"street_address\":\"Jl. API Test ${RUN_ID}\",\"postal_code\":\"40123\",\"longitude\":107.6191,\"latitude\":-6.9175,\"kel_id\":${KEL_ID}}" || true
  LOCATION_ID="$(first_non_empty "$(json_extract '.data.location_id' || true)" "1")"
  api_call "GET /masters/locations/{id}" "GET" "/masters/locations/${LOCATION_ID}" "200" "${SUPER_TOKEN}" "" || true

  api_call "GET /masters/template-tasks" "GET" "/masters/template-tasks" "200" "${SUPER_TOKEN}" "" || true
  TEMPLATE_TASK_ID="$(json_extract '.data[0].teta_id' || true)"
  api_call "POST /masters/template-tasks" "POST" "/masters/template-tasks" "201" "${SUPER_TOKEN}" \
    "{\"teta_name\":\"API Template ${RUN_ID}\",\"teta_role_id\":3,\"description\":\"generated by scripts/tests.sh\",\"sequence_no\":90,\"is_required\":false,\"call_function\":\"noop\"}" || true
  NEW_TEMPLATE_TASK_ID="$(first_non_empty "$(json_extract '.data.teta_id' || true)" "${TEMPLATE_TASK_ID}" "1")"
  api_call "GET /masters/template-tasks/{id}/attributes" "GET" "/masters/template-tasks/${NEW_TEMPLATE_TASK_ID}/attributes" "200" "${SUPER_TOKEN}" "" || true
  api_call "POST /masters/template-tasks/{id}/attributes" "POST" "/masters/template-tasks/${NEW_TEMPLATE_TASK_ID}/attributes" "201" "${SUPER_TOKEN}" \
    "{\"tetat_name\":\"API Attr ${RUN_ID}\",\"description\":\"attribute generated by scripts/tests.sh\",\"is_required\":false,\"attribute_type\":\"text\"}" || true

  api_call "POST /files/presign" "POST" "/files/presign" "200" "${SUPER_TOKEN}" \
    "{\"file_name\":\"contract-${RUN_ID}.pdf\",\"file_type\":\"pdf\",\"file_size\":2048,\"purpose\":\"contract_document\"}" || true

  # ---------------------------------------------------------------------------
  # Dealer
  # ---------------------------------------------------------------------------
  api_call "GET /dealer/motor-types" "GET" "/dealer/motor-types" "200" "${SUPER_TOKEN}" "" || true
  MATIC_MOTY_ID="$(first_non_empty "$(json_extract '.data[] | select(.moty_name == "Matic") | .moty_id' || true)" "1")"

  api_call "GET /dealer/motors" "GET" "/dealer/motors?page=1&limit=10&status_unit=ready" "200" "${SUPER_TOKEN}" "" || true
  READY_MOTOR_ID="$(first_non_empty "$(json_extract '.data[0].motor_id' || true)" "1")"

  RANGKA="API-RANGKA-${RUN_ID}-${RANDOM}"
  MESIN="API-MESIN-${RUN_ID}-${RANDOM}"
  api_call "POST /dealer/motors" "POST" "/dealer/motors" "201" "${SUPER_TOKEN}" \
    "{\"merk\":\"Honda\",\"motor_type\":\"Matic\",\"tahun\":2026,\"warna\":\"Hitam\",\"nomor_rangka\":\"${RANGKA}\",\"nomor_mesin\":\"${MESIN}\",\"cc_mesin\":\"124.8 cc\",\"status_unit\":\"ready\",\"harga_otr\":25000000,\"motor_moty_id\":${MATIC_MOTY_ID}}" || true
  NEW_MOTOR_ID="$(first_non_empty "$(json_extract '.data.motor_id' || true)" "${READY_MOTOR_ID}" "1")"

  api_call "GET /dealer/motors/{id}" "GET" "/dealer/motors/${NEW_MOTOR_ID}" "200" "${SUPER_TOKEN}" "" || true
  MOTOR_OTR="$(first_non_empty "$(json_extract '.data.motor.harga_otr' || true)" "25000000")"

  api_call "PATCH /dealer/motors/{id}" "PATCH" "/dealer/motors/${NEW_MOTOR_ID}" "200" "${SUPER_TOKEN}" \
    "{\"warna\":\"Merah\",\"harga_otr\":25250000}" || true
  api_call "POST /dealer/motors/{id}/assets" "POST" "/dealer/motors/${NEW_MOTOR_ID}/assets" "201" "${SUPER_TOKEN}" \
    "{\"file_name\":\"asset-${RUN_ID}.jpg\",\"file_size\":123456,\"file_type\":\"jpg\",\"file_url\":\"https://example.com/assets/${RUN_ID}.jpg\"}" || true

  NIK_SUFFIX="$(printf "%016d" "$((RUN_ID % 10000000000000000))")"
  CUSTOMER_NIK="${NIK_SUFFIX}"
  CUSTOMER_PHONE="+62877$((RUN_ID % 1000000000))"
  CUSTOMER_EMAIL="customer-${RUN_ID}@example.com"
  api_call "POST /dealer/customers" "POST" "/dealer/customers" "201" "${SALES_TOKEN}" \
    "{\"nik\":\"${CUSTOMER_NIK}\",\"nama_lengkap\":\"Customer API ${RUN_ID}\",\"tanggal_lahir\":\"1992-01-01\",\"no_hp\":\"${CUSTOMER_PHONE}\",\"email\":\"${CUSTOMER_EMAIL}\",\"pekerjaan\":\"Karyawan\",\"perusahaan\":\"PT API\",\"salary\":12000000,\"location_id\":${LOCATION_ID}}" || true
  NEW_CUSTOMER_ID="$(first_non_empty "$(json_extract '.data.customer_id' || true)" "1")"
  api_call "GET /dealer/customers/{id}" "GET" "/dealer/customers/${NEW_CUSTOMER_ID}" "200" "${SALES_TOKEN}" "" || true

  # ---------------------------------------------------------------------------
  # Leasing
  # ---------------------------------------------------------------------------
  api_call "GET /leasing/products" "GET" "/leasing/products?page=1&limit=10" "200" "${SALES_TOKEN}" "" || true
  PRODUCT_ID="$(first_non_empty "$(json_extract '.data[0].product_id' || true)" "1")"

  DP_AMOUNT="$(awk -v p="${MOTOR_OTR}" 'BEGIN { printf "%.0f", p * 0.15 }')"
  if [[ -z "${DP_AMOUNT}" || "${DP_AMOUNT}" -le 0 ]]; then
    DP_AMOUNT="3000000"
  fi

  api_call "POST /leasing/simulations" "POST" "/leasing/simulations" "200" "${SALES_TOKEN}" \
    "{\"motor_id\":${NEW_MOTOR_ID},\"product_id\":${PRODUCT_ID},\"dp_dibayar\":${DP_AMOUNT},\"tenor_override\":24}" || true

  CONTRACT_IDEMPOTENCY="$(idempotency_key contract)"
  api_call "POST /leasing/contracts" "POST" "/leasing/contracts" "201" "${SALES_TOKEN}" \
    "{\"customer_id\":${NEW_CUSTOMER_ID},\"motor_id\":${NEW_MOTOR_ID},\"product_id\":${PRODUCT_ID},\"request_date\":\"${NOW_DATE}\",\"tenor_bulan\":24,\"nilai_kendaraan\":0,\"dp_dibayar\":${DP_AMOUNT}}" \
    "Idempotency-Key: ${CONTRACT_IDEMPOTENCY}" || true
  CONTRACT_ID="$(first_non_empty "$(json_extract '.data.contract_id' || true)" "1")"

  api_call "GET /leasing/contracts/{id}" "GET" "/leasing/contracts/${CONTRACT_ID}" "200" "${SALES_TOKEN}" "" || true
  DP_AMOUNT_EDIT="$(awk -v dp="${DP_AMOUNT}" 'BEGIN { printf "%.0f", dp + 50000 }')"
  api_call "PATCH /leasing/contracts/{id}" "PATCH" "/leasing/contracts/${CONTRACT_ID}" "200" "${SALES_TOKEN}" \
    "{\"dp_dibayar\":${DP_AMOUNT_EDIT},\"notes\":\"edit draft by scripts/tests.sh\"}" || true
  api_call "POST /leasing/contracts/{id}/scoring" "POST" "/leasing/contracts/${CONTRACT_ID}/scoring" "200" "${ADMIN_TOKEN}" \
    "{\"force_decision\":\"pre_approved\",\"notes\":\"forced by scripts/tests.sh\"}" || true
  api_call "PATCH /leasing/contracts/{id}/status" "PATCH" "/leasing/contracts/${CONTRACT_ID}/status" "200" "${ADMIN_TOKEN}" \
    "{\"status\":\"approved\",\"reason\":\"approved by scripts/tests.sh\"}" || true
  api_call "PATCH /leasing/contracts/{id}/status" "PATCH" "/leasing/contracts/${CONTRACT_ID}/status" "200" "${FINANCE_TOKEN}" \
    "{\"status\":\"active\",\"reason\":\"activated by scripts/tests.sh\"}" || true
  api_call "POST /leasing/contracts/{id}/documents" "POST" "/leasing/contracts/${CONTRACT_ID}/documents" "201" "${SALES_TOKEN}" \
    "{\"file_name\":\"contract-doc-${RUN_ID}.pdf\",\"file_size\":10240,\"file_type\":\"pdf\",\"file_url\":\"https://example.com/contracts/${RUN_ID}.pdf\"}" || true
  api_call "GET /leasing/contracts/{id}/tasks" "GET" "/leasing/contracts/${CONTRACT_ID}/tasks" "200" "${SALES_TOKEN}" "" || true
  FIRST_TASK_ID="$(first_non_empty "$(json_extract '.data[0].task_id' || true)" "1")"
  api_call "PATCH /leasing/tasks/{task_id}" "PATCH" "/leasing/tasks/${FIRST_TASK_ID}" "200" "${SALES_TOKEN}" \
    "{\"status\":\"completed\",\"actual_startdate\":\"${NOW_DATE}\",\"actual_enddate\":\"${NOW_DATE}\",\"call_function\":\"manual_complete\"}" || true
  api_call "POST /leasing/tasks/{task_id}/attributes" "POST" "/leasing/tasks/${FIRST_TASK_ID}/attributes" "201" "${SALES_TOKEN}" \
    "{\"tasa_name\":\"Evidence ${RUN_ID}\",\"tasa_value\":\"Uploaded by scripts/tests.sh\",\"tasa_status\":\"completed\"}" || true

  # ---------------------------------------------------------------------------
  # Finance
  # ---------------------------------------------------------------------------
  SCHEDULE_IDEMPOTENCY="$(idempotency_key schedule)"
  api_call "POST /finance/contracts/{id}/schedules/generate" "POST" "/finance/contracts/${CONTRACT_ID}/schedules/generate" "201|200" "${FINANCE_TOKEN}" \
    "{\"start_date\":\"${NOW_DATE}\"}" \
    "Idempotency-Key: ${SCHEDULE_IDEMPOTENCY}" || true
  api_call "GET /finance/contracts/{id}/schedules" "GET" "/finance/contracts/${CONTRACT_ID}/schedules" "200" "${FINANCE_TOKEN}" "" || true
  SCHEDULE_ID="$(first_non_empty "$(json_extract '.data[0].schedule_id' || true)" "")"
  SCHEDULE_TOTAL="$(first_non_empty "$(json_extract '.data[0].total_tagihan' || true)" "100000")"
  PAYMENT_IDEMPOTENCY="$(idempotency_key payment)"
  PAYMENT_PROOF="BKT-${RUN_ID}-${RANDOM}"
  if [[ -n "${SCHEDULE_ID}" ]]; then
    api_call "POST /finance/payments" "POST" "/finance/payments" "201|200" "${FINANCE_TOKEN}" \
      "{\"nomor_bukti\":\"${PAYMENT_PROOF}\",\"jumlah_bayar\":${SCHEDULE_TOTAL},\"tanggal_bayar\":\"${NOW_DATE}\",\"metode_pembayaran\":\"transfer\",\"provider\":\"BCA\",\"contract_id\":${CONTRACT_ID},\"schedule_id\":${SCHEDULE_ID}}" \
      "Idempotency-Key: ${PAYMENT_IDEMPOTENCY}" || true
  else
    api_call "POST /finance/payments" "POST" "/finance/payments" "201|200" "${FINANCE_TOKEN}" \
      "{\"nomor_bukti\":\"${PAYMENT_PROOF}\",\"jumlah_bayar\":${SCHEDULE_TOTAL},\"tanggal_bayar\":\"${NOW_DATE}\",\"metode_pembayaran\":\"transfer\",\"provider\":\"BCA\",\"contract_id\":${CONTRACT_ID}}" \
      "Idempotency-Key: ${PAYMENT_IDEMPOTENCY}" || true
  fi
  api_call "GET /finance/contracts/{id}/payments" "GET" "/finance/contracts/${CONTRACT_ID}/payments" "200" "${FINANCE_TOKEN}" "" || true

  # ---------------------------------------------------------------------------
  # Inbox + Dashboard
  # ---------------------------------------------------------------------------
  api_call "GET /inbox/contracts" "GET" "/inbox/contracts?tab=progress&role=ADMIN_CABANG&page=1&limit=20" "200" "${SUPER_TOKEN}" "" || true
  api_call "GET /inbox/contracts/{id}/progress" "GET" "/inbox/contracts/${CONTRACT_ID}/progress" "200" "${SUPER_TOKEN}" "" || true
  api_call "GET /dashboard/summary" "GET" "/dashboard/summary" "200" "${SUPER_TOKEN}" "" || true

  # ---------------------------------------------------------------------------
  # Auth logout (placed at end)
  # ---------------------------------------------------------------------------
  api_call "POST /auth/logout" "POST" "/auth/logout" "200" "${SUPER_TOKEN}" \
    "{\"refresh_token\":\"${SUPER_REFRESH_2}\"}" || true

  finalize
}

main "$@"
