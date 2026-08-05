# Test case thủ công — Auth API

Tài liệu để tester chạy tay và ghi kết quả. Không cần biết Go, chỉ cần
PowerShell 7 và service đang chạy.

Mỗi test case gồm: mã số, mức ưu tiên, tiền điều kiện, lệnh chạy, kết quả mong
đợi. Cột **Thực tế** và **P/F** ở [bảng tổng hợp](#bảng-tổng-hợp-kết-quả) để
điền khi chạy.

| Ký hiệu | Nghĩa |
| ------- | ----- |
| 🔴 Cao  | Lỗi ở đây là chặn phát hành |
| 🟡 TB   | Cần sửa nhưng không chặn |
| ⚪ Thấp | Trường hợp biên, ghi nhận |

---

## Chuẩn bị môi trường

### B1. Bật service

```powershell
docker compose up -d --build
```

```powershell
docker compose logs -f app
```

Chờ tới khi thấy `auth-service listening on :8081`. Nhấn `Ctrl+C` để thoát log,
container vẫn chạy.

### B2. Kiểm tra kết nối

```powershell
curl.exe http://localhost:8081/healthz
```

Phải ra `{"status":"ok"}`. Nếu không, xem mục [Sự cố](#sự-cố-khi-chạy).

### B3. Nạp biến dùng chung

Dán nguyên khối này vào PowerShell. Mọi test case bên dưới dùng lại các biến và
hàm ở đây.

```powershell
$base = 'http://localhost:8081'
$stamp = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
$email = "tc$stamp@example.com"
$user  = "tc$stamp"
$pass  = 'Secret123!'
$newPass = 'MatKhauMoi456!'

function Api($method, $path, $body, $auth) {
    $p = @{ Method = $method; Uri = "$base$path"; SkipHttpErrorCheck = $true }
    if ($body) { $p.Body = ($body | ConvertTo-Json -Compress); $p.ContentType = 'application/json' }
    if ($auth) { $p.Headers = @{ Authorization = $auth } }
    $r = Invoke-WebRequest @p
    $json = $null
    if ($r.Content) { try { $json = $r.Content | ConvertFrom-Json } catch { } }
    [pscustomobject]@{
        Code = [int]$r.StatusCode
        Json = $json
        Raw  = $r.Content
    }
}
```

Hàm `Api` trả về mã HTTP và body đã parse, không ném lỗi khi gặp 4xx/5xx nên
xem được cả trường hợp thất bại. Phần `try/catch` là cần thiết: route không tồn
tại được gin trả về dạng text thường chứ không phải JSON.

Mỗi lần chạy lại bộ test, chạy lại khối này để có `$stamp` mới — email và
username sẽ khác nên không dính lỗi trùng.

---

## Nhóm 1 — Health probe

### TC-HEALTH-01 · Liveness · 🔴 Cao

Tiền điều kiện: service đang chạy.

```powershell
Api GET '/healthz'
```

Mong đợi: `Code = 200`, `Json.status = "ok"`.

### TC-HEALTH-02 · Readiness khi database sống · 🔴 Cao

Tiền điều kiện: cả app và postgres đang chạy.

```powershell
Api GET '/readyz'
```

Mong đợi: `Code = 200`, `Json.status = "ok"`, `Json.database = "up"`.

### TC-HEALTH-03 · Readiness khi database chết · 🟡 TB

```powershell
docker compose stop postgres
Start-Sleep -Seconds 3
Api GET '/readyz'
Api GET '/healthz'
```

Mong đợi: `/readyz` trả **503** `database = "down"`, nhưng `/healthz` vẫn **200**.

Đây là điểm quan trọng: liveness phải sống độc lập với database, nếu không
orchestrator sẽ giết nhầm container đang khoẻ khi database chập chờn.

Khôi phục sau khi test:

```powershell
docker compose start postgres
Start-Sleep -Seconds 10
```

---

## Nhóm 2 — Đăng ký

### TC-REG-01 · Đăng ký thành công · 🔴 Cao

```powershell
$r = Api POST '/auth/register' @{ email = $email; username = $user; password = $pass }
$r.Code
$r.Json
$userId = $r.Json.id
```

Mong đợi: `201`. Body có `id` dạng UUID, `email`, `username` đúng như gửi lên.

Kiểm tra thêm: body **không** chứa chuỗi `password` hay giá trị mật khẩu.

### TC-REG-02 · Email trùng · 🔴 Cao

Tiền điều kiện: đã chạy TC-REG-01.

```powershell
Api POST '/auth/register' @{ email = $email; username = "khac$stamp"; password = $pass }
```

Mong đợi: `409`, `error = "email already registered"`.

### TC-REG-03 · Username trùng · 🔴 Cao

```powershell
Api POST '/auth/register' @{ email = "khac$stamp@example.com"; username = $user; password = $pass }
```

Mong đợi: `409`, `error = "username already taken"`.

### TC-REG-04 · Email viết HOA vẫn là trùng · 🟡 TB

```powershell
Api POST '/auth/register' @{ email = $email.ToUpper(); username = "hoa$stamp"; password = $pass }
```

Mong đợi: `409`. Email được hạ về chữ thường trước khi lưu nên không tạo được
tài khoản thứ hai bằng cách đổi kiểu chữ.

### TC-REG-05 · Email sai định dạng · 🔴 Cao

```powershell
Api POST '/auth/register' @{ email = 'khong-phai-email'; username = "bad$stamp"; password = $pass }
```

Mong đợi: `400`, `error` nói rõ field `Email` không thoả tag `email`.

### TC-REG-06 · Mật khẩu dưới 8 ký tự · 🔴 Cao

```powershell
Api POST '/auth/register' @{ email = "sh$stamp@example.com"; username = "sh$stamp"; password = '1234567' }
```

Mong đợi: `400`.

### TC-REG-07 · Username không phải chữ và số · 🟡 TB

```powershell
Api POST '/auth/register' @{ email = "d$stamp@example.com"; username = 'co-dau-gach'; password = $pass }
```

Mong đợi: `400`. Ràng buộc là `alphanum`, không chấp nhận gạch ngang, gạch dưới
hay dấu cách.

### TC-REG-08 · Username dưới 3 ký tự · ⚪ Thấp

```powershell
Api POST '/auth/register' @{ email = "s$stamp@example.com"; username = 'ab'; password = $pass }
```

Mong đợi: `400`.

### TC-REG-09 · Body rỗng · 🟡 TB

```powershell
Api POST '/auth/register' @{}
```

Mong đợi: `400`. Không được tạo tài khoản rỗng.

### TC-REG-10 · JSON hỏng · 🟡 TB

```powershell
Invoke-WebRequest -Method Post -Uri "$base/auth/register" -ContentType 'application/json' -Body '{"email":' -SkipHttpErrorCheck | Select-Object StatusCode
```

Mong đợi: `400`, không phải 500.

### TC-REG-11 · Email có khoảng trắng hai đầu · ⚪ Thấp

```powershell
Api POST '/auth/register' @{ email = "  ws$stamp@example.com  "; username = "ws$stamp"; password = $pass }
```

Mong đợi: `400`.

Đây là hành vi hiện tại, không phải hành vi lý tưởng. Service có hàm cắt khoảng
trắng nhưng validate chạy trước nên không tới lượt. Người dùng copy-paste email
dính dấu cách sẽ bị từ chối. Xem `docs/TESTING.md` mục 9.1.

---

## Nhóm 3 — Đăng nhập

### TC-LOGIN-01 · Đăng nhập đúng · 🔴 Cao

```powershell
$s = (Api POST '/auth/login' @{ email = $email; password = $pass })
$s.Code
$s.Json
$token = $s.Json.access_token
$refresh = $s.Json.refresh_token
$auth = "Bearer $token"
```

Mong đợi: `200`. Body có đủ 5 trường:

| Trường | Giá trị mong đợi |
| ------ | ---------------- |
| `access_token` | chuỗi JWT, 3 đoạn ngăn bởi dấu chấm |
| `refresh_token` | chuỗi ngẫu nhiên, **không** có dấu chấm |
| `token_type` | `Bearer` |
| `expires_in` | `900` (15 phút) |
| `refresh_expires_in` | `604800` (168 giờ) |

Kiểm tra `refresh_token` không phải JWT là có lý do: JWT tự xác thực nên không
thu hồi được, mà thu hồi được lại đúng là việc refresh token phải làm.

### TC-LOGIN-02 · Sai mật khẩu · 🔴 Cao

```powershell
Api POST '/auth/login' @{ email = $email; password = 'sai-mat-khau' }
```

Mong đợi: `401`, `error = "invalid email or password"`.

### TC-LOGIN-03 · Email không tồn tại — không lộ tài khoản · 🔴 Cao

```powershell
$a = Api POST '/auth/login' @{ email = "khongtontai$stamp@example.com"; password = $pass }
$b = Api POST '/auth/login' @{ email = $email; password = 'sai-mat-khau' }
$a.Code; $b.Code
$a.Raw -eq $b.Raw
```

Mong đợi: cả hai `401`, và dòng cuối in ra `True`.

Hai response phải **giống hệt nhau**. Nếu khác nhau thì kẻ tấn công dò được
email nào đã đăng ký trong hệ thống.

### TC-LOGIN-04 · Email viết HOA vẫn đăng nhập được · 🟡 TB

```powershell
Api POST '/auth/login' @{ email = $email.ToUpper(); password = $pass }
```

Mong đợi: `200`.

### TC-LOGIN-05 · Thiếu password · 🟡 TB

```powershell
Api POST '/auth/login' @{ email = $email }
```

Mong đợi: `400`.

### TC-LOGIN-06 · Mỗi lần đăng nhập là một phiên riêng · 🟡 TB

```powershell
$p1 = (Api POST '/auth/login' @{ email = $email; password = $pass }).Json
$p2 = (Api POST '/auth/login' @{ email = $email; password = $pass }).Json
$p1.refresh_token -eq $p2.refresh_token
```

Mong đợi: `False`. Hai lần đăng nhập phải ra hai refresh token khác nhau, nếu
không thì đăng xuất ở một thiết bị sẽ cắt luôn thiết bị kia.

### TC-LOGIN-07 · Ghi nhận thời điểm đăng nhập · ⚪ Thấp

```powershell
(Api GET '/auth/me' $null "Bearer $($p2.access_token)").Json.last_login_at
```

Mong đợi: có giá trị thời gian, không phải `null`.

---

## Nhóm 4 — Xem hồ sơ

### TC-ME-01 · Token hợp lệ · 🔴 Cao

```powershell
$me = Api GET '/auth/me' $null $auth
$me.Code
$me.Json
```

Mong đợi: `200`. Body có `id` (khớp `$userId` từ TC-REG-01), `email`,
`username`, `full_name`, `avatar_url`, `status = "active"`, `last_login_at`,
`created_at`.

### TC-ME-02 · Không có header Authorization · 🔴 Cao

```powershell
Api GET '/auth/me'
```

Mong đợi: `401`, `error = "missing authorization header"`.

### TC-ME-03 · Thiếu tiền tố Bearer · 🔴 Cao

```powershell
Api GET '/auth/me' $null $token
```

Mong đợi: `401`, `error = "invalid authorization format"`.

### TC-ME-04 · Sai scheme · 🟡 TB

```powershell
Api GET '/auth/me' $null "Basic $token"
```

Mong đợi: `401`, `error = "invalid authorization format"`.

### TC-ME-05 · Token bị sửa · 🔴 Cao

```powershell
Api GET '/auth/me' $null "Bearer ${token}x"
```

Mong đợi: `401`, `error = "invalid token"`. Chữ ký không còn khớp.

### TC-ME-06 · Token rác · 🟡 TB

```powershell
Api GET '/auth/me' $null 'Bearer khong.phai.jwt'
```

Mong đợi: `401`.

### TC-ME-07 · Token ký bằng secret khác · 🔴 Cao

Tiền điều kiện: cần một token do hệ thống khác ký. Dùng token mẫu dưới đây —
nó hợp lệ về cấu trúc nhưng ký bằng khoá khác.

```powershell
$forged = 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiMDAwMDAwMDAtMDAwMC0wMDAwLTAwMDAtMDAwMDAwMDAwMDAxIiwiZW1haWwiOiJhdHRhY2tlckBleGFtcGxlLmNvbSIsImlzcyI6ImF1dGgtc2VydmljZSIsImV4cCI6NDEwMjQ0NDgwMH0.aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa'
Api GET '/auth/me' $null "Bearer $forged"
```

Mong đợi: `401`. Nếu ra 200 thì hệ thống đang không kiểm chữ ký — lỗi nghiêm
trọng nhất có thể có.

---

## Nhóm 5 — Refresh token

### TC-REF-01 · Đổi token thành công · 🔴 Cao

```powershell
$r1 = Api POST '/auth/refresh' @{ refresh_token = $refresh }
$r1.Code
$r1.Json.refresh_token -eq $refresh
$rotated = $r1.Json.refresh_token
```

Mong đợi: `200`, và dòng thứ ba in `False` — token phải được **xoay vòng**,
không được trả lại token cũ.

### TC-REF-02 · Không cần access token · 🔴 Cao

Đã chứng minh ở TC-REF-01: lệnh đó không truyền `$auth` mà vẫn 200.

Nếu endpoint này đòi access token thì nó vô dụng, vì người dùng gọi nó đúng lúc
access token đã hết hạn.

### TC-REF-03 · Token cũ chết sau khi xoay vòng · 🔴 Cao

```powershell
Api POST '/auth/refresh' @{ refresh_token = $refresh }
```

Mong đợi: `401`.

### TC-REF-04 · Tái sử dụng cắt mọi phiên · 🔴 Cao

Tiền điều kiện: vừa chạy TC-REF-03 (đã có một lần tái sử dụng bị phát hiện).

```powershell
Api POST '/auth/refresh' @{ refresh_token = $rotated }
```

Mong đợi: `401`, dù `$rotated` là token hợp lệ chưa dùng lần nào.

Logic: token đã tiêu mà còn được dùng nghĩa là có hai bên đang giữ nó. Không
biết bên nào là kẻ trộm nên cắt hết. Trong log server sẽ thấy dòng
`refresh token reuse detected for user ...`.

### TC-REF-05 · Token lạ · 🟡 TB

```powershell
Api POST '/auth/refresh' @{ refresh_token = 'khong-phai-token-cua-he-thong-nay' }
```

Mong đợi: `401`, `error = "invalid or expired refresh token"` — **cùng một
message** với token hết hạn và token đã thu hồi, không để lộ token nào từng
tồn tại.

### TC-REF-06 · Thiếu refresh_token · 🟡 TB

```powershell
Api POST '/auth/refresh' @{}
```

Mong đợi: `400`.

---

## Nhóm 6 — Đăng xuất

Chuẩn bị lại phiên vì các phiên trước đã bị cắt ở TC-REF-04:

```powershell
$s = (Api POST '/auth/login' @{ email = $email; password = $pass }).Json
$auth = "Bearer $($s.access_token)"
$refresh = $s.refresh_token
```

### TC-OUT-01 · Đăng xuất · 🔴 Cao

```powershell
Api POST '/auth/logout' @{ refresh_token = $refresh } $auth
```

Mong đợi: `200`, `message = "logged out"`.

### TC-OUT-02 · Phiên đã chết thật · 🔴 Cao

```powershell
Api POST '/auth/refresh' @{ refresh_token = $refresh }
```

Mong đợi: `401`.

### TC-OUT-03 · Gọi lại lần nữa vẫn thành công · 🟡 TB

```powershell
Api POST '/auth/logout' @{ refresh_token = $refresh } $auth
```

Mong đợi: `200`. Client mạng chập chờn gửi lại request không được nhận lỗi.

### TC-OUT-04 · Đăng xuất không cắt thiết bị khác · 🔴 Cao

```powershell
$phone  = (Api POST '/auth/login' @{ email = $email; password = $pass }).Json
$laptop = (Api POST '/auth/login' @{ email = $email; password = $pass }).Json

Api POST '/auth/logout' @{ refresh_token = $phone.refresh_token } "Bearer $($phone.access_token)"
Api POST '/auth/refresh' @{ refresh_token = $laptop.refresh_token }
```

Mong đợi: lệnh logout `200`, lệnh refresh của laptop cũng `200`.

Đăng xuất trên điện thoại không được đá người dùng ra khỏi laptop.

### TC-OUT-05 · Không đăng xuất hộ người khác được · 🔴 Cao

```powershell
$victim = (Api POST '/auth/login' @{ email = $email; password = $pass }).Json

$attEmail = "att$stamp@example.com"
Api POST '/auth/register' @{ email = $attEmail; username = "att$stamp"; password = $pass }
$att = (Api POST '/auth/login' @{ email = $attEmail; password = $pass }).Json

Api POST '/auth/logout' @{ refresh_token = $victim.refresh_token } "Bearer $($att.access_token)"
Api POST '/auth/refresh' @{ refresh_token = $victim.refresh_token }
```

Mong đợi: lệnh logout trả `200` (cố ý, để không lộ token nào có thật), nhưng
lệnh refresh của nạn nhân vẫn `200` — phiên **không** bị cắt.

Nếu lệnh cuối trả 401 thì bất kỳ ai cũng đăng xuất được người khác.

### TC-OUT-06 · Đăng xuất mọi thiết bị · 🔴 Cao

```powershell
$d1 = (Api POST '/auth/login' @{ email = $email; password = $pass }).Json
$d2 = (Api POST '/auth/login' @{ email = $email; password = $pass }).Json
$d3 = (Api POST '/auth/login' @{ email = $email; password = $pass }).Json

Api POST '/auth/logout-all' $null "Bearer $($d1.access_token)"

Api POST '/auth/refresh' @{ refresh_token = $d1.refresh_token }
Api POST '/auth/refresh' @{ refresh_token = $d2.refresh_token }
Api POST '/auth/refresh' @{ refresh_token = $d3.refresh_token }
```

Mong đợi: `logout-all` trả `200`, cả ba lệnh refresh đều `401`.

### TC-OUT-07 · Logout-all không đụng tài khoản khác · 🟡 TB

```powershell
Api POST '/auth/refresh' @{ refresh_token = $att.refresh_token }
```

Mong đợi: `200`. Tài khoản attacker ở TC-OUT-05 không bị ảnh hưởng.

---

## Nhóm 7 — Đổi mật khẩu

Chuẩn bị:

```powershell
$phone  = (Api POST '/auth/login' @{ email = $email; password = $pass }).Json
$laptop = (Api POST '/auth/login' @{ email = $email; password = $pass }).Json
$authPhone = "Bearer $($phone.access_token)"
```

### TC-PWD-01 · Sai mật khẩu hiện tại · 🔴 Cao

```powershell
Api POST '/auth/change-password' @{ current_password = 'sai-mat-khau'; new_password = $newPass } $authPhone
```

Mong đợi: `401`, `error = "current password is incorrect"`.

### TC-PWD-02 · Thất bại không cắt phiên nào · 🔴 Cao

```powershell
Api POST '/auth/refresh' @{ refresh_token = $laptop.refresh_token }
```

Mong đợi: `200`. Đoán sai mật khẩu không được phép đá người dùng ra ngoài —
nếu không thì ai biết email của bạn cũng làm bạn mất phiên liên tục.

Lưu ý: lệnh này xoay vòng token của laptop, cập nhật lại biến trước khi đi tiếp:

```powershell
$laptop = (Api POST '/auth/login' @{ email = $email; password = $pass }).Json
```

### TC-PWD-03 · Mật khẩu mới quá ngắn · 🟡 TB

```powershell
Api POST '/auth/change-password' @{ current_password = $pass; new_password = '123' } $authPhone
```

Mong đợi: `400`.

### TC-PWD-04 · Đổi mật khẩu thành công · 🔴 Cao

```powershell
Api POST '/auth/change-password' @{ current_password = $pass; new_password = $newPass } $authPhone
```

Mong đợi: `200`, message nói rõ mọi phiên đã bị đăng xuất.

### TC-PWD-05 · Mật khẩu cũ không dùng được nữa · 🔴 Cao

```powershell
Api POST '/auth/login' @{ email = $email; password = $pass }
```

Mong đợi: `401`.

### TC-PWD-06 · Mật khẩu mới đăng nhập được · 🔴 Cao

```powershell
$s = (Api POST '/auth/login' @{ email = $email; password = $newPass }).Json
$auth = "Bearer $($s.access_token)"
```

Mong đợi: `200`.

### TC-PWD-07 · Đổi mật khẩu cắt phiên thiết bị khác · 🔴 Cao

```powershell
Api POST '/auth/refresh' @{ refresh_token = $laptop.refresh_token }
```

Mong đợi: `401`.

Đây là điểm quan trọng nhất của cả nhóm. Người đổi mật khẩu thường vì nghi bị
lộ — nếu phiên của kẻ tấn công vẫn sống thì việc đổi mật khẩu vô nghĩa.

---

## Nhóm 8 — Sửa hồ sơ

### TC-PRO-01 · Cập nhật hai trường · 🔴 Cao

```powershell
Api PATCH '/auth/me' @{ full_name = 'Nguyen Van A'; avatar_url = 'https://example.com/a.png' } $auth
```

Mong đợi: `200`, body trả về đúng hai giá trị vừa gửi.

### TC-PRO-02 · Trường không gửi thì giữ nguyên · 🔴 Cao

```powershell
(Api PATCH '/auth/me' @{ full_name = 'Nguyen Van B' } $auth).Json
```

Mong đợi: `full_name` đổi thành `Nguyen Van B`, `avatar_url` **vẫn là**
`https://example.com/a.png`.

Nếu `avatar_url` bị xoá thì PATCH đang hành xử như PUT — sai ngữ nghĩa và làm
mất dữ liệu người dùng.

### TC-PRO-03 · Chuỗi rỗng thì xoá · 🟡 TB

```powershell
(Api PATCH '/auth/me' @{ full_name = '' } $auth).Json.full_name
```

Mong đợi: chuỗi rỗng.

Phân biệt với TC-PRO-02: không gửi trường là "đừng đụng", gửi `""` là "xoá đi".

### TC-PRO-04 · Cắt khoảng trắng thừa · ⚪ Thấp

```powershell
(Api PATCH '/auth/me' @{ full_name = '   Nguyen Van C   ' } $auth).Json.full_name
```

Mong đợi: `Nguyen Van C`, không còn dấu cách hai đầu.

### TC-PRO-05 · Không đổi được email và username · 🔴 Cao

```powershell
(Api PATCH '/auth/me' @{ email = 'hijack@example.com'; username = 'hijacked'; status = 'admin' } $auth).Json
```

Mong đợi: `200`, nhưng `email`, `username`, `status` **giữ nguyên giá trị cũ**.

Endpoint này chỉ được sửa hai trường hồ sơ. Nếu đổi được `email` thì chiếm được
tài khoản người khác; đổi được `status` thì tự mở khoá tài khoản bị cấm.

### TC-PRO-06 · Không có token · 🔴 Cao

```powershell
Api PATCH '/auth/me' @{ full_name = 'Khong ai' }
```

Mong đợi: `401`.

---

## Nhóm 9 — Trường hợp khó

Nhóm này là các tình huống khó dựng, dễ bị bỏ sót khi test tay.

Hai case đầu từng FAIL và **đã được sửa**. Chúng được giữ lại vì đây chính là
loại lỗi dễ quay lại: cả hai đều lọt qua bộ test tự động ban đầu, và giờ đã có
test hồi quy đi kèm (`TestRefresh_ConcurrentUseOfSameToken`,
`TestRegister_MultiBytePasswordIsRejectedCleanly`).

### TC-HARD-01 · Hai request refresh cùng lúc · 🔴 Cao

```powershell
$s = (Api POST '/auth/login' @{ email = $email; password = $newPass }).Json
$rt = $s.refresh_token

1..2 | ForEach-Object -Parallel {
    $body = @{ refresh_token = $using:rt } | ConvertTo-Json -Compress
    $r = Invoke-WebRequest -Method Post -Uri 'http://localhost:8081/auth/refresh' -ContentType 'application/json' -Body $body -SkipHttpErrorCheck
    "$($r.StatusCode)"
}
```

Mong đợi: một `200` và một `401`, ổn định qua nhiều lần chạy.

Nên chạy ít nhất 10 lần, vì lỗi loại này không xuất hiện đều.

Case này cũng đã được tự động hoá ở cuối `scripts/test_api.ps1` — nó bắn 8
request thay vì 2 và kiểm tra đúng một cái thắng.

Lịch sử: trước khi sửa, 9 trong 10 lần cho ra `200` + `200` — cùng một token bị
tiêu hai lần, cả hai bên đều nhận token mới còn dùng được, cơ chế phát hiện tái
sử dụng không nổ. Nguyên nhân là hàm `Refresh` đọc dòng token rồi mới thu hồi ở
một câu lệnh khác, nên hai request cùng thấy `revoked = false` và cùng đi tiếp.

Đã sửa bằng cách gộp kiểm tra và ghi vào một câu lệnh:
`UPDATE ... WHERE id = ? AND revoked = false`, rồi xét số dòng bị ảnh hưởng —
Postgres đảm bảo chỉ một request thấy được dòng đó. Đo lại sau khi sửa: 10/10
lần đúng một `200` và một `401`.

### TC-HARD-02 · Mật khẩu tiếng Việt 72 ký tự · 🟡 TB

```powershell
$pw = 'Mật' * 24
Api POST '/auth/register' @{ email = "uni$stamp@example.com"; username = "uni$stamp"; password = $pw }
```

Mong đợi: `400`, `error = "password must be at most 72 bytes; accented and
non-Latin characters take more than one byte each"`.

Kiểm tra thêm — mật khẩu có dấu nhưng vừa giới hạn vẫn phải dùng được:

```powershell
$ok = 'Mật' * 10
Api POST '/auth/register' @{ email = "ok$stamp@example.com"; username = "ok$stamp"; password = $ok }
Api POST '/auth/login' @{ email = "ok$stamp@example.com"; password = $ok }
```

Mong đợi: `201` rồi `200`. Bản sửa không được chặn nhầm mật khẩu tiếng Việt
bình thường.

Cả hai vế đều đã có trong `scripts/test_api.ps1`.

Lịch sử: trước khi sửa, case này trả **500 `internal server error`**. Ràng buộc
`max=72` đếm **ký tự**, còn bcrypt giới hạn 72 **byte**; chuỗi 72 ký tự tiếng
Việt dài 120 byte nên lọt validate rồi vỡ ở tầng mã hoá.

### TC-HARD-03 · Tám người đăng ký cùng email cùng lúc · 🔴 Cao

```powershell
$dup = "dup$stamp@example.com"

1..8 | ForEach-Object -Parallel {
    $body = @{ email = $using:dup; username = "dup$using:_$($using:stamp)"; password = 'Secret123!' } | ConvertTo-Json -Compress
    $r = Invoke-WebRequest -Method Post -Uri 'http://localhost:8081/auth/register' -ContentType 'application/json' -Body $body -SkipHttpErrorCheck
    "$($r.StatusCode)"
}
```

```powershell
docker compose exec postgres psql -U postgres -d auth_db -tAc "SELECT count(*) FROM auth.users WHERE email='$dup';"
```

Mong đợi: đúng một `201`, bảy `409`, và database có đúng **1 dòng**.

Nếu thấy `500` thì lỗi trùng khoá của Postgres chưa được dịch sang 409. Nếu
thấy nhiều hơn 1 dòng thì unique index không tồn tại.

### TC-HARD-04 · Khoá tài khoản giữa phiên · 🔴 Cao

```powershell
$s = (Api POST '/auth/login' @{ email = $email; password = $newPass }).Json
$h = "Bearer $($s.access_token)"

Api GET '/auth/me' $null $h
```

```powershell
docker compose exec postgres psql -U postgres -d auth_db -c "UPDATE auth.users SET status='suspended' WHERE email='$email';"
```

```powershell
Api GET '/auth/me' $null $h
Api POST '/auth/refresh' @{ refresh_token = $s.refresh_token }
```

Mong đợi: lần gọi đầu `200`, sau khi khoá thì `/auth/me` trả **403 ngay lập
tức** và refresh cũng **403** — không phải đợi token hết hạn.

Khôi phục:

```powershell
docker compose exec postgres psql -U postgres -d auth_db -c "UPDATE auth.users SET status='active' WHERE email='$email';"
```

### TC-HARD-05 · Access token sống sót sau đăng xuất · ⚪ Thấp

```powershell
$s = (Api POST '/auth/login' @{ email = $email; password = $newPass }).Json
$h = "Bearer $($s.access_token)"

Api POST '/auth/logout' @{ refresh_token = $s.refresh_token } $h
Api GET '/auth/me' $null $h
```

Mong đợi: `/auth/me` vẫn trả **200**.

Đây **không phải bug** mà là giới hạn của JWT: access token là stateless nên
không thu hồi được, nó sống tới khi hết hạn. Test case này tồn tại để ghi nhận
giới hạn đó, tránh người sau tưởng logout là cắt được ngay. Muốn cắt tức thì
phải thêm deny-list, đánh đổi bằng một truy vấn mỗi request.

### TC-HARD-06 · Token hết hạn · 🟡 TB

Tiền điều kiện: cần đổi cấu hình và khởi động lại.

```powershell
docker compose down
```

Sửa `JWT_ACCESS_EXPIRE=15m` thành `JWT_ACCESS_EXPIRE=10s` trong `.env`, rồi:

```powershell
docker compose up -d --build
```

```powershell
$s = (Api POST '/auth/login' @{ email = $email; password = $newPass }).Json
$h = "Bearer $($s.access_token)"

Api GET '/auth/me' $null $h
Start-Sleep -Seconds 15
Api GET '/auth/me' $null $h
Api POST '/auth/refresh' @{ refresh_token = $s.refresh_token }
```

Mong đợi: lần đầu `200`, sau 15 giây `401 invalid token`, nhưng refresh vẫn
`200` — lấy lại được cặp token mới mà không phải nhập mật khẩu.

Nhớ trả `.env` về `15m` và `docker compose up -d --build` lại.

### TC-HARD-07 · Refresh token không nằm dạng thô trong database · 🔴 Cao

```powershell
$s = (Api POST '/auth/login' @{ email = $email; password = $newPass }).Json
$s.refresh_token
```

```powershell
docker compose exec postgres psql -U postgres -d auth_db -c "SELECT token_hash, revoked, expires_at FROM auth.refresh_tokens ORDER BY created_at DESC LIMIT 3;"
```

Mong đợi: giá trị `token_hash` trong database **khác hoàn toàn** chuỗi in ra ở
lệnh trên, và là chuỗi hex 64 ký tự.

Nếu trùng nhau thì ai đọc được database sẽ mạo danh được mọi người dùng.

### TC-HARD-08 · Route và method chưa tồn tại · ⚪ Thấp

```powershell
(Api GET '/auth/register').Code
(Api DELETE '/auth/me').Code
(Api GET '/auth/sessions').Code
(Api GET '/').Code
```

Mong đợi: tất cả là `404` hoặc `405`, không có `500` và không có `200`.

---

## Bảng tổng hợp kết quả

Điền khi chạy. Ghi mã HTTP thực tế vào cột **Thực tế**.

| Mã | Tên | Ưu tiên | Mong đợi | Thực tế | P/F |
| --- | --- | --- | --- | --- | --- |
| TC-HEALTH-01 | Liveness | 🔴 | 200 | | |
| TC-HEALTH-02 | Readiness | 🔴 | 200 | | |
| TC-HEALTH-03 | Readiness khi DB chết | 🟡 | 503 / 200 | | |
| TC-REG-01 | Đăng ký thành công | 🔴 | 201 | | |
| TC-REG-02 | Email trùng | 🔴 | 409 | | |
| TC-REG-03 | Username trùng | 🔴 | 409 | | |
| TC-REG-04 | Email viết HOA | 🟡 | 409 | | |
| TC-REG-05 | Email sai định dạng | 🔴 | 400 | | |
| TC-REG-06 | Mật khẩu ngắn | 🔴 | 400 | | |
| TC-REG-07 | Username có gạch ngang | 🟡 | 400 | | |
| TC-REG-08 | Username 2 ký tự | ⚪ | 400 | | |
| TC-REG-09 | Body rỗng | 🟡 | 400 | | |
| TC-REG-10 | JSON hỏng | 🟡 | 400 | | |
| TC-REG-11 | Email có khoảng trắng | ⚪ | 400 | | |
| TC-LOGIN-01 | Đăng nhập đúng | 🔴 | 200 | | |
| TC-LOGIN-02 | Sai mật khẩu | 🔴 | 401 | | |
| TC-LOGIN-03 | Không lộ tài khoản | 🔴 | 401 + giống nhau | | |
| TC-LOGIN-04 | Email viết HOA | 🟡 | 200 | | |
| TC-LOGIN-05 | Thiếu password | 🟡 | 400 | | |
| TC-LOGIN-06 | Phiên riêng biệt | 🟡 | False | | |
| TC-LOGIN-07 | last_login_at | ⚪ | có giá trị | | |
| TC-ME-01 | Token hợp lệ | 🔴 | 200 | | |
| TC-ME-02 | Không có header | 🔴 | 401 | | |
| TC-ME-03 | Thiếu Bearer | 🔴 | 401 | | |
| TC-ME-04 | Sai scheme | 🟡 | 401 | | |
| TC-ME-05 | Token bị sửa | 🔴 | 401 | | |
| TC-ME-06 | Token rác | 🟡 | 401 | | |
| TC-ME-07 | Ký bằng secret khác | 🔴 | 401 | | |
| TC-REF-01 | Đổi token | 🔴 | 200 + xoay vòng | | |
| TC-REF-02 | Không cần access token | 🔴 | 200 | | |
| TC-REF-03 | Token cũ chết | 🔴 | 401 | | |
| TC-REF-04 | Tái sử dụng cắt mọi phiên | 🔴 | 401 | | |
| TC-REF-05 | Token lạ | 🟡 | 401 | | |
| TC-REF-06 | Thiếu refresh_token | 🟡 | 400 | | |
| TC-OUT-01 | Đăng xuất | 🔴 | 200 | | |
| TC-OUT-02 | Phiên chết thật | 🔴 | 401 | | |
| TC-OUT-03 | Gọi lại vẫn OK | 🟡 | 200 | | |
| TC-OUT-04 | Không cắt thiết bị khác | 🔴 | 200 | | |
| TC-OUT-05 | Không logout hộ người khác | 🔴 | 200 (phiên còn sống) | | |
| TC-OUT-06 | Đăng xuất mọi thiết bị | 🔴 | 401 × 3 | | |
| TC-OUT-07 | Không đụng tài khoản khác | 🟡 | 200 | | |
| TC-PWD-01 | Sai mật khẩu hiện tại | 🔴 | 401 | | |
| TC-PWD-02 | Thất bại không cắt phiên | 🔴 | 200 | | |
| TC-PWD-03 | Mật khẩu mới ngắn | 🟡 | 400 | | |
| TC-PWD-04 | Đổi thành công | 🔴 | 200 | | |
| TC-PWD-05 | Mật khẩu cũ hết dùng | 🔴 | 401 | | |
| TC-PWD-06 | Mật khẩu mới dùng được | 🔴 | 200 | | |
| TC-PWD-07 | Cắt phiên thiết bị khác | 🔴 | 401 | | |
| TC-PRO-01 | Cập nhật hồ sơ | 🔴 | 200 | | |
| TC-PRO-02 | Giữ trường không gửi | 🔴 | giữ nguyên | | |
| TC-PRO-03 | Chuỗi rỗng thì xoá | 🟡 | rỗng | | |
| TC-PRO-04 | Cắt khoảng trắng | ⚪ | đã cắt | | |
| TC-PRO-05 | Không đổi được email | 🔴 | giữ nguyên | | |
| TC-PRO-06 | Không có token | 🔴 | 401 | | |
| TC-HARD-01 | Refresh song song | 🔴 | 200 + 401 | | |
| TC-HARD-02 | Mật khẩu tiếng Việt | 🟡 | 400 | | |
| TC-HARD-03 | Đăng ký song song | 🔴 | 201 + 409×7 | | |
| TC-HARD-04 | Khoá giữa phiên | 🔴 | 403 | | |
| TC-HARD-05 | Access token sau logout | ⚪ | 200 (đúng thiết kế) | | |
| TC-HARD-06 | Token hết hạn | 🟡 | 401 | | |
| TC-HARD-07 | Token lưu dạng băm | 🔴 | khác nhau | | |
| TC-HARD-08 | Route lạ | ⚪ | 404/405 | | |

**Tổng: 62 test case.** 38 🔴 Cao, 18 🟡 TB, 6 ⚪ Thấp.

---

## Dọn dẹp sau khi test

```powershell
docker compose exec postgres psql -U postgres -d auth_db -c "DELETE FROM auth.users WHERE email LIKE 'tc%@example.com' OR email LIKE 'att%@example.com' OR email LIKE 'dup%@example.com' OR email LIKE 'uni%@example.com';"
```

Xoá toàn bộ tài khoản do bộ test tạo ra. Refresh token bị xoá theo nhờ ràng
buộc khoá ngoại.

Hoặc xoá sạch database và làm lại từ đầu:

```powershell
docker compose down -v
docker compose up -d --build
```

---

## Sự cố khi chạy

| Triệu chứng | Xử lý |
| ----------- | ----- |
| `Không kết nối được` | Service chưa chạy: `docker compose up -d --build` |
| `ForEach-Object -Parallel` báo lỗi | Cần PowerShell 7: `winget install Microsoft.PowerShell`, chạy bằng `pwsh` |
| `running scripts is disabled` | `Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass` |
| Nhiều case trả 401 bất ngờ | Một phiên đã bị thu hồi. Đăng nhập lại và cập nhật `$auth`, `$refresh` |
| `409` ở TC-REG-01 | Đang dùng lại `$stamp` cũ. Chạy lại khối chuẩn bị B3 |
| `500` ở case không mong đợi | Xem `docker compose logs app` để biết lỗi thật |
