# Hướng dẫn chạy service và test

Tài liệu này viết cho Windows / PowerShell. Lệnh cho macOS và Linux nằm ở
[phần cuối](#phụ-lục--lệnh-tương-đương-trên-macos--linux).

Mọi lệnh đều chạy từ thư mục gốc của repo.

---

## 1. Tạo file `.env`

```powershell
.\scripts\setup.ps1
```

Script copy `.env.example` thành `.env` và điền sẵn một `JWT_SECRET` ngẫu nhiên
64 ký tự.

Bắt buộc phải làm bước này trước. `JWT_SECRET` không có giá trị mặc định —
service từ chối khởi động nếu thiếu, và `docker compose` cũng báo lỗi ngay.
Đây là chủ ý: một khoá ký mặc định sẽ khiến mọi bản triển khai đều giả mạo
token được.

Chạy lại script lần nữa sẽ không ghi đè `.env` đang có. Muốn tạo lại kèm secret
mới thì thêm `-Force`.

Nếu PowerShell chặn chạy script:

```powershell
Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass
```

Lệnh này chỉ mở quyền cho cửa sổ PowerShell hiện tại, đóng đi là hết hiệu lực.

---

## 2. Chạy service

Có hai cách. Cách A đơn giản hơn, cách B tiện khi đang sửa code.

### Cách A — Chạy tất cả bằng Docker

```powershell
docker compose up -d --build
```

Lệnh này build image của app rồi chạy hai container: PostgreSQL và app. App chỉ
khởi động sau khi database vượt qua healthcheck.

```powershell
docker compose logs -f app
```

Xem log. Nhấn `Ctrl+C` để thoát khỏi log — container vẫn chạy tiếp.

Service sẵn sàng khi log hiện hai dòng:

```
postgres connected (postgres:5432/auth_db)
auth-service listening on :8081 (env=development)
```

Các lệnh quản lý khác:

```powershell
docker compose ps
docker compose restart app
docker compose down
docker compose down -v
```

Lần lượt là: xem trạng thái, khởi động lại app, dừng toàn bộ, dừng và xoá luôn
volume dữ liệu của database.

### Cách B — Chỉ database chạy Docker, app chạy bằng Go

```powershell
docker compose up -d postgres
```

Chỉ bật container database.

```powershell
notepad .env
```

Sửa `DB_HOST` từ `postgres` thành `localhost`, rồi lưu lại.

`postgres` là tên service trong mạng nội bộ của Docker, chỉ có ý nghĩa với
container. App chạy ngoài máy phải trỏ về `localhost`. Đây là lỗi hay gặp nhất
ở cách B.

```powershell
go run ./cmd/server
```

Chạy app. Sửa code xong thì `Ctrl+C` rồi chạy lại, không cần build lại image.

---

## 3. Kiểm tra service đã sống

```powershell
curl.exe http://localhost:8081/healthz
curl.exe http://localhost:8081/readyz
```

Kết quả mong đợi: `{"status":"ok"}` và `{"status":"ok","database":"up"}`.

`/healthz` chỉ báo tiến trình còn sống, cố tình không chạm database — nếu không,
một database chập chờn sẽ khiến orchestrator giết nhầm container đang khoẻ.
`/readyz` mới thật sự ping database. `/readyz` trả 503 nghĩa là app sống nhưng
không nói chuyện được với database.

Phải gõ `curl.exe` chứ không phải `curl`. Trong Windows PowerShell, `curl` là
alias của `Invoke-WebRequest` và không hiểu các cờ kiểu `-X`, `-d`.

---

## 4. Test

Có ba tầng, dùng cho ba mục đích khác nhau.

### Tầng 1 — Go test, không cần bật gì cả

```powershell
go test ./... -race -count=1
```

Chạy khoảng 25 giây, không cần Docker, không cần database, không cần server.

Bộ test dựng router thật và chạy qua đúng chuỗi handler → service → validate
DTO → middleware JWT → `pkg/jwt`, chỉ thay tầng database bằng map trong RAM.
Vì vậy nó bắt được lỗi ở tầng HTTP, ràng buộc dữ liệu và xác thực token, nhưng
**không** chứng minh được schema migrate đúng hay unique index có chặn trùng
thật hay không. Phần đó là việc của tầng 2.

Xem chi tiết từng case:

```powershell
go test ./... -v
```

Chạy một test cụ thể:

```powershell
go test ./test/api/ -run TestLogin_Success -v
```

### Tầng 2 — Smoke test với server thật

Cần service đang chạy theo bước 2.

```powershell
.\scripts\test_api.ps1
```

25 case gọi HTTP thật vào server thật, đi qua database thật. Đây là tầng duy
nhất kiểm chứng được migration, cấu hình và kết nối.

Script tự sinh email và username ngẫu nhiên nên chạy lại bao nhiêu lần cũng
được. Exit code 0 nếu tất cả pass, 1 nếu có case fail, gắn thẳng vào CI được.

Đổi cổng:

```powershell
.\scripts\test_api.ps1 -BaseUrl http://localhost:8080
```

### Tầng 3 — Gọi tay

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

Ràng buộc khi đăng ký, sai một trong các điều này là 400:

- `email` phải đúng định dạng, tối đa 255 ký tự, không được có khoảng trắng thừa ở hai đầu
- `username` chỉ gồm chữ và số, từ 3 đến 100 ký tự, không dấu gạch ngang
- `password` từ 8 đến 72 ký tự

Trùng `email` hoặc `username` thì trả 409, không phải 400.

Xem dữ liệu đã vào database:

```powershell
docker compose exec postgres psql -U postgres -d auth_db -c "SELECT id, email, username, status FROM auth.users;"
```

### Bộ request sẵn cho IDE

Mở `api/auth.http` trong VS Code (cần extension **REST Client**) hoặc GoLand,
bấm **Send Request** ở từng block. Request login tự lưu token cho các request
phía sau dùng lại.

---

## 5. Danh sách endpoint

| Method | Path             | Cần token  | Mô tả                                     |
| ------ | ---------------- | ---------- | ----------------------------------------- |
| GET    | `/healthz`       | không      | Liveness, không chạm database              |
| GET    | `/readyz`        | không      | Readiness, ping database                   |
| POST   | `/auth/register` | không      | Tạo tài khoản                              |
| POST   | `/auth/login`    | không      | Đổi email + password lấy access token      |
| GET    | `/auth/me`       | Bearer JWT | Trả `user_id`, `email` đọc từ claims        |

Mã trả về theo từng trường hợp:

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

## 6. Lỗi thường gặp

| Báo lỗi                                      | Nguyên nhân và cách xử lý                                                  |
| -------------------------------------------- | -------------------------------------------------------------------------- |
| `make: The term 'make' is not recognized`    | Windows không có `make`. Dùng các lệnh trong tài liệu này                    |
| `JWT_SECRET is not set`                      | Chưa chạy `.\scripts\setup.ps1`                                             |
| `JWT_SECRET is too short`                    | Secret phải từ 32 ký tự trở lên                                             |
| `running scripts is disabled on this system` | Chạy `Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass`           |
| `postgres not ready (attempt 1/10)`          | Database chưa lên. App tự thử lại 10 lần, mỗi lần cách 2 giây               |
| Cách B không nối được database               | `DB_HOST` trong `.env` vẫn là `postgres`, phải đổi thành `localhost`        |
| `port is already allocated`                  | Cổng 8081 hoặc 5432 đang bị chiếm. Đổi `APP_PORT` hoặc `DB_PORT` trong `.env` |
| `/readyz` trả 503                            | App sống nhưng database không trả lời. Xem `docker compose logs postgres`   |
| `curl: -X is not recognized`                 | Dùng `curl.exe` thay cho `curl`, hoặc dùng `Invoke-RestMethod`              |
| Đăng ký trả 400 không rõ lý do               | Đọc field `error` trong response, nó nói rõ ràng buộc nào không thoả        |
| Đăng ký trả 409                              | Email hoặc username đã tồn tại. Đổi giá trị khác                            |
| `/auth/me` trả 401 dù token vừa lấy          | `JWT_SECRET` đã đổi sau khi token được cấp. Đăng nhập lại                   |
| `/auth/me` trả 401 sau 15 phút               | Đúng thiết kế. Token hết hạn theo `JWT_ACCESS_EXPIRE`. Đăng nhập lại        |

---

## 7. Cấu hình

Toàn bộ cấu hình đọc từ biến môi trường, xem `.env.example` cho danh sách đầy
đủ. `config.Load` áp giá trị mặc định và từ chối khởi động nếu cấu hình sai, nên
lỗi lộ ra ngay lúc boot chứ không đợi đến request đầu tiên.

| Biến                 | Mặc định      | Ghi chú                                              |
| -------------------- | ------------- | ---------------------------------------------------- |
| `APP_PORT`           | `8081`        | Cổng HTTP                                            |
| `APP_ENV`            | `development` | Đặt `production` để bật Gin release mode             |
| `DB_HOST`            | `localhost`   | Trong Docker Compose là `postgres`                   |
| `DB_SSLMODE`         | `disable`     | Bị từ chối khi `APP_ENV=production`                  |
| `JWT_SECRET`         | không có      | Bắt buộc, tối thiểu 32 ký tự                         |
| `JWT_ACCESS_EXPIRE`  | `15m`         | Chuỗi duration của Go, ví dụ `30m`, `2h`             |
| `JWT_REFRESH_EXPIRE` | `168h`        | Đã đọc được nhưng chưa dùng, chờ luồng refresh token |

`.env` nằm trong `.gitignore`. Không commit secret thật lên repo.

---

## Phụ lục — Lệnh tương đương trên macOS / Linux

| Việc            | Windows                        | macOS / Linux           |
| --------------- | ------------------------------ | ----------------------- |
| Tạo `.env`      | `.\scripts\setup.ps1`          | `make setup`            |
| Chạy service    | `docker compose up -d --build` | `make up`               |
| Xem log         | `docker compose logs -f app`   | `make logs`             |
| Dừng            | `docker compose down`          | `make down`             |
| Chạy test       | `go test ./... -race -count=1` | `make test`             |
| Smoke test      | `.\scripts\test_api.ps1`       | `./scripts/test_api.sh` |

`make` chỉ là lối tắt, không bắt buộc. Mọi lệnh `make` đều có thể gõ trực tiếp,
xem `Makefile` để biết nó gọi gì.
