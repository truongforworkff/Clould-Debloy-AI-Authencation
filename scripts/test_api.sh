#!/usr/bin/env bash
#
# End-to-end smoke test for the auth API against a RUNNING server.
#
#   make up && ./scripts/test_api.sh          # dùng http://localhost:8081
#   BASE_URL=http://localhost:8080 ./scripts/test_api.sh
#
# Yêu cầu: server đang chạy và kết nối được database.
# Script tạo user mới với email/username ngẫu nhiên nên chạy lại nhiều lần đều
# được. Exit code 0 = tất cả pass, 1 = có case fail.

set -uo pipefail

BASE_URL="${BASE_URL:-http://localhost:8081}"

PASS=0
FAIL=0

GREEN=$'\033[0;32m'
RED=$'\033[0;31m'
DIM=$'\033[2m'
RESET=$'\033[0m'

if [ ! -t 1 ]; then
  GREEN=""; RED=""; DIM=""; RESET=""
fi

BODY_FILE="$(mktemp -t auth_api_body.XXXXXX)"
trap 'rm -f "$BODY_FILE"' EXIT

# request METHOD PATH [BODY] [AUTH_HEADER]
# Ghi body trả về ra biến RESP_BODY, mã HTTP ra RESP_CODE.
request() {
  local method="$1" path="$2" body="${3:-}" auth="${4:-}"
  local args=(-sS -o "$BODY_FILE" -w '%{http_code}' -X "$method" "${BASE_URL}${path}")

  if [ -n "$body" ]; then
    args+=(-H 'Content-Type: application/json' -d "$body")
  fi

  if [ -n "$auth" ]; then
    args+=(-H "Authorization: ${auth}")
  fi

  RESP_CODE="$(curl "${args[@]}" 2>/dev/null)"
  RESP_BODY="$(cat "$BODY_FILE" 2>/dev/null)"
}

# check NAME EXPECTED_CODE
check() {
  local name="$1" want="$2"

  if [ "$RESP_CODE" = "$want" ]; then
    printf '  %s✓%s [%s] %s\n' "$GREEN" "$RESET" "$RESP_CODE" "$name"
    PASS=$((PASS + 1))
  else
    printf '  %s✗%s [%s] %s — mong đợi %s\n' "$RED" "$RESET" "$RESP_CODE" "$name" "$want"
    printf '    %sbody: %s%s\n' "$DIM" "$RESP_BODY" "$RESET"
    FAIL=$((FAIL + 1))
  fi
}

# ok NAME DETAIL / bad NAME DETAIL — cho các assert không phải mã HTTP.
ok() {
  printf '  %s✓%s %s %s\n' "$GREEN" "$RESET" "$1" "${2:-}"
  PASS=$((PASS + 1))
}

bad() {
  printf '  %s✗%s %s %s\n' "$RED" "$RESET" "$1" "${2:-}"
  FAIL=$((FAIL + 1))
}

# json_field FIELD — đọc 1 field từ RESP_BODY (dùng jq nếu có).
json_field() {
  local field="$1"

  if command -v jq >/dev/null 2>&1; then
    printf '%s' "$RESP_BODY" | jq -r ".${field} // empty"
  else
    printf '%s' "$RESP_BODY" \
      | sed -n "s/.*\"${field}\"[[:space:]]*:[[:space:]]*\"\{0,1\}\([^\",}]*\)\"\{0,1\}.*/\1/p"
  fi
}

# Username phải là alphanum (binding "alphanum") nên không dùng dấu gạch ngang.
SUFFIX="$(date +%s)$$"
EMAIL="smoke${SUFFIX}@example.com"
USERNAME="smoke${SUFFIX}"
PASSWORD="Secret123!"

printf '\n%sAuth API smoke test%s  →  %s\n' "$GREEN" "$RESET" "$BASE_URL"
printf '%stest user: %s%s\n\n' "$DIM" "$EMAIL" "$RESET"

if ! curl -sS -o /dev/null --max-time 5 "${BASE_URL}/healthz" 2>/dev/null; then
  printf '%s✗ Không kết nối được %s%s\n' "$RED" "$BASE_URL" "$RESET"
  printf '  Hãy chạy server trước:  make up   (hoặc go run ./cmd/server)\n\n'
  exit 1
fi

echo "Health probes"

request GET /healthz
check "liveness /healthz → 200" 200

request GET /readyz
check "readiness /readyz → 200 (database sống)" 200

echo
echo "POST /auth/register"

request POST /auth/register "{\"email\":\"${EMAIL}\",\"username\":\"${USERNAME}\",\"password\":\"${PASSWORD}\"}"
check "đăng ký user mới → 201" 201
USER_ID="$(json_field id)"

request POST /auth/register "{\"email\":\"${EMAIL}\",\"username\":\"${USERNAME}\",\"password\":\"${PASSWORD}\"}"
check "email trùng → 409" 409

request POST /auth/register "{\"email\":\"other${SUFFIX}@example.com\",\"username\":\"${USERNAME}\",\"password\":\"${PASSWORD}\"}"
check "username trùng → 409" 409

request POST /auth/register "{\"email\":\"$(printf '%s' "$EMAIL" | tr '[:lower:]' '[:upper:]')\",\"username\":\"upper${SUFFIX}\",\"password\":\"${PASSWORD}\"}"
check "email viết hoa vẫn là trùng → 409" 409

request POST /auth/register "{\"email\":\"khong-phai-email\",\"username\":\"bad${SUFFIX}\",\"password\":\"${PASSWORD}\"}"
check "email sai định dạng → 400" 400

request POST /auth/register "{\"email\":\"short${SUFFIX}@example.com\",\"username\":\"short${SUFFIX}\",\"password\":\"1234\"}"
check "password dưới 8 ký tự → 400" 400

request POST /auth/register "{\"email\":\"dash${SUFFIX}@example.com\",\"username\":\"co-dau-gach\",\"password\":\"${PASSWORD}\"}"
check "username không alphanum → 400" 400

request POST /auth/register '{"email":'
check "JSON hỏng → 400" 400

echo
echo "POST /auth/login"

request POST /auth/login "{\"email\":\"${EMAIL}\",\"password\":\"sai-mat-khau\"}"
check "sai mật khẩu → 401" 401

request POST /auth/login "{\"email\":\"khongtontai${SUFFIX}@example.com\",\"password\":\"${PASSWORD}\"}"
check "email không tồn tại → 401" 401

request POST /auth/login "{\"email\":\"khong-phai-email\",\"password\":\"${PASSWORD}\"}"
check "email sai định dạng → 400" 400

request POST /auth/login "{\"email\":\"${EMAIL}\"}"
check "thiếu password → 400" 400

request POST /auth/login "{\"email\":\"${EMAIL}\",\"password\":\"${PASSWORD}\"}"
check "đăng nhập đúng → 200" 200

TOKEN="$(json_field access_token)"
TOKEN_TYPE="$(json_field token_type)"
EXPIRES_IN="$(json_field expires_in)"

if [ -n "$TOKEN" ]; then
  ok "login trả access_token" "$(printf '%s' "$TOKEN" | cut -c1-24)…"
else
  bad "login không trả về access_token"
fi

if [ "$TOKEN_TYPE" = "Bearer" ]; then
  ok "token_type = Bearer"
else
  bad "token_type =" "${TOKEN_TYPE:-<rỗng>}, mong đợi Bearer"
fi

if [ -n "$EXPIRES_IN" ] && [ "$EXPIRES_IN" -gt 0 ] 2>/dev/null; then
  ok "expires_in = ${EXPIRES_IN}s" "($((EXPIRES_IN / 60)) phút, theo JWT_ACCESS_EXPIRE)"
else
  bad "expires_in không hợp lệ:" "${EXPIRES_IN:-<rỗng>}"
fi

echo
echo "GET /auth/me"

request GET /auth/me "" ""
check "không có Authorization → 401" 401

request GET /auth/me "" "$TOKEN"
check "thiếu prefix Bearer → 401" 401

request GET /auth/me "" "Basic ${TOKEN}"
check "sai scheme → 401" 401

request GET /auth/me "" "Bearer khong.phai.jwt"
check "token rác → 401" 401

request GET /auth/me "" "Bearer ${TOKEN}x"
check "token bị sửa → 401" 401

request GET /auth/me "" "Bearer ${TOKEN}"
check "token hợp lệ → 200" 200

ME_ID="$(json_field user_id)"

if [ -n "$USER_ID" ] && [ "$ME_ID" = "$USER_ID" ]; then
  ok "user_id khớp với lúc register" "($ME_ID)"
else
  bad "user_id không khớp:" "/auth/me trả ${ME_ID:-<rỗng>}, register trả ${USER_ID:-<rỗng>}"
fi

printf '\n%s─────────────────────────────────────%s\n' "$DIM" "$RESET"
printf 'passed: %s%d%s   failed: %s%d%s\n\n' "$GREEN" "$PASS" "$RESET" "$([ "$FAIL" -gt 0 ] && printf '%s' "$RED")" "$FAIL" "$RESET"

[ "$FAIL" -eq 0 ]
