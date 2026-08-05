# Hướng dẫn test Auth API

Service hiện có 5 endpoint:

| Method | Path             | Auth       | Mô tả                                          |
| ------ | ---------------- | ---------- | ---------------------------------------------- |
| GET    | `/healthz`       | không      | Liveness, không chạm database                   |
| GET    | `/readyz`        | không      | Readiness, ping database                        |
| POST   | `/auth/register` | không      | Tạo tài khoản                                   |
| POST   | `/auth/login`    | không      | Đổi email + password lấy access token           |
| GET    | `/auth/me`       | Bearer JWT | Trả `user_id`, `email` đọc từ claims trong token |

Có 2 cách test, bổ sung cho nhau:

- **Cách 1 — Go test**: nhanh, **không cần Docker, không cần Postgres, không cần chạy server**.
- **Cách 2 — Smoke test**: chạy với server + database thật, kiểm tra luôn cả migration, cấu hình và kết nối.

---

## Dùng Windows / PowerShell?

`make` là công cụ Unix, Windows không có sẵn — nhưng **không cần `make`**, nó chỉ
là shortcut. Bảng đối chiếu:

| Việc cần làm         | macOS / Linux           | Windows (PowerShell 7)          |
| -------------------- | ----------------------- | ------------------------------- |
| Chạy test            | `make test`             | `go test ./... -race -count=1`  |
| Tạo `.env`           | `make setup`            | `.\scripts\setup.ps1`           |
| Chạy service         | `make up`               | `docker compose up -d --build`  |
| Xem log              | `make logs`             | `docker compose logs -f app`    |
| Dừng service         | `make down`             | `docker compose down`           |
| Smoke test           | `./scripts/test_api.sh` | `.\scripts\test_api.ps1`        |

`scripts/test_api.sh` là script bash nên không chạy trực tiếp trong PowerShell —
dùng `scripts/test_api.ps1` thay thế, nội dung kiểm tra y hệt (25 case).

Kiểm tra phiên bản PowerShell (cần 7 trở lên):

```powershell
$PSVersionTable.PSVersion
# thiếu thì: winget install Microsoft.PowerShell
```

Nếu PowerShell chặn chạy script (`cannot be loaded because running scripts is
disabled`), mở quyền cho phiên hiện tại:

```powershell
Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass
```

> Muốn dùng `make` trên Windows thì cài qua `winget install GnuWin32.Make` hoặc
> chạy trong WSL / Git Bash, nhưng hoàn toàn không bắt buộc.

---

## Cách 1 — Go test (không cần database)

```bash
go test ./... -race -count=1   # chạy được trên mọi hệ điều hành
go test ./...                  # gọn hơn khi chạy nhanh
go test ./... -v               # xem từng test case
go test ./test/api/ -v         # chỉ test API
```

Trên macOS/Linux có thể gõ tắt `make test` (tương đương dòng đầu). Windows thì
dùng thẳng lệnh `go test` ở trên.

Kết quả mong đợi:

```
ok  	auth-service/internal/config
ok  	auth-service/pkg/jwt
ok  	auth-service/test/api
```

### Các file test

| File                            | Nội dung                                                        |
| ------------------------------- | --------------------------------------------------------------- |
| `test/api/auth_api_test.go`     | Test HTTP cho cả 5 endpoint qua router thật                      |
| `test/api/fake_repo_test.go`    | `UserRepository` giả lập bằng map trong RAM (thay cho Postgres)  |
| `pkg/jwt/jwt_test.go`           | Ký / verify token, hết hạn, sai secret, `alg=none`, sai issuer   |
| `internal/config/config_test.go`| Đọc biến môi trường, giá trị mặc định, validate                  |
| `scripts/test_api.sh`           | Smoke test 25 case với server thật (bash)                        |
| `scripts/test_api.ps1`          | Bản PowerShell của script trên, cùng 25 case                     |
| `scripts/setup.ps1`             | Bản PowerShell của `make setup` — tạo `.env` + JWT_SECRET        |
| `api/auth.http`                 | Bộ request cho VS Code REST Client / GoLand                      |

Test API dựng đúng chuỗi thật `routes.Setup -> handler -> service -> validate
DTO -> middleware JWT -> pkg/jwt`, **chỉ thay tầng database** bằng map trong
RAM. Nhờ vậy không cần `.env`, không cần Postgres, không cần server đang chạy,
mà vẫn bắt được lỗi ở handler, service, binding và middleware.

`/readyz` không nằm trong Go test vì nó buộc phải ping database thật — case đó
do `scripts/test_api.sh` lo.

### Danh sách case đang phủ

**`POST /auth/register`**
- Đăng ký thành công → 201, `id` là UUID hợp lệ, response không lộ password
- Password lưu dưới dạng bcrypt hash, `status = "active"`
- Email được hạ về chữ thường trước khi lưu; đăng ký lại bằng chữ HOA → 409
- Email trùng → 409 `email already registered`
- Username trùng → 409 `username already taken`
- Thua unique index do race (2 request cùng lúc) → vẫn 409, không phải 500
- 11 case validate → 400: body rỗng, JSON hỏng, thiếu từng field, email sai
  định dạng, username < 3 ký tự / có ký tự không phải alphanum / > 100 ký tự,
  password < 8 ký tự / > 72 ký tự (giới hạn của bcrypt)
- Database chết → 500 `internal server error`, **không** lộ lỗi driver ra client

**`POST /auth/login`**
- Đăng nhập đúng → 200, `token_type = Bearer`, `expires_in` khớp `JWT_ACCESS_EXPIRE`,
  claims trong token khớp user
- Đổi `JWT_ACCESS_EXPIRE` thì cả `expires_in` lẫn `exp` trong token đổi theo
  (đảm bảo TTL không còn bị hardcode trong `pkg/jwt`)
- Sai mật khẩu → 401 `invalid email or password`
- Email không tồn tại → 401 với **response giống hệt** case sai mật khẩu
  (không để lộ email nào đã đăng ký)
- Email viết hoa vẫn đăng nhập được
- Tài khoản `status != "active"` → 403 `account is not active`, không cấp token
- 5 case validate → 400
- Database chết → 500

**`GET /auth/me`**
- Token hợp lệ → 200, `user_id` khớp id lúc register
- Không có header `Authorization` → 401 `missing authorization header`
- Thiếu prefix `Bearer ` / sai scheme (`Basic`) / viết thường (`bearer`) → 401 `invalid authorization format`
- Token rác, token rỗng, token ký bằng secret khác, token bị sửa payload → 401 `invalid token`
- Token hết hạn → 401
- Token có issuer khác → 401
- Token `alg=none` → 401 (chặn tấn công algorithm confusion ngay ở tầng HTTP)

**Health probe và routing**
- `/healthz` → 200 kể cả khi không có database
- `/healthz` **không** nằm sau middleware auth (nếu không orchestrator sẽ không probe được)
- Route/method chưa tồn tại (`/auth/refresh`, `/auth/logout`, `GET /auth/login`…) → 404/405

**Luồng đầy đủ**
- register → login → gọi `/auth/me` bằng token vừa nhận, `user_id` khớp nhau

### Chạy một test cụ thể

```bash
go test ./test/api/ -run TestLogin_Success -v
go test ./test/api/ -run 'TestMe_' -v
go test ./... -count=1        # bỏ qua cache, chạy lại thật
go test ./... -race           # kiểm tra data race
go test ./... -cover          # xem độ phủ
```

---

## Cách 2 — Smoke test bằng curl (server + database thật)

### Bước 1 — Chạy service

**Windows (PowerShell):**

```powershell
.\scripts\setup.ps1              # tạo .env kèm JWT_SECRET ngẫu nhiên (chỉ lần đầu)
docker compose up -d --build     # chạy postgres + app
docker compose logs -f app       # xem log
```

**macOS / Linux:**

```bash
make setup   # tạo .env từ .env.example kèm JWT_SECRET ngẫu nhiên (chỉ lần đầu)
make up      # build image và chạy postgres + app
make logs    # xem log
```

Log báo sẵn sàng:

```
auth-service listening on :8081 (env=development)
```

Muốn chạy Go trực tiếp trên máy thay vì qua Docker (cần sẵn một Postgres) thì
sửa `DB_HOST` trong `.env` từ `postgres` thành `localhost` rồi
`go run ./cmd/server`.

### Bước 2 — Chạy script test

**Windows (PowerShell):**

```powershell
.\scripts\test_api.ps1
.\scripts\test_api.ps1 -BaseUrl http://localhost:8080    # đổi cổng
```

**macOS / Linux:**

```bash
chmod +x scripts/test_api.sh     # chỉ cần lần đầu
./scripts/test_api.sh
BASE_URL=http://localhost:8080 ./scripts/test_api.sh     # đổi cổng
```

Kết quả:

```
Auth API smoke test  →  http://localhost:8081
test user: smoke178592641928449@example.com

Health probes
  ✓ [200] liveness /healthz → 200
  ✓ [200] readiness /readyz → 200 (database sống)

POST /auth/register
  ✓ [201] đăng ký user mới → 201
  ✓ [409] email trùng → 409
  ✓ [409] username trùng → 409
  ✓ [409] email viết hoa vẫn là trùng → 409
  ✓ [400] email sai định dạng → 400
  ✓ [400] password dưới 8 ký tự → 400
  ✓ [400] username không alphanum → 400
  ✓ [400] JSON hỏng → 400

POST /auth/login
  ✓ [401] sai mật khẩu → 401
  ✓ [401] email không tồn tại → 401
  ✓ [400] email sai định dạng → 400
  ✓ [400] thiếu password → 400
  ✓ [200] đăng nhập đúng → 200
  ✓ login trả access_token eyJhbGciOiJIUzI1NiIsInR5…
  ✓ token_type = Bearer
  ✓ expires_in = 900s (15 phút, theo JWT_ACCESS_EXPIRE)

GET /auth/me
  ✓ [401] không có Authorization → 401
  ✓ [401] thiếu prefix Bearer → 401
  ✓ [401] sai scheme → 401
  ✓ [401] token rác → 401
  ✓ [401] token bị sửa → 401
  ✓ [200] token hợp lệ → 200
  ✓ user_id khớp với lúc register (4f1c3cd8-...)

─────────────────────────────────────
passed: 25   failed: 0
```

(Bản PowerShell in `OK` / `FAIL` thay cho `✓` / `✗`, còn lại giống hệt.)

Script tự sinh email/username ngẫu nhiên theo timestamp nên **chạy lại bao nhiêu
lần cũng được**, không dính lỗi trùng. Exit code `0` nếu tất cả pass, `1` nếu có
case fail — gắn thẳng vào CI được.

> Lưu ý: username phải là **alphanum** (binding `alphanum`), nên script dùng
> `smoke<timestamp><pid>`, không có dấu gạch ngang.

### Test tay bằng curl

```bash
# 1. Đăng ký
curl -i -X POST http://localhost:8081/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"dev@example.com","username":"devuser","password":"Secret123!"}'

# 2. Đăng nhập, lưu token vào biến
TOKEN=$(curl -s -X POST http://localhost:8081/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"dev@example.com","password":"Secret123!"}' | jq -r .access_token)

echo "$TOKEN"

# 3. Gọi route cần token
curl -i http://localhost:8081/auth/me -H "Authorization: Bearer $TOKEN"
```

### Test bằng VS Code / GoLand

Mở `api/auth.http`, bấm **Send Request** trên từng block. Request `login` tự lưu
token vào biến `{{token}}` cho các request phía sau dùng lại.

- VS Code: cài extension **REST Client** (`humao.rest-client`)
- GoLand / IntelliJ: hỗ trợ sẵn, không cần cài gì

### Kiểm tra dữ liệu trong database

```bash
docker compose exec postgres psql -U postgres -d auth_db \
  -c 'SELECT id, email, username, status, created_at FROM auth.users ORDER BY created_at DESC LIMIT 5;'
```

---

## Xử lý lỗi thường gặp

| Triệu chứng                                   | Nguyên nhân / cách sửa                                                    |
| --------------------------------------------- | ------------------------------------------------------------------------- |
| `make: The term 'make' is not recognized`     | Windows không có `make` — xem bảng đối chiếu lệnh ở đầu tài liệu           |
| `running scripts is disabled on this system`  | `Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass`               |
| `.ps1` báo cần PowerShell 7                   | `winget install Microsoft.PowerShell`, rồi chạy bằng `pwsh` chứ không phải `powershell` |
| `JWT_SECRET is not set`                       | Chạy `.\scripts\setup.ps1` (hoặc `make setup`), rồi `docker compose up`    |
| `JWT_SECRET is too short`                     | Secret phải tối thiểu 32 ký tự: `openssl rand -base64 48`                  |
| `requires go >= 1.25`                         | Cần Go 1.25. Go từ 1.21 tự tải toolchain nếu `go env GOTOOLCHAIN` = `auto` |
| Script báo `Không kết nối được`               | Server chưa chạy hoặc sai cổng — dùng `BASE_URL=...`                        |
| `/readyz` trả 503                             | App sống nhưng database không trả lời — xem `make logs`                    |
| Đăng ký trả 400 mà không rõ lý do             | Đọc field `error`, nó nói rõ binding tag nào fail                          |
| Đăng ký trả 409                               | Email hoặc username đã tồn tại — đổi giá trị khác                          |
| `/auth/me` trả 401 dù token vừa lấy           | `JWT_SECRET` bị đổi sau khi token được cấp → login lại                     |
| `/auth/me` trả 401 sau 15 phút                | Đúng thiết kế, token hết hạn theo `JWT_ACCESS_EXPIRE` → login lại          |

---

## Ghi nhận từ quá trình viết test

Những điểm dưới đây **không phải bug làm test fail** — test đang phản ánh đúng
hành vi hiện tại. Ghi lại để cân nhắc xử lý sau:

1. **Email có khoảng trắng thừa bị chặn ở tầng binding.** `normalizeEmail` có
   `strings.TrimSpace`, nhưng tag `binding:"required,email"` chạy trước và loại
   luôn `" me@example.com "` với 400. Nghĩa là phần trim không bao giờ có tác
   dụng qua HTTP, và người dùng copy-paste email dính dấu cách sẽ bị từ chối
   thay vì được đăng nhập. Nếu muốn chấp nhận, phải trim trước khi validate.
   Xem `TestEmailWithSurroundingWhitespaceIsRejected`.

2. **`/auth/me` chỉ đọc claims, không tra lại database.** Sau khi một tài khoản
   bị khoá (`status != "active"`) hoặc xoá, token đã cấp vẫn dùng được cho tới
   khi hết hạn (mặc định 15 phút). `Login` có chặn tài khoản không active, còn
   `/auth/me` thì không.

3. **Register để lộ email/username đã tồn tại.** `Login` cố tình trả cùng một
   message cho "sai email" và "sai mật khẩu" để chống dò tài khoản, nhưng
   `Register` lại trả 409 `email already registered` — vẫn dò được danh sách
   email đã đăng ký qua endpoint này.

4. **Chưa có rate limit ở `/auth/login`.** Không có gì cản việc thử mật khẩu
   liên tục; bcrypt làm chậm nhưng không thay thế được rate limit.

5. **Chưa có refresh token.** Model `RefreshToken` đã được migrate và
   `JWT_REFRESH_EXPIRE` đã đọc được từ config, nhưng chưa có endpoint nào dùng.

6. **`LastLoginAt` không được cập nhật** khi đăng nhập thành công.

7. **OAuth chưa có gì.** Model `OAuthIdentity` và biến `GITHUB_*` / `GITLAB_*`
   đã sẵn sàng nhưng chưa có handler/service, nên chưa có test cho phần này.
