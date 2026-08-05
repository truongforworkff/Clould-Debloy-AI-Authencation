# Hướng dẫn test Auth API

Tài liệu này tự đứng một mình: từ chuẩn bị, chạy service, tới chạy test. Toàn bộ
dùng `docker compose` và `go`, không cần `make`.

Lệnh viết cho Windows / PowerShell. Chỗ nào macOS và Linux khác thì ghi kèm.

Mọi lệnh chạy từ thư mục gốc của repo.

---

## Service có gì

| Method | Path                    | Cần token  | Mô tả                                        |
| ------ | ----------------------- | ---------- | -------------------------------------------- |
| GET    | `/healthz`              | không      | Liveness, không chạm database                 |
| GET    | `/readyz`               | không      | Readiness, ping database                      |
| POST   | `/auth/register`        | không      | Tạo tài khoản                                 |
| POST   | `/auth/login`           | không      | Đổi email + password lấy cặp token            |
| POST   | `/auth/refresh`         | không      | Đổi refresh token lấy cặp token mới           |
| GET    | `/auth/me`              | Bearer JWT | Hồ sơ, đọc từ database                        |
| PATCH  | `/auth/me`              | Bearer JWT | Sửa `full_name`, `avatar_url`                 |
| POST   | `/auth/change-password` | Bearer JWT | Đổi mật khẩu, thu hồi mọi phiên               |
| POST   | `/auth/logout`          | Bearer JWT | Kết thúc một phiên                            |
| POST   | `/auth/logout-all`      | Bearer JWT | Kết thúc mọi phiên của tài khoản              |

`/auth/refresh` cố tình không cần access token: người dùng gọi nó đúng vào lúc
access token đã hết hạn, đòi token ở đây thì endpoint vô dụng. Refresh token
trong body chính là thứ xác thực.

Mã trả về:

| Tình huống                              | Mã  |
| --------------------------------------- | --- |
| Đăng ký thành công                      | 201 |
| Dữ liệu không hợp lệ                    | 400 |
| Sai email hoặc sai mật khẩu             | 401 |
| Thiếu token, token hỏng hoặc hết hạn    | 401 |
| Tài khoản bị khoá (`status != active`)  | 403 |
| Email hoặc username đã tồn tại          | 409 |
| Lỗi phía server hoặc database           | 500 |

---

## 1. Tạo file `.env`

```powershell
.\scripts\setup.ps1
```

Trên macOS và Linux:

```bash
cp .env.example .env
sed -i.bak "s|^JWT_SECRET=.*|JWT_SECRET=$(openssl rand -base64 48 | tr -d '\n')|" .env && rm -f .env.bak
```

Script tạo `.env` từ `.env.example` và điền sẵn một `JWT_SECRET` ngẫu nhiên 64
ký tự. Chạy lại lần nữa sẽ không ghi đè file đang có; muốn tạo lại kèm secret
mới thì thêm `-Force`.

Bắt buộc làm bước này trước. `JWT_SECRET` không có giá trị mặc định — service từ
chối khởi động nếu thiếu, và `docker compose` cũng báo lỗi ngay. Đây là chủ ý:
một khoá ký mặc định sẽ khiến mọi bản triển khai đều giả mạo token được.

Nếu PowerShell chặn chạy script:

```powershell
Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass
```

Lệnh này chỉ mở quyền cho cửa sổ hiện tại, đóng đi là hết hiệu lực.

---

## 2. Tầng 1 — Go test, không cần bật gì cả

```powershell
go test ./... -count=1
```

Không cần Docker, không cần database, không cần server. Chạy khoảng 25 giây.

Kết quả mong đợi:

```
ok  	auth-service/internal/config
ok  	auth-service/pkg/jwt
ok  	auth-service/test/api
```

Các dòng `? [no test files]` không phải lỗi, chỉ là package đó không có file
`_test.go` đặt cùng thư mục. `internal/handler`, `internal/service`,
`internal/routes` và `internal/middleware` vẫn được test đầy đủ, nhưng test nằm
ở `test/api` để đi qua đúng đường HTTP mà client thật đi.

Trên macOS và Linux có thể thêm `-race`:

```bash
go test ./... -race -count=1
```

Trên Windows thì không, trừ khi đã cài sẵn trình biên dịch C — race detector cần
cgo, mà cgo cần gcc. Bỏ `-race` không mất case nào, toàn bộ test vẫn chạy đủ.

Xem chi tiết từng case:

```powershell
go test ./... -v
```

Chạy một test cụ thể:

```powershell
go test ./test/api/ -run TestLogin_Success -v
```

Chạy cả nhóm:

```powershell
go test ./test/api/ -run "TestMe_" -v
```

Xem độ phủ:

```powershell
go test ./... -cover
```

---

## 3. Tầng 2 — Smoke test với server thật

Tầng này cần service đang chạy. Bật bằng Docker.

### Bật service

```powershell
docker compose up -d --build
```

Build image của app rồi chạy hai container: PostgreSQL và app. App chỉ khởi động
sau khi database vượt qua healthcheck.

```powershell
docker compose logs -f app
```

Xem log. `Ctrl+C` để thoát khỏi log, container vẫn chạy tiếp.

Sẵn sàng khi log hiện hai dòng:

```
postgres connected (postgres:5432/auth_db)
auth-service listening on :8081 (env=development)
```

Kiểm tra nhanh:

```powershell
curl.exe http://localhost:8081/healthz
curl.exe http://localhost:8081/readyz
```

Mong đợi `{"status":"ok"}` và `{"status":"ok","database":"up"}`.

`/healthz` chỉ báo tiến trình còn sống, cố tình không chạm database. `/readyz`
mới thật sự ping database — trả 503 nghĩa là app sống nhưng không nói chuyện
được với database.

Phải gõ `curl.exe` chứ không phải `curl`. Trong PowerShell, `curl` là alias của
`Invoke-WebRequest` và không hiểu các cờ kiểu `-X`, `-d`.

### Chạy script test

```powershell
.\scripts\test_api.ps1
```

Trên macOS và Linux:

```bash
chmod +x scripts/test_api.sh
./scripts/test_api.sh
```

61 case gọi HTTP thật vào server thật, đi qua database thật.

Kết quả:

```
Auth API smoke test  ->  http://localhost:8081

Health probes
  OK [200] liveness /healthz -> 200
  OK [200] readiness /readyz -> 200 (database song)

POST /auth/register
  OK [201] dang ky user moi -> 201
  OK [409] email trung -> 409
  OK [409] username trung -> 409
  ... 5 case validate nua

POST /auth/login
  OK [200] dang nhap dung -> 200
  OK login tra access_token eyJhbGciOiJIUzI1NiIsInR5...
  OK login tra refresh_token tKy-5vL-LzQPO3Lh...
  OK refresh_token la chuoi mo (khong phai JWT) nen thu hoi duoc
  OK expires_in = 900s (15 phut, theo JWT_ACCESS_EXPIRE)
  OK refresh_expires_in = 604800s (168 gio)
  ... 4 case that bai nua

GET /auth/me
  OK [200] token hop le -> 200
  OK id khop voi luc register (7503bed8-...)
  OK last_login_at duoc ghi khi dang nhap
  ... 5 case tu choi token xau

POST /auth/refresh
  OK [200] doi refresh token -> 200
  OK refresh token duoc xoay vong (khac token cu)
  OK [401] dung lai token cu -> 401
  OK [401] token xoay vong cung chet sau khi phat hien tai su dung -> 401
  OK [401] refresh token la -> 401
  OK [400] thieu refresh_token -> 400

PATCH /auth/me
  OK [200] cap nhat full_name -> 200
  OK full_name da duoc luu
  OK full_name khong bi xoa khi chi gui avatar_url
  OK PATCH /auth/me khong doi duoc email
  OK [401] PATCH khong co token -> 401

POST /auth/logout
  OK [200] logout -> 200
  OK [401] refresh token sau logout -> 401
  OK [200] logout lai lan nua van 200 (idempotent)
  OK [401] logout khong co access token -> 401

POST /auth/change-password
  OK [401] sai mat khau hien tai -> 401
  OK [200] doi mat khau -> 200
  OK [401] phien thiet bi khac bi cat -> 401
  OK [401] mat khau cu khong dung duoc nua -> 401
  OK [200] dang nhap bang mat khau moi -> 200

POST /auth/logout-all
  OK [200] logout-all -> 200
  OK [401] phien 1 bi cat -> 401
  OK [401] phien 2 bi cat -> 401

Dong thoi va bien (chay tren PostgreSQL that)
  OK 8 request refresh song song: dung 1 cai thanh cong
  OK chi co toi da 1 refresh token moi duoc cap
  OK [401] token da tieu khong dung lai duoc -> 401
  OK [400] mat khau 72 ky tu tieng Viet (120 byte) -> 400 chu khong phai 500
  OK [201] mat khau co dau 60 byte van dang ky duoc -> 201
  OK [200] va dang nhap duoc -> 200

-------------------------------------
passed: 61   failed: 0
```

Script tự sinh email và username ngẫu nhiên theo timestamp nên chạy lại bao
nhiêu lần cũng được, không dính lỗi trùng. Exit code 0 nếu tất cả pass, 1 nếu có
case fail, gắn thẳng vào CI được.

Đổi cổng:

```powershell
.\scripts\test_api.ps1 -BaseUrl http://localhost:8080
```

Bản bash dùng biến môi trường:

```bash
BASE_URL=http://localhost:8080 ./scripts/test_api.sh
```

### Các lệnh Docker khác

```powershell
docker compose ps
docker compose restart app
docker compose down
docker compose down -v
```

Lần lượt: xem trạng thái, khởi động lại app, dừng toàn bộ, dừng và xoá luôn
volume dữ liệu của database.

Muốn sửa code rồi chạy lại nhanh mà không build lại image thì chỉ bật database:

```powershell
docker compose up -d postgres
```

Rồi sửa `DB_HOST` trong `.env` từ `postgres` thành `localhost` và chạy:

```powershell
go run ./cmd/server
```

`postgres` là tên service trong mạng nội bộ của Docker, chỉ có ý nghĩa với
container. App chạy ngoài máy phải trỏ về `localhost`. Đây là lỗi hay gặp nhất
khi chạy kiểu này.

---

## 4. Tầng 3 — Gọi tay

```powershell
$body = @{ email='dev@example.com'; username='devuser'; password='Secret123!' } | ConvertTo-Json

Invoke-RestMethod -Method Post -Uri http://localhost:8081/auth/register -ContentType 'application/json' -Body $body
```

Đăng ký tài khoản.

```powershell
$login = Invoke-RestMethod -Method Post -Uri http://localhost:8081/auth/login -ContentType 'application/json' -Body (@{ email='dev@example.com'; password='Secret123!' } | ConvertTo-Json)

$login.access_token
```

Đăng nhập và xem token nhận được.

```powershell
Invoke-RestMethod -Uri http://localhost:8081/auth/me -Headers @{ Authorization = "Bearer $($login.access_token)" }
```

Gọi endpoint cần token.

Trên macOS và Linux:

```bash
curl -X POST http://localhost:8081/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"dev@example.com","username":"devuser","password":"Secret123!"}'

TOKEN=$(curl -s -X POST http://localhost:8081/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"dev@example.com","password":"Secret123!"}' | jq -r .access_token)

curl http://localhost:8081/auth/me -H "Authorization: Bearer $TOKEN"
```

Ràng buộc khi đăng ký, sai một trong các điều này là 400:

- `email` đúng định dạng, tối đa 255 ký tự, không có khoảng trắng thừa ở hai đầu
- `username` chỉ gồm chữ và số, từ 3 đến 100 ký tự, không dấu gạch ngang
- `password` từ 8 đến 72 ký tự

Trùng `email` hoặc `username` thì trả 409, không phải 400.

Xem dữ liệu đã vào database:

```powershell
docker compose exec postgres psql -U postgres -d auth_db -c "SELECT id, email, username, status, created_at FROM auth.users ORDER BY created_at DESC LIMIT 5;"
```

### Bộ request sẵn cho IDE

Mở `api/auth.http` trong VS Code (cần extension **REST Client**) hoặc GoLand,
bấm **Send Request** ở từng block. Request login tự lưu token cho các request
phía sau dùng lại.

---

## 5. Các file test

| File                             | Nội dung                                                       |
| -------------------------------- | -------------------------------------------------------------- |
| `test/api/auth_api_test.go`      | Test HTTP cho register, login, me, health, routing              |
| `test/api/session_api_test.go`   | Refresh token, xoay vòng, phát hiện tái sử dụng, logout         |
| `test/api/profile_api_test.go`   | Sửa hồ sơ, đổi mật khẩu, `last_login_at`                        |
| `test/api/fake_repo_test.go`     | `UserRepository` giả lập bằng map trong RAM, thay cho Postgres  |
| `test/api/fake_refresh_repo_test.go` | `RefreshTokenRepository` giả lập                            |
| `pkg/token/opaque_test.go`       | Sinh và băm refresh token: độ dài, ngẫu nhiên, không lộ token   |
| `pkg/jwt/jwt_test.go`            | Ký và verify token, hết hạn, sai secret, `alg=none`, sai issuer |
| `internal/config/config_test.go` | Đọc biến môi trường, giá trị mặc định, validate                 |
| `scripts/test_api.sh`            | Smoke test 61 case với server thật, bản bash                    |
| `scripts/test_api.ps1`           | Smoke test 61 case với server thật, bản PowerShell              |
| `api/auth.http`                  | Bộ request cho VS Code REST Client hoặc GoLand                  |
| `docs/TEST-CASES.md`             | 62 test case thủ công có mã số, kèm bảng ghi kết quả            |

---

## 6. Ranh giới giữa tầng 1 và tầng 2

**Tầng 1** dựng router thật và chạy qua đúng chuỗi
`routes.Setup → handler → service → validate DTO → middleware JWT → pkg/jwt`,
chỉ thay tầng database bằng map trong RAM.

Nhờ vậy nó chạy trong 25 giây, không cần hạ tầng gì, và bắt được mọi lỗi ở tầng
HTTP, ràng buộc dữ liệu và xác thực token.

Nhưng cần nói rõ nó **không** chứng minh được:

- `AutoMigrate` tạo ra schema đúng như model mong đợi
- Unique index trên `email` và `username` thật sự tồn tại và chặn trùng
- GORM dịch được lỗi 23505 của Postgres thành `gorm.ErrDuplicatedKey` — mà
  `authService.Register` lại đang dựa đúng vào phép dịch này để trả 409
- `BeforeCreate` sinh UUID đúng khi đi qua GORM
- Dữ liệu thật sự ghi xuống đĩa và đọc lại được

Map trong RAM đang *mô phỏng* những hành vi đó, tức là đang giả định chúng đúng.

**Tầng 2** là tầng duy nhất hiện tại kiểm chứng phần trên, vì nó gọi HTTP thật
vào server thật đi qua PostgreSQL thật. Đổi lại nó cần service đang chạy.

Có một nhóm case chỉ tầng 2 làm được, nằm ở cuối script: bắn 8 request
`/auth/refresh` **song song** với cùng một token. Việc chỉ đúng một request
thắng phụ thuộc vào việc Postgres đánh giá `WHERE revoked = false` và ghi trong
cùng một câu `UPDATE`. Test Go dùng map trong RAM nên chỉ *mô phỏng* đảm bảo
đó bằng mutex — không chứng minh được Postgres thật hành xử như vậy.

Hai tầng bù cho nhau, không thay thế nhau. Sửa code xong chạy tầng 1 cho nhanh;
trước khi push hoặc sau khi đổi model, migration, cấu hình thì chạy thêm tầng 2.

Vẫn còn một khoảng trống chưa ai lấp: chưa có test Go nào chạy trực tiếp trên
Postgres thật, nên chưa kiểm được tình huống nhiều request đăng ký cùng email
chạy **đồng thời**. Smoke test chạy tuần tự nên không dựng được tình huống đó.

---

## 7. Danh sách case đang phủ

### `POST /auth/register`

- Đăng ký thành công trả 201, `id` là UUID hợp lệ, response không chứa password
- Password lưu dưới dạng bcrypt hash, `status` là `active`
- Email được hạ về chữ thường trước khi lưu; đăng ký lại bằng chữ HOA trả 409
- Email trùng trả 409 `email already registered`
- Username trùng trả 409 `username already taken`
- Thua unique index do hai request chạy song song vẫn trả 409, không phải 500
- 11 case validate trả 400: body rỗng, JSON hỏng, thiếu từng field, email sai
  định dạng, username dưới 3 ký tự hoặc có ký tự không phải chữ và số hoặc quá
  100 ký tự, password dưới 8 ký tự hoặc quá 72 ký tự
- **Mật khẩu quá 72 byte trả 400, không phải 500**: ràng buộc `max=72` đếm ký
  tự còn bcrypt giới hạn byte, nên mật khẩu tiếng Việt 72 ký tự (120 byte) từng
  lọt validate rồi vỡ ở tầng băm. Mật khẩu có dấu trong giới hạn vẫn dùng được
  bình thường
- Database chết trả 500 `internal server error`, không lộ lỗi driver ra client

### `POST /auth/login`

- Đăng nhập đúng trả 200, `token_type` là `Bearer`, `expires_in` khớp
  `JWT_ACCESS_EXPIRE`, claims trong token khớp user
- Đổi `JWT_ACCESS_EXPIRE` thì cả `expires_in` lẫn `exp` trong token đổi theo
- Sai mật khẩu trả 401 `invalid email or password`
- Email không tồn tại trả 401 với response giống hệt case sai mật khẩu, không
  để lộ email nào đã đăng ký
- Email viết hoa vẫn đăng nhập được
- Tài khoản `status` khác `active` trả 403, không cấp token
- 5 case validate trả 400
- Database chết trả 500

### `GET /auth/me`

- Token hợp lệ trả 200, `id` khớp id lúc register, kèm `username`, `status`,
  `last_login_at`, `created_at`
- Thiếu header `Authorization` trả 401 `missing authorization header`
- Thiếu prefix `Bearer `, sai scheme `Basic`, viết thường `bearer` trả 401
  `invalid authorization format`
- Token rác, token rỗng, token ký bằng secret khác, token bị sửa payload trả 401
- Token hết hạn trả 401
- Token có issuer khác trả 401
- Token `alg=none` trả 401, chặn tấn công algorithm confusion ngay tầng HTTP
- Hồ sơ đọc từ database: tài khoản bị khoá **sau khi** token được cấp trả 403
  ngay lập tức, không đợi token hết hạn
- Tài khoản đã bị xoá trả 401 `user no longer exists`

### `POST /auth/refresh`

- Đổi token thành công trả 200 kèm cặp token mới
- **Nhiều request đồng thời với cùng một token**: đúng một cái được 200, phần
  còn lại 401, và chỉ còn tối đa một phiên sống. Test ép mọi request đọc dòng
  token trước khi có request nào ghi, nên bắt lỗi một cách tất định chứ không
  phụ thuộc lịch trình goroutine
- Refresh token được xoay vòng: token cũ bị thu hồi ngay, dùng lại trả 401
- **Phát hiện tái sử dụng**: dùng lại token đã tiêu thì *mọi* phiên của tài
  khoản bị thu hồi, kể cả phiên trên thiết bị khác chưa từng bị đụng tới
- Token hết hạn, token lạ, token đã thu hồi đều trả cùng một message
- Tài khoản bị khoá trả 403, không cấp token mới
- Không cần access token — có access token hay không đều gọi được
- 3 case validate trả 400
- Database chết trả 500

### `POST /auth/logout` và `/auth/logout-all`

- Logout thu hồi đúng refresh token gửi kèm, refresh sau đó trả 401
- Logout trên thiết bị này **không** cắt phiên trên thiết bị khác
- Không thu hồi được refresh token của người khác, dù đang cầm access token hợp lệ
- Idempotent: gọi lại lần hai vẫn 200
- Token lạ vẫn trả 200, không để lộ token nào từng tồn tại
- Cả hai đều đòi access token
- `logout-all` cắt mọi phiên của chính người gọi, không đụng tài khoản khác
- Ghi nhận giới hạn: access token đã cấp vẫn sống tới khi hết hạn sau logout,
  vì JWT là stateless — xem `TestLogoutDoesNotKillTheAccessToken`

### `PATCH /auth/me`

- Cập nhật `full_name`, `avatar_url` và lưu xuống storage
- Field không gửi thì giữ nguyên; gửi `""` thì xoá
- Cắt khoảng trắng thừa hai đầu
- Không đổi được `email`, `username`, `status`, `id` qua endpoint này
- 3 case validate trả 400, thiếu token trả 401, tài khoản bị khoá trả 403

### `POST /auth/change-password`

- Đổi thành công: mật khẩu mới đăng nhập được, mật khẩu cũ trả 401
- Thu hồi **mọi** phiên, kể cả phiên vừa dùng để đổi
- Sai mật khẩu hiện tại trả 401 và **không** cắt phiên nào
- 6 case validate trả 400, thiếu token trả 401
- Database chết trả 500

### `pkg/token`

- Hash trả về khớp `Hash(raw)`, và không chứa token gốc
- Hash là SHA-256 hex 64 ký tự, tất định để tra cứu được bằng index
- Token mang đúng 32 byte ngẫu nhiên, base64url an toàn cho URL
- 1000 lần sinh không trùng nhau

### `LastLoginAt`

- Null trước lần đăng nhập đầu, được ghi sau khi đăng nhập
- Không lùi về quá khứ ở lần đăng nhập sau

### Health probe và routing

- `/healthz` trả 200 kể cả khi không có database
- `/healthz` không nằm sau middleware auth, nếu không orchestrator sẽ không
  probe được
- Route và method chưa tồn tại trả 404 hoặc 405

### Luồng đầy đủ

- register → login → đọc hồ sơ → sửa hồ sơ → refresh → logout → xác nhận phiên
  đã chết thật

---

## 8. Lỗi thường gặp

| Báo lỗi                                      | Nguyên nhân và cách xử lý                                                  |
| -------------------------------------------- | -------------------------------------------------------------------------- |
| `-race requires cgo`                         | Bỏ `-race`, chạy `go test ./... -count=1`                                   |
| `JWT_SECRET is not set`                      | Chưa chạy `.\scripts\setup.ps1`                                             |
| `JWT_SECRET is too short`                    | Secret phải từ 32 ký tự trở lên                                             |
| `running scripts is disabled on this system` | Chạy `Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass`           |
| Script báo không kết nối được                | Service chưa chạy, hoặc sai cổng. Dùng `-BaseUrl` để đổi                     |
| `postgres not ready (attempt 1/10)`          | Database chưa lên. App tự thử lại 10 lần, mỗi lần cách 2 giây               |
| Chạy `go run` không nối được database        | `DB_HOST` trong `.env` vẫn là `postgres`, phải đổi thành `localhost`        |
| `port is already allocated`                  | Cổng 8081 hoặc 5432 đang bị chiếm. Đổi `APP_PORT` hoặc `DB_PORT` trong `.env` |
| `/readyz` trả 503                            | App sống nhưng database không trả lời. Xem `docker compose logs postgres`   |
| `curl: -X is not recognized`                 | Dùng `curl.exe` thay cho `curl`, hoặc dùng `Invoke-RestMethod`              |
| Đăng ký trả 400 không rõ lý do               | Đọc field `error` trong response, nó nói rõ ràng buộc nào không thoả        |
| Đăng ký trả 409                              | Email hoặc username đã tồn tại. Đổi giá trị khác                            |
| `/auth/me` trả 401 dù token vừa lấy          | `JWT_SECRET` đã đổi sau khi token được cấp. Đăng nhập lại                   |
| `/auth/me` trả 401 sau 15 phút               | Đúng thiết kế. Token hết hạn theo `JWT_ACCESS_EXPIRE`. Đăng nhập lại        |

---

## 9. Ghi nhận từ quá trình viết test

Những điểm dưới đây không làm test fail — test đang phản ánh đúng hành vi hiện
tại. Ghi lại để cân nhắc xử lý sau.

**1. Email có khoảng trắng thừa bị chặn ở tầng binding.**

`normalizeEmail` có `strings.TrimSpace`, nhưng tag `binding:"required,email"`
chạy trước và loại luôn `" me@example.com "` với 400. Nghĩa là phần trim không
bao giờ có tác dụng qua HTTP, và người dùng copy-paste email dính dấu cách sẽ bị
từ chối thay vì được đăng nhập. Muốn chấp nhận thì phải trim trước khi validate.
Xem `TestEmailWithSurroundingWhitespaceIsRejected`.

**2. Register để lộ email và username đã tồn tại.**

`Login` cố tình trả cùng một message cho "sai email" và "sai mật khẩu" để chống
dò tài khoản, nhưng `Register` lại trả 409 `email already registered` — vẫn dò
được danh sách email đã đăng ký qua endpoint này.

**3. Chưa có rate limit ở `/auth/login`.**

Không có gì cản việc thử mật khẩu liên tục. bcrypt làm chậm nhưng không thay thế
được rate limit.

**4. Access token không thu hồi được.**

Logout và đổi mật khẩu thu hồi refresh token, nhưng access token đã cấp vẫn sống
tới khi hết hạn vì JWT là stateless. Trong khoảng đó (mặc định 15 phút) nó vẫn
gọi được các endpoint cần token. Muốn cắt ngay thì phải thêm deny-list hoặc tra
database mỗi request — cả hai đều đánh đổi hiệu năng. Hiện `/auth/me`,
`PATCH /auth/me` và `/auth/change-password` **có** tra database nên tài khoản bị
khoá bị chặn ngay; các endpoint chỉ đọc claims thì không.

**5. Refresh token hết hạn không được dọn.**

`RefreshTokenRepository.DeleteExpired` đã có nhưng chưa được gọi ở đâu. Bảng
`auth.refresh_tokens` sẽ phình dần. Cần một job định kỳ.

**6. OAuth chưa có gì.**

Model `OAuthIdentity` và các biến `GITHUB_*`, `GITLAB_*` đã sẵn sàng nhưng chưa
có handler hay service, nên chưa có test cho phần này.
