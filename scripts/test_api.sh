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
NEW_PASSWORD="DoiMatKhau456!"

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

LOGIN_BODY="{\"email\":\"${EMAIL}\",\"password\":\"${PASSWORD}\"}"

request POST /auth/login "$LOGIN_BODY"
check "đăng nhập đúng → 200" 200

TOKEN="$(json_field access_token)"
REFRESH="$(json_field refresh_token)"
TOKEN_TYPE="$(json_field token_type)"
EXPIRES_IN="$(json_field expires_in)"
REFRESH_EXPIRES_IN="$(json_field refresh_expires_in)"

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

if [ -n "$REFRESH" ]; then
  ok "login trả refresh_token" "$(printf '%s' "$REFRESH" | cut -c1-16)…"
else
  bad "login không trả về refresh_token"
fi

# Refresh token phải là chuỗi mở, không phải JWT — JWT tự xác thực nên không thu hồi được.
if printf '%s' "$REFRESH" | grep -qE '^[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$'; then
  bad "refresh_token trông giống JWT, không thu hồi được"
else
  ok "refresh_token là chuỗi mở nên thu hồi được"
fi

if [ -n "$REFRESH_EXPIRES_IN" ] && [ "$REFRESH_EXPIRES_IN" -gt "$EXPIRES_IN" ] 2>/dev/null; then
  ok "refresh_expires_in = ${REFRESH_EXPIRES_IN}s" "($((REFRESH_EXPIRES_IN / 3600)) giờ)"
else
  bad "refresh_expires_in không hợp lệ:" "${REFRESH_EXPIRES_IN:-<rỗng>}"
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

ME_ID="$(json_field id)"
LAST_LOGIN="$(json_field last_login_at)"

if [ -n "$USER_ID" ] && [ "$ME_ID" = "$USER_ID" ]; then
  ok "id khớp với lúc register" "($ME_ID)"
else
  bad "id không khớp:" "/auth/me trả ${ME_ID:-<rỗng>}, register trả ${USER_ID:-<rỗng>}"
fi

if [ -n "$LAST_LOGIN" ] && [ "$LAST_LOGIN" != "null" ]; then
  ok "last_login_at được ghi khi đăng nhập"
else
  bad "last_login_at vẫn null sau khi đăng nhập"
fi

echo
echo "POST /auth/refresh"

request POST /auth/refresh "{\"refresh_token\":\"${REFRESH}\"}"
check "đổi refresh token → 200" 200

ROTATED="$(json_field refresh_token)"

if [ -n "$ROTATED" ] && [ "$ROTATED" != "$REFRESH" ]; then
  ok "refresh token được xoay vòng (khác token cũ)"
else
  bad "refresh token không đổi sau khi refresh"
fi

request POST /auth/refresh "{\"refresh_token\":\"${REFRESH}\"}"
check "dùng lại token cũ → 401" 401

request POST /auth/refresh "{\"refresh_token\":\"${ROTATED}\"}"
check "token xoay vòng cũng chết sau khi phát hiện tái sử dụng → 401" 401

request POST /auth/refresh '{"refresh_token":"khong-ton-tai"}'
check "refresh token lạ → 401" 401

request POST /auth/refresh '{}'
check "thiếu refresh_token → 400" 400

# Mọi phiên vừa bị thu hồi, đăng nhập lại để có phiên mới.
request POST /auth/login "$LOGIN_BODY"
TOKEN="$(json_field access_token)"
REFRESH="$(json_field refresh_token)"
AUTH="Bearer ${TOKEN}"

echo
echo "PATCH /auth/me"

request PATCH /auth/me '{"full_name":"Nguyen Van A"}' "$AUTH"
check "cập nhật full_name → 200" 200

if [ "$(json_field full_name)" = "Nguyen Van A" ]; then
  ok "full_name đã được lưu"
else
  bad "full_name không được lưu"
fi

request PATCH /auth/me '{"avatar_url":"https://example.com/a.png"}' "$AUTH"
check "cập nhật avatar_url → 200" 200

if [ "$(json_field full_name)" = "Nguyen Van A" ]; then
  ok "full_name không bị xoá khi chỉ gửi avatar_url"
else
  bad "full_name bị mất khi PATCH field khác"
fi

request PATCH /auth/me '{"email":"doi@example.com"}' "$AUTH"

if [ "$(json_field email)" = "$EMAIL" ]; then
  ok "PATCH /auth/me không đổi được email"
else
  bad "PATCH /auth/me đã đổi email"
fi

request PATCH /auth/me '{"full_name":"x"}'
check "PATCH không có token → 401" 401

echo
echo "POST /auth/logout"

LOGOUT_BODY="{\"refresh_token\":\"${REFRESH}\"}"

request POST /auth/logout "$LOGOUT_BODY"
check "logout không có access token → 401" 401

request POST /auth/logout "$LOGOUT_BODY" "$AUTH"
check "logout → 200" 200

request POST /auth/refresh "$LOGOUT_BODY"
check "refresh token sau logout → 401" 401

request POST /auth/logout "$LOGOUT_BODY" "$AUTH"
check "logout lại lần nữa vẫn 200 (idempotent)" 200

echo
echo "POST /auth/change-password"

# Đăng nhập trên hai "thiết bị" để kiểm tra đổi mật khẩu cắt hết phiên.
request POST /auth/login "$LOGIN_BODY"
DEVICE_A_TOKEN="$(json_field access_token)"
AUTH_A="Bearer ${DEVICE_A_TOKEN}"

request POST /auth/login "$LOGIN_BODY"
DEVICE_B_REFRESH="$(json_field refresh_token)"

request POST /auth/change-password "{\"current_password\":\"sai-mat-khau\",\"new_password\":\"${NEW_PASSWORD}\"}" "$AUTH_A"
check "sai mật khẩu hiện tại → 401" 401

request POST /auth/change-password "{\"current_password\":\"${PASSWORD}\",\"new_password\":\"123\"}" "$AUTH_A"
check "mật khẩu mới quá ngắn → 400" 400

request POST /auth/change-password "{\"current_password\":\"${PASSWORD}\",\"new_password\":\"${NEW_PASSWORD}\"}" "$AUTH_A"
check "đổi mật khẩu → 200" 200

request POST /auth/refresh "{\"refresh_token\":\"${DEVICE_B_REFRESH}\"}"
check "phiên thiết bị khác bị cắt → 401" 401

request POST /auth/login "$LOGIN_BODY"
check "mật khẩu cũ không dùng được nữa → 401" 401

NEW_LOGIN_BODY="{\"email\":\"${EMAIL}\",\"password\":\"${NEW_PASSWORD}\"}"

request POST /auth/login "$NEW_LOGIN_BODY"
check "đăng nhập bằng mật khẩu mới → 200" 200
AUTH_NEW="Bearer $(json_field access_token)"

echo
echo "POST /auth/logout-all"

request POST /auth/login "$NEW_LOGIN_BODY"
SESSION_A="$(json_field refresh_token)"

request POST /auth/login "$NEW_LOGIN_BODY"
SESSION_B="$(json_field refresh_token)"

request POST /auth/logout-all
check "logout-all không có token → 401" 401

request POST /auth/logout-all "" "$AUTH_NEW"
check "logout-all → 200" 200

request POST /auth/refresh "{\"refresh_token\":\"${SESSION_A}\"}"
check "phiên 1 bị cắt → 401" 401

request POST /auth/refresh "{\"refresh_token\":\"${SESSION_B}\"}"
check "phiên 2 bị cắt → 401" 401

echo
echo "Đồng thời và biên (chạy trên PostgreSQL thật)"

# Xoay vòng refresh token phải là thao tác một-lần-duy-nhất. Bản sửa dựa vào
# việc Postgres đánh giá WHERE và ghi trong cùng một câu UPDATE, nên chỉ kiểm
# chứng được ở đây — test Go dùng repo giả trong RAM, chỉ mô phỏng đảm bảo đó.
request POST /auth/login "$NEW_LOGIN_BODY"
CONC_REFRESH="$(json_field refresh_token)"

CONC_DIR="$(mktemp -d)"

for i in 1 2 3 4 5 6 7 8; do
  (
    code=$(curl -sS -o "$CONC_DIR/$i.body" -w '%{http_code}' \
      -X POST "${BASE_URL}/auth/refresh" \
      -H 'Content-Type: application/json' \
      -d "{\"refresh_token\":\"${CONC_REFRESH}\"}" 2>/dev/null)
    printf '%s' "$code" > "$CONC_DIR/$i.code"
  ) &
done
wait

CONC_OK=$(grep -l '^200$' "$CONC_DIR"/*.code 2>/dev/null | wc -l | tr -d ' ')

if [ "$CONC_OK" -eq 1 ]; then
  ok "8 request refresh song song: đúng 1 cái thành công"
else
  bad "8 request refresh song song:" "$CONC_OK cái thành công, mong đợi 1 — cùng một token bị tiêu $CONC_OK lần"
fi

CONC_TOKENS=$(cat "$CONC_DIR"/*.body 2>/dev/null \
  | grep -o '"refresh_token":"[^"]*"' | sort -u | wc -l | tr -d ' ')

if [ "$CONC_TOKENS" -le 1 ]; then
  ok "chỉ có tối đa 1 refresh token mới được cấp"
else
  bad "có $CONC_TOKENS refresh token khác nhau được cấp từ 1 token" ""
fi

rm -rf "$CONC_DIR"

request POST /auth/refresh "{\"refresh_token\":\"${CONC_REFRESH}\"}"
check "token đã tiêu không dùng lại được → 401" 401

# Ràng buộc max=72 đếm ký tự, bcrypt giới hạn 72 byte. Mật khẩu tiếng Việt 72
# ký tự dài 120 byte nên từng lọt validate rồi vỡ ở tầng băm và trả 500.
VN_PASS="MậtMậtMậtMậtMậtMậtMậtMậtMậtMậtMậtMậtMậtMậtMậtMậtMậtMậtMậtMậtMậtMậtMậtMật"

request POST /auth/register "{\"email\":\"vn${SUFFIX}@example.com\",\"username\":\"vn${SUFFIX}\",\"password\":\"${VN_PASS}\"}"
check "mật khẩu 72 ký tự tiếng Việt (120 byte) → 400 chứ không phải 500" 400

# Nhưng mật khẩu có dấu trong giới hạn vẫn phải dùng được bình thường.
OK_PASS="MậtMậtMậtMậtMậtMậtMậtMậtMậtMật"

request POST /auth/register "{\"email\":\"ok${SUFFIX}@example.com\",\"username\":\"ok${SUFFIX}\",\"password\":\"${OK_PASS}\"}"
check "mật khẩu có dấu 60 byte vẫn đăng ký được → 201" 201

request POST /auth/login "{\"email\":\"ok${SUFFIX}@example.com\",\"password\":\"${OK_PASS}\"}"
check "và đăng nhập được → 200" 200

printf '\n%s─────────────────────────────────────%s\n' "$DIM" "$RESET"
printf 'passed: %s%d%s   failed: %s%d%s\n\n' "$GREEN" "$PASS" "$RESET" "$([ "$FAIL" -gt 0 ] && printf '%s' "$RED")" "$FAIL" "$RESET"

[ "$FAIL" -eq 0 ]
