# Bộ test — phạm vi và ghi nhận

Cách chạy service và chạy test nằm ở [`HUONG-DAN.md`](HUONG-DAN.md). Tài liệu
này trả lời câu hỏi khác: **test đang phủ những gì, và không phủ những gì.**

---

## Các file test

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

## Ranh giới giữa hai tầng test

**`go test` (tầng 1)** dựng router thật và chạy qua đúng chuỗi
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

**`scripts/test_api.ps1` (tầng 2)** là tầng duy nhất hiện tại kiểm chứng phần
trên, vì nó gọi HTTP thật vào server thật đi qua PostgreSQL thật. Đổi lại nó cần
service đang chạy.

Hai tầng bù cho nhau, không thay thế nhau. Sửa code xong chạy tầng 1 cho nhanh;
trước khi push hoặc sau khi đổi model, migration, cấu hình thì chạy thêm tầng 2.

---

## Danh sách case đang phủ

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

## Ghi nhận từ quá trình viết test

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
