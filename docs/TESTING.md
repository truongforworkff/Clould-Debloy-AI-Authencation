# Hướng dẫn test Auth API

Tài liệu này tự đứng một mình: từ chuẩn bị, chạy service, tới chạy test. Toàn bộ
dùng `docker compose` và `go`, không cần `make`.

Lệnh viết cho Windows / PowerShell. Chỗ nào macOS và Linux khác thì ghi kèm.

Mọi lệnh chạy từ thư mục gốc của repo.

---

## Service có gì

| Method | Path             | Cần token  | Mô tả                                     |
| ------ | ---------------- | ---------- | ----------------------------------------- |
| GET    | `/healthz`       | không      | Liveness, không chạm database              |
| GET    | `/readyz`        | không      | Readiness, ping database                   |
| POST   | `/auth/register` | không      | Tạo tài khoản                              |
| POST   | `/auth/login`    | không      | Đổi email + password lấy access token      |
| GET    | `/auth/me`       | Bearer JWT | Trả `user_id`, `email` đọc từ claims        |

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

25 case gọi HTTP thật vào server thật, đi qua database thật.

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
  OK [409] email viet hoa van la trung -> 409
  OK [400] email sai dinh dang -> 400
  OK [400] password duoi 8 ky tu -> 400
  OK [400] username khong alphanum -> 400
  OK [400] JSON hong -> 400

POST /auth/login
  OK [401] sai mat khau -> 401
  OK [401] email khong ton tai -> 401
  OK [400] email sai dinh dang -> 400
  OK [400] thieu password -> 400
  OK [200] dang nhap dung -> 200
  OK login tra access_token eyJhbGciOiJIUzI1NiIsInR5...
  OK token_type = Bearer
  OK expires_in = 900s (15 phut, theo JWT_ACCESS_EXPIRE)

GET /auth/me
  OK [401] khong co Authorization -> 401
  OK [401] thieu prefix Bearer -> 401
  OK [401] sai scheme -> 401
  OK [401] token rac -> 401
  OK [401] token bi sua -> 401
  OK [200] token hop le -> 200
  OK user_id khop voi luc register (f23e5bdf-...)

-------------------------------------
passed: 25   failed: 0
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
| `test/api/auth_api_test.go`      | Test HTTP cho cả 5 endpoint qua router thật                     |
| `test/api/fake_repo_test.go`     | `UserRepository` giả lập bằng map trong RAM, thay cho Postgres  |
| `pkg/jwt/jwt_test.go`            | Ký và verify token, hết hạn, sai secret, `alg=none`, sai issuer |
| `internal/config/config_test.go` | Đọc biến môi trường, giá trị mặc định, validate                 |
| `scripts/test_api.sh`            | Smoke test 25 case với server thật, bản bash                    |
| `scripts/test_api.ps1`           | Smoke test 25 case với server thật, bản PowerShell              |
| `api/auth.http`                  | Bộ request cho VS Code REST Client hoặc GoLand                  |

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

- Token hợp lệ trả 200, `user_id` khớp id lúc register
- Thiếu header `Authorization` trả 401 `missing authorization header`
- Thiếu prefix `Bearer `, sai scheme `Basic`, viết thường `bearer` trả 401
  `invalid authorization format`
- Token rác, token rỗng, token ký bằng secret khác, token bị sửa payload trả 401
- Token hết hạn trả 401
- Token có issuer khác trả 401
- Token `alg=none` trả 401, chặn tấn công algorithm confusion ngay tầng HTTP

### Health probe và routing

- `/healthz` trả 200 kể cả khi không có database
- `/healthz` không nằm sau middleware auth, nếu không orchestrator sẽ không
  probe được
- Route và method chưa tồn tại trả 404 hoặc 405

### Luồng đầy đủ

- register → login → gọi `/auth/me` bằng token vừa nhận, `user_id` khớp nhau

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

**2. `/auth/me` chỉ đọc claims, không tra lại database.**

Sau khi một tài khoản bị khoá hoặc xoá, token đã cấp vẫn dùng được cho tới khi
hết hạn, mặc định 15 phút. `Login` có chặn tài khoản không active, `/auth/me`
thì không.

**3. Register để lộ email và username đã tồn tại.**

`Login` cố tình trả cùng một message cho "sai email" và "sai mật khẩu" để chống
dò tài khoản, nhưng `Register` lại trả 409 `email already registered` — vẫn dò
được danh sách email đã đăng ký qua endpoint này.

**4. Chưa có rate limit ở `/auth/login`.**

Không có gì cản việc thử mật khẩu liên tục. bcrypt làm chậm nhưng không thay thế
được rate limit.

**5. Chưa có refresh token.**

Model `RefreshToken` đã được migrate và `JWT_REFRESH_EXPIRE` đã đọc được từ
config, nhưng chưa có endpoint nào dùng.

**6. `LastLoginAt` không được cập nhật** khi đăng nhập thành công.

**7. OAuth chưa có gì.**

Model `OAuthIdentity` và các biến `GITHUB_*`, `GITLAB_*` đã sẵn sàng nhưng chưa
có handler hay service, nên chưa có test cho phần này.
