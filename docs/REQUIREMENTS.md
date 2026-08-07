# Đặc tả yêu cầu chức năng — Nền tảng AutoSRE

> **Đây là bản chuyển sang Markdown của tài liệu gốc `AUTOSR4.DOC`**, để đọc
> được trực tiếp trên GitHub và tra cứu bằng `grep` mà không cần Word.
> Nội dung giữ nguyên, chỉ đổi cách trình bày: mỗi yêu cầu trong bảng gốc được
> tách thành một mục riêng cho dễ đọc.
>
> | | |
> |---|---|
> | Tài liệu gốc | Đặc tả yêu cầu chức năng toàn hệ thống, khối A đến F |
> | Phiên bản | 6.0 — 06/08/2026 |
> | Số yêu cầu | 132 |
> | Chuyển đổi | 132/132 yêu cầu, khớp với bảng thống kê ở mục 1.6 của bản gốc |
>
> Khi bản gốc được cập nhật, file này phải được tạo lại — **bản gốc là nguồn
> sự thật, không phải file này.**

## Cách tra cứu nhanh

Tìm một yêu cầu cụ thể:

```bash
grep -A4 '^#### FR-A-04' docs/REQUIREMENTS.md
```

Liệt kê mọi yêu cầu bắt buộc:

```bash
grep -E '^#### FR-.*`Must`' docs/REQUIREMENTS.md
```

Đếm yêu cầu theo khối:

```bash
grep -oE '^#### FR-[A-F]' docs/REQUIREMENTS.md | sort | uniq -c
```

---

## Giới thiệu

**ĐẶC TẢ YÊU CẦU CHỨC NĂNG — TOÀN HỆ THỐNG, KHỐI A ĐẾN F**

132 yêu cầu chức năng · Phiên bản 6.0 — 06/08/2026 · Người soạn: Claude (theo yêu cầu của Trịnh)

Tài liệu này gộp toàn bộ yêu cầu chức năng của sáu khối vào một bản duy nhất, dùng làm nguồn tham chiếu cho đội phát triển. Mỗi yêu cầu trong tài liệu đều là hạng mục cần hiện thực bằng mã nguồn.

Phạm vi: chỉ yêu cầu chức năng. Yêu cầu phi chức năng, thiết kế kiến trúc, mô hình dữ liệu chi tiết, lựa chọn công nghệ và kế hoạch triển khai không nằm trong tài liệu này.

---

## 1. QUY ƯỚC

### 1.1. Mã yêu cầu

Mã có dạng `FR-<Khối>-<Số thứ tự>`. Ví dụ FR-A-12 là yêu cầu chức năng số 12 của khối A. Số thứ tự trong mỗi khối liên tục và không tái sử dụng khi có yêu cầu bị loại bỏ.

### 1.2. Danh sách khối

| Khối | Tên | Phạm vi trách nhiệm |
|---|---|---|
| A | Control Panel | Điều phối vòng đời sự cố, quản trị người dùng và phạm vi quyền, phê duyệt, báo cáo |
| B | Core Reasoning Engine | Thu thập dữ liệu, che dữ liệu nhạy cảm, chẩn đoán nguyên nhân gốc |
| C | Patch & Sandbox | Sinh bản vá và kiểm chứng trong môi trường cô lập |
| D | Deployment & Rollback Plane | Thực thi thay đổi lên production theo lệnh đã duyệt |
| E | Knowledge & Data Layer | Lưu trữ sự cố, kho tri thức, nhật ký kiểm toán, kho cấu hình |
| F | Integration Layer | Adapter chuẩn hoá kết nối tới hệ thống ngoài |

### 1.3. Mức độ ưu tiên

| Mức | Ý nghĩa |
|---|---|
| Must | Thiếu thì hệ thống không vận hành được hoặc không an toàn. Không thương lượng theo tiến độ. |
| Should | Quan trọng, nhưng có thể lùi sang phiên bản sau mà hệ thống vẫn chạy được. |
| Could | Có thì tốt, không có cũng không ảnh hưởng vận hành. |

### 1.4. Bốn nguyên tắc chi phối toàn bộ yêu cầu

Mọi yêu cầu trong tài liệu đều tuân thủ bốn nguyên tắc sau. Thay đổi nào vi phạm chúng phải được xem là thay đổi kiến trúc, không phải chỉnh sửa yêu cầu:

A là chủ, B/C/D là thợ. Ba khối worker không tự khởi động công việc, không tự quyết định phạm vi quyền, và không gọi lẫn nhau. Mọi luồng đều đi qua A.

Kiểm tra quyền hai lớp. A kiểm tra phạm vi quyền trước khi giao việc; D kiểm tra lại lần nữa ngay trước khi thực thi.

Không có đường tắt tới production. Chỉ khối D được ghi vào production, và chỉ khi nhận được chứng thực phê duyệt hợp lệ do A cấp.

Mọi thực thể dữ liệu mang trường organization_id ngay từ phiên bản đầu tiên, dù hiện chỉ có một giá trị.

### 1.5. Ngưỡng số

Các ngưỡng vận hành (mức tin cậy tối thiểu, số lần thử lại, thời hạn chờ duyệt, mốc phần trăm lưu lượng, ngưỡng lệch chỉ số) đều là tham số cấu hình được theo FR-A-13, không phải hằng số trong mã nguồn. Giá trị cụ thể do tổ chức đặt khi vận hành.

### 1.6. Thống kê

| Khối | Tên | Số yêu cầu | Số nhóm chức năng |
|---|---|---|---|
| A | Control Panel | 46 | 10 |
| B | Core Reasoning Engine | 16 | 4 |
| C | Patch & Sandbox | 14 | 4 |
| D | Deployment & Rollback Plane | 14 | 4 |
| E | Knowledge & Data Layer | 22 | 5 |
| F | Integration Layer | 20 | 5 |
| Tổng | — | 132 | 32 |

---

## 2. KHỐI A — CONTROL PANEL

Ứng dụng nền tảng mà người dùng trực tiếp thao tác, đồng thời là bộ điều phối toàn bộ vòng đời sự cố. Đây là khối duy nhất ra quyết định về phạm vi quyền, trình tự xử lý và phê duyệt.

Tổng cộng 46 yêu cầu, chia thành 10 nhóm chức năng.

### 2.1. Xác thực & Quản lý người dùng

#### FR-A-01 — Đăng nhập qua SSO  ·  `Must`

**Mô tả.** Hỗ trợ đăng nhập bằng nhà cung cấp danh tính của tổ chức (OIDC/SAML). Không tự quản lý mật khẩu người dùng khi SSO khả dụng.

**Tiêu chí chấp nhận.** Người dùng đăng nhập thành công bằng tài khoản tổ chức; không có mật khẩu nào được lưu trong hệ thống ở luồng này.

#### FR-A-02 — Tài khoản dự phòng nội bộ  ·  `Should`

**Mô tả.** Cho phép tạo một số ít tài khoản quản trị nội bộ dùng khi SSO gặp sự cố, tránh tình huống không ai vào được hệ thống đúng lúc đang có sự cố.

**Tiêu chí chấp nhận.** Khi SSO không phản hồi, tài khoản dự phòng vẫn đăng nhập được; mọi lần dùng đều ghi nhật ký kiểm toán riêng.

#### FR-A-03 — Quản lý người dùng  ·  `Must`

**Mô tả.** Tạo, sửa, vô hiệu hoá tài khoản; gán và thu hồi vai trò. Không cho xoá cứng tài khoản đã phát sinh hành động, chỉ vô hiệu hoá.

**Tiêu chí chấp nhận.** Tài khoản bị vô hiệu hoá không đăng nhập được ngay lập tức, nhưng lịch sử hành động của họ vẫn truy vết được.

#### FR-A-04 — Phân quyền theo vai trò  ·  `Must`

**Mô tả.** Bốn vai trò: SRE trực ca, Lập trình viên, Quản lý kỹ thuật, Quản trị hệ thống. Mỗi vai trò chỉ thấy và thao tác được chức năng thuộc phạm vi của mình.

**Tiêu chí chấp nhận.** Người không thuộc vai trò Quản trị hệ thống không truy cập được màn hình cấu hình quyền hạn AI, kể cả khi gọi trực tiếp đường dẫn hoặc API.

#### FR-A-05 — Quản lý phiên đăng nhập  ·  `Must`

**Mô tả.** Tự động kết thúc phiên sau thời gian không hoạt động; cho phép đăng xuất khỏi mọi thiết bị.

**Tiêu chí chấp nhận.** Phiên đã hết hạn không thực hiện được thao tác ghi nào; thao tác bị từ chối kèm thông báo rõ ràng.

#### FR-A-06 — Gắn organization_id cho mọi thực thể  ·  `Must`

**Mô tả.** Mọi bản ghi (dịch vụ, sự cố, cấu hình, kiểm toán) đều mang organization_id ngay từ phiên bản nội bộ.

**Tiêu chí chấp nhận.** Không tồn tại bảng dữ liệu nghiệp vụ nào thiếu trường này; mọi truy vấn đều lọc theo nó.

### 2.2. Đăng ký & Quản lý dịch vụ được giám sát

#### FR-A-07 — Đăng ký dịch vụ  ·  `Must`

**Mô tả.** Khai báo một dịch vụ vào phạm vi giám sát: tên, mô tả, môi trường, mức độ quan trọng.

**Tiêu chí chấp nhận.** Cảnh báo của dịch vụ chưa đăng ký bị từ chối xử lý và ghi rõ lý do, không âm thầm bỏ qua.

#### FR-A-08 — Gắn nguồn dữ liệu cho dịch vụ  ·  `Must`

**Mô tả.** Liên kết dịch vụ với kho mã nguồn, pipeline CI/CD, nguồn log/chỉ số/dấu vết và kênh thông báo tương ứng.

**Tiêu chí chấp nhận.** Dịch vụ đang bật AutoSRE phải khai báo tối thiểu nguồn log và kho mã nguồn; thiếu thì không cho bật.

#### FR-A-09 — Gán đội sở hữu & lịch trực  ·  `Must`

**Mô tả.** Khai báo đội chịu trách nhiệm và danh sách người trực theo ca cho từng dịch vụ.

**Tiêu chí chấp nhận.** Mỗi dịch vụ luôn xác định được ai là người duyệt hợp lệ tại một thời điểm bất kỳ.

#### FR-A-10 — Bật/tắt AutoSRE theo dịch vụ  ·  `Must`

**Mô tả.** Bật hoặc tắt hoàn toàn tự động hoá cho một dịch vụ riêng lẻ, không ảnh hưởng dịch vụ khác.

**Tiêu chí chấp nhận.** Dịch vụ đã tắt không sinh pipeline xử lý nào; cảnh báo chỉ được ghi nhận và chuyển thẳng cho người.

### 2.3. Cấu hình phạm vi quyền & ngưỡng vận hành

#### FR-A-11 — Gán phạm vi quyền theo dịch vụ  ·  `Must`

**Mô tả.** Gán một trong bốn mức: Tier 1 chỉ đọc, Tier 2 được quay lui phiên bản, Tier 3 được sửa cấu hình trong whitelist, Tier 4 được tạo pull request sửa mã nguồn.

**Tiêu chí chấp nhận.** Mỗi dịch vụ có đúng một mức hiệu lực tại một thời điểm; thay đổi chỉ áp dụng từ sự cố tiếp theo, không hồi tố sự cố đang xử lý dở.

#### FR-A-12 — Khai báo whitelist cấu hình (Tier 3)  ·  `Must`

**Mô tả.** Khai báo danh sách khoá cấu hình mà AI được phép sửa. Mặc định khi chưa khai báo là danh sách rỗng.

**Tiêu chí chấp nhận.** Khoá ngoài whitelist bị chặn ở cả khối A và khối D; mặc định là chặn, không phải cho phép.

#### FR-A-13 — Cấu hình ngưỡng vận hành  ·  `Must`

**Mô tả.** Cho phép Quản trị hệ thống đặt các ngưỡng theo tổ chức: mức tin cậy tối thiểu, số lần thử lại, thời hạn chờ duyệt, mốc phần trăm lưu lượng, ngưỡng lệch chỉ số. Lưu dạng dữ liệu, không phải hằng số trong mã.

**Tiêu chí chấp nhận.** Thay đổi ngưỡng có hiệu lực mà không cần triển khai lại hệ thống.

#### FR-A-14 — Lịch sử thay đổi cấu hình  ·  `Must`

**Mô tả.** Lưu vết mọi thay đổi quyền hạn và ngưỡng: ai đổi, từ giá trị nào sang giá trị nào, lúc nào, lý do.

**Tiêu chí chấp nhận.** Từ một cấu hình hiện tại luôn truy ngược được toàn bộ lịch sử thay đổi của nó.

#### FR-A-15 — Chặn cấu hình mâu thuẫn chính sách  ·  `Should`

**Mô tả.** Đối chiếu với các quy tắc chính sách đã khai báo khi lưu và từ chối kèm lý do cụ thể.

**Tiêu chí chấp nhận.** Mọi lần từ chối đều nêu rõ quy tắc nào bị vi phạm, không báo lỗi chung chung.

### 2.4. Điều phối vòng đời sự cố

#### FR-A-16 — Tiếp nhận cảnh báo & tạo sự cố  ·  `Must`

**Mô tả.** Cung cấp điểm tiếp nhận có xác thực nguồn gửi. Mỗi cảnh báo hợp lệ tạo một bản ghi sự cố mới.

**Tiêu chí chấp nhận.** Cảnh báo từ nguồn không xác thực được bị từ chối và ghi nhật ký an ninh, không tạo sự cố.

#### FR-A-17 — Gộp cảnh báo trùng lặp  ·  `Must`

**Mô tả.** Nhiều cảnh báo cùng dịch vụ trong một cửa sổ thời gian cấu hình được sẽ gộp vào sự cố đang mở thay vì tạo mới.

**Tiêu chí chấp nhận.** Không sinh hai pipeline song song cho cùng một nguyên nhân; số lần lặp được ghi vào sự cố gốc.

#### FR-A-18 — Máy trạng thái sự cố  ·  `Must`

**Mô tả.** Quản lý vòng đời qua các trạng thái xác định: Mới, Đang chẩn đoán, Đang sinh vá, Chờ duyệt, Đang triển khai, Đã xử lý, Đã chuyển người, Đã huỷ. Chỉ cho phép các bước chuyển hợp lệ.

**Tiêu chí chấp nhận.** Không tồn tại sự cố nào ở trạng thái không xác định; mọi bước chuyển đều ghi kèm thời điểm.

#### FR-A-19 — Điều phối gọi khối B, C, D  ·  `Must`

**Mô tả.** A quyết định gọi khối nào dựa trên mức quyền của dịch vụ và kết quả bước trước. Ví dụ dịch vụ Tier 1 chỉ gọi B rồi dừng ở mức báo cáo chẩn đoán.

**Tiêu chí chấp nhận.** Với dịch vụ Tier 1 và Tier 2, khối C không bao giờ được gọi để sinh bản vá mã nguồn.

#### FR-A-20 — Xử lý đồng thời & hàng đợi  ·  `Must`

**Mô tả.** Xử lý nhiều sự cố song song với giới hạn số tác vụ đồng thời cấu hình được; sự cố vượt giới hạn xếp hàng theo mức nghiêm trọng.

**Tiêu chí chấp nhận.** Sự cố nghiêm trọng hơn được xử lý trước; không sự cố nào rơi khỏi hàng đợi mà không có trạng thái.

#### FR-A-21 — Dừng khẩn một pipeline đang chạy  ·  `Must`

**Mô tả.** Người có thẩm quyền huỷ được pipeline đang xử lý ở bất kỳ bước nào; A phát tín hiệu dừng tới khối đang thực thi.

**Tiêu chí chấp nhận.** Sau khi huỷ, không có hành động ghi nào thuộc pipeline đó được thực hiện thêm.

#### FR-A-22 — Chạy lại thủ công  ·  `Should`

**Mô tả.** Cho phép chạy lại một bước đã thất bại mà không phải tạo sự cố mới.

**Tiêu chí chấp nhận.** Lần chạy lại được ghi như một lần thử riêng biệt trong cùng sự cố, không ghi đè kết quả lần trước.

#### FR-A-23 — Bảo đảm không xử lý trùng  ·  `Must`

**Mô tả.** Cùng một cảnh báo gửi lại nhiều lần do cơ chế thử lại của hệ thống giám sát không được tạo nhiều pipeline.

**Tiêu chí chấp nhận.** Gửi lặp cùng một cảnh báo nhiều lần chỉ sinh đúng một pipeline xử lý.

### 2.5. Hàng đợi phê duyệt

#### FR-A-24 — Hàng đợi chờ duyệt  ·  `Must`

**Mô tả.** Hiển thị các bản vá đang chờ quyết định, kèm mức nghiêm trọng, thời gian chờ và thời hạn còn lại.

**Tiêu chí chấp nhận.** Người trực nhìn thấy đầy đủ các mục chờ mình xử lý, sắp theo thời hạn gần nhất.

#### FR-A-25 — Xem bằng chứng & khoá nút duyệt  ·  `Must`

**Mô tả.** Hiển thị nguyên nhân, mức tin cậy, nội dung bản vá, kết quả kiểm chứng. Nút Duyệt chỉ mở khoá sau khi người dùng đã thực sự mở xem phần bằng chứng.

**Tiêu chí chấp nhận.** Không tồn tại đường đi nào cho phép duyệt mà chưa phát sinh sự kiện đã xem bằng chứng.

#### FR-A-26 — Bắt buộc lý do khi từ chối  ·  `Must`

**Mô tả.** Khi từ chối phải chọn một lý do trong danh mục chuẩn hoá (chẩn đoán sai, bản vá sai hướng, rủi ro quá cao, đã có cách xử lý khác).

**Tiêu chí chấp nhận.** Toàn bộ quyết định từ chối đều có lý do thuộc danh mục, dùng làm dữ liệu cải thiện chất lượng chẩn đoán.

#### FR-A-27 — Đếm thời hạn duyệt & leo thang  ·  `Must`

**Mô tả.** Đếm ngược thời hạn theo cấu hình; hết hạn thì tự chuyển yêu cầu lên cấp tiếp theo trong chuỗi leo thang đã khai báo.

**Tiêu chí chấp nhận.** Không yêu cầu duyệt nào bị treo vô thời hạn; mỗi lần leo thang gửi đúng một thông báo tới cấp kế tiếp.

#### FR-A-28 — Uỷ quyền duyệt  ·  `Should`

**Mô tả.** Cho phép người trực uỷ quyền tạm thời cho người khác trong khoảng thời gian xác định.

**Tiêu chí chấp nhận.** Trong thời gian uỷ quyền, người được uỷ quyền duyệt hợp lệ; nhật ký ghi rõ đây là quyết định theo uỷ quyền và ai uỷ quyền.

### 2.6. Thông báo

#### FR-A-29 — Thông báo qua Slack kèm thao tác  ·  `Must`

**Mô tả.** Gửi thông báo có tóm tắt bằng chứng và nút Duyệt, Từ chối, Xem chi tiết ngay trong Slack.

**Tiêu chí chấp nhận.** Người trực hoàn tất được quyết định mà không bắt buộc rời Slack, trừ khi cần xem chi tiết đầy đủ.

#### FR-A-30 — Kênh thông báo dự phòng  ·  `Should`

**Mô tả.** Khi Slack không khả dụng, tự chuyển sang kênh dự phòng đã cấu hình.

**Tiêu chí chấp nhận.** Sự cố nghiêm trọng không bị bỏ sót chỉ vì một kênh thông báo gặp lỗi.

#### FR-A-31 — Định tuyến theo lịch trực  ·  `Should`

**Mô tả.** Gửi đúng người đang trực tại thời điểm phát sinh, dựa trên lịch trực khai báo ở FR-A-09.

**Tiêu chí chấp nhận.** Thông báo không gửi tràn lan cho cả đội khi chỉ cần một người xử lý.

#### FR-A-32 — Nhắc lại trước khi hết hạn  ·  `Could`

**Mô tả.** Gửi nhắc nhở khi sắp hết thời hạn duyệt, trước khi kích hoạt leo thang.

**Tiêu chí chấp nhận.** Có ít nhất một lần nhắc trước khi leo thang, tránh làm phiền cấp trên không cần thiết.

### 2.7. Bảng điều khiển & Báo cáo

#### FR-A-33 — Bảng theo dõi thời gian thực  ·  `Must`

**Mô tả.** Hiển thị các sự cố đang xử lý, đang ở bước nào, đã chạy bao lâu, đang chờ ai.

**Tiêu chí chấp nhận.** Trạng thái hiển thị phản ánh đúng trạng thái thực của pipeline tại thời điểm xem.

#### FR-A-34 — Danh sách lịch sử sự cố  ·  `Must`

**Mô tả.** Tra cứu toàn bộ sự cố đã xử lý với bộ lọc theo dịch vụ, khoảng thời gian, kết quả, người duyệt.

**Tiêu chí chấp nhận.** Kết quả lọc khớp chính xác với điều kiện đã chọn.

#### FR-A-35 — Trang chi tiết sự cố  ·  `Must`

**Mô tả.** Hiển thị dòng thời gian đầy đủ: cảnh báo gốc, dữ liệu đã dùng, giả thuyết, bản vá, kết quả kiểm chứng, quyết định duyệt, kết quả triển khai.

**Tiêu chí chấp nhận.** Từ một sự cố bất kỳ dựng lại được toàn bộ câu chuyện đã xảy ra mà không cần tra cứu hệ thống khác.

#### FR-A-36 — Báo cáo chỉ số vận hành  ·  `Should`

**Mô tả.** Tính và hiển thị bốn chỉ số DORA cùng tỷ lệ sự cố AI xử lý được so với phải chuyển người, theo thời gian và theo dịch vụ.

**Tiêu chí chấp nhận.** Toàn bộ chỉ số tính được từ dữ liệu hệ thống đã lưu, không cần nhập tay.

#### FR-A-37 — Xuất báo cáo  ·  `Could`

**Mô tả.** Xuất báo cáo tổng hợp theo khoảng thời gian ra tệp dùng được ngoài hệ thống.

**Tiêu chí chấp nhận.** Tệp xuất ra chứa đúng dữ liệu của khoảng thời gian đã chọn.

### 2.8. Kiểm toán & Minh bạch

#### FR-A-38 — Giao diện tra cứu nhật ký kiểm toán  ·  `Must`

**Mô tả.** Tra cứu mọi hành động tự động và thủ công theo sự cố, dịch vụ, người thực hiện, loại hành động, khoảng thời gian.

**Tiêu chí chấp nhận.** Mọi hành động ghi của hệ thống đều tìm lại được qua giao diện này.

#### FR-A-39 — Xem lại chuỗi suy luận của AI  ·  `Should`

**Mô tả.** Hiển thị lại từng bước suy luận đã dẫn tới giả thuyết: dữ liệu nào được dùng, sự cố cũ nào được tham chiếu, vì sao có mức tin cậy đó.

**Tiêu chí chấp nhận.** Người duyệt kiểm chứng được kết luận của AI mà không phải tin tưởng mù quáng.

#### FR-A-40 — Cảnh báo hành vi vượt quyền  ·  `Must`

**Mô tả.** Khi phát hiện một khối cố thực hiện hành động ngoài phạm vi được cấp, gửi cảnh báo mức cao nhất tới Quản trị hệ thống, độc lập với luồng leo thang thông thường.

**Tiêu chí chấp nhận.** Cảnh báo vượt quyền không xếp chung hàng đợi với thông báo thường và không bị bỏ lỡ.

### 2.9. An toàn vận hành nền tảng

#### FR-A-41 — Kill-switch toàn cục và theo dịch vụ  ·  `Must`

**Mô tả.** Dừng ngay lập tức mọi hành động tự động ở phạm vi toàn hệ thống hoặc một dịch vụ. Có hiệu lực tức thì với cả pipeline đang chạy.

**Tiêu chí chấp nhận.** Sau khi kích hoạt, không có hành động ghi nào được thực hiện thêm ở phạm vi đã dừng.

#### FR-A-42 — Chế độ quan sát (shadow mode)  ·  `Must`

**Mô tả.** Chạy toàn bộ luồng chẩn đoán và sinh vá nhưng không thực hiện thay đổi nào lên production, chỉ ghi lại điều hệ thống định làm để đối chiếu với cách con người thực sự xử lý.

**Tiêu chí chấp nhận.** Ở chế độ này khối D không nhận được lệnh thực thi nào; hệ thống vẫn ghi đủ đề xuất để đánh giá độ chính xác.

#### FR-A-43 — Cửa sổ đóng băng triển khai  ·  `Should`

**Mô tả.** Khai báo các khoảng thời gian cấm triển khai tự động. Trong khoảng này hệ thống vẫn chẩn đoán nhưng không triển khai.

**Tiêu chí chấp nhận.** Không lần triển khai tự động nào rơi vào cửa sổ đóng băng đã khai báo.

#### FR-A-44 — Theo dõi sức khoẻ các khối  ·  `Must`

**Mô tả.** Hiển thị trạng thái kết nối và tình trạng hoạt động của khối B, C, D; cảnh báo khi một khối không phản hồi.

**Tiêu chí chấp nhận.** Khi một khối chết, A phát hiện và chuyển sự cố sang xử lý thủ công thay vì treo vô hạn.

### 2.10. Quản trị tích hợp

#### FR-A-45 — Cấu hình kết nối hệ thống ngoài  ·  `Must`

**Mô tả.** Khai báo và lưu trữ an toàn thông tin kết nối tới hệ thống giám sát, Git/CI-CD, Slack. Thông tin nhạy cảm không hiển thị lại dạng rõ sau khi lưu.

**Tiêu chí chấp nhận.** Sau khi lưu, giao diện chỉ hiển thị dạng che; không màn hình nào cho phép đọc lại giá trị gốc.

#### FR-A-46 — Kiểm tra kết nối  ·  `Should`

**Mô tả.** Kiểm tra thử một kết nối và hiển thị kết quả kèm thông báo lỗi cụ thể nếu thất bại.

**Tiêu chí chấp nhận.** Người quản trị xác định được nguyên nhân lỗi kết nối mà không cần đọc nhật ký hệ thống.

---

## 3. KHỐI B — CORE REASONING ENGINE

Worker chẩn đoán. Chỉ hoạt động khi được khối A giao việc; không tự khởi động và không tự quyết định hành động lên hệ thống thật.

Tổng cộng 16 yêu cầu, chia thành 4 nhóm chức năng.

### 3.1. Giao tiếp & Thu thập dữ liệu

#### FR-B-01 — Nhận yêu cầu chẩn đoán từ A  ·  `Must`

**Mô tả.** Cung cấp giao diện lập trình nhận yêu cầu gồm mã sự cố, dịch vụ, khung thời gian, mức quyền hiện hành. Không nhận yêu cầu từ nguồn nào khác.

**Tiêu chí chấp nhận.** Yêu cầu không đến từ A bị từ chối; mỗi yêu cầu trả về mã tác vụ để A theo dõi tiến độ.

#### FR-B-02 — Thu thập log  ·  `Must`

**Mô tả.** Truy vấn hệ thống log tập trung theo dịch vụ và khung thời gian, xử lý phân trang để không bỏ sót dữ liệu.

**Tiêu chí chấp nhận.** Dữ liệu thu được bao phủ liền mạch toàn bộ khung thời gian, không có khoảng trống do giới hạn phân trang.

#### FR-B-03 — Thu thập chỉ số vận hành  ·  `Must`

**Mô tả.** Truy vấn các chỉ số của dịch vụ bị ảnh hưởng và các dịch vụ phụ thuộc trực tiếp.

**Tiêu chí chấp nhận.** Dữ liệu trả về đúng dịch vụ và khung thời gian, không lẫn dữ liệu dịch vụ khác.

#### FR-B-04 — Thu thập dấu vết phân tán  ·  `Should`

**Mô tả.** Lấy dấu vết các yêu cầu lỗi hoặc quá hạn trong khung thời gian sự cố, nếu tổ chức có hệ thống tracing.

**Tiêu chí chấp nhận.** Khi tổ chức chưa triển khai tracing, hệ thống bỏ qua bước này một cách tường minh và ghi rõ, không coi là lỗi.

#### FR-B-05 — Thu thập mã nguồn & lịch sử triển khai  ·  `Must`

**Mô tả.** Lấy các thay đổi mã nguồn và lần triển khai gần nhất của dịch vụ, kèm nội dung khác biệt giữa các phiên bản.

**Tiêu chí chấp nhận.** Danh sách trả về sắp theo thời gian giảm dần và mở được nội dung thay đổi tương ứng.

#### FR-B-06 — Chuẩn hoá dữ liệu đa nguồn  ·  `Must`

**Mô tả.** Chuyển log, chỉ số, dấu vết, thay đổi mã nguồn về một cấu trúc ngữ cảnh sự cố thống nhất trước khi phân tích.

**Tiêu chí chấp nhận.** Toàn bộ dữ liệu thu thập được ánh xạ vào cấu trúc thống nhất; nguồn nào thiếu thì đánh dấu rõ là thiếu, không để trống mập mờ.

### 3.2. Bảo vệ dữ liệu nhạy cảm

#### FR-B-07 — Phát hiện dữ liệu nhạy cảm  ·  `Must`

**Mô tả.** Quét toàn bộ dữ liệu đã thu thập để phát hiện khoá bí mật, token, thông tin định danh cá nhân.

**Tiêu chí chấp nhận.** Bộ kiểm thử dữ liệu nhạy cảm mẫu được phát hiện đầy đủ trước khi hệ thống được phép chạy thật.

#### FR-B-08 — Che dữ liệu trước khi rời ranh giới nội bộ  ·  `Must`

**Mô tả.** Thay thế dữ liệu nhạy cảm bằng ký hiệu thay thế trước khi gửi tới mô hình ngôn ngữ hoặc hiển thị cho người dùng. Áp dụng ở mọi đường ra, không ngoại lệ.

**Tiêu chí chấp nhận.** Không dữ liệu nhạy cảm dạng rõ nào xuất hiện trong nội dung gửi ra ngoài hoặc trong bằng chứng hiển thị.

#### FR-B-09 — Ghi nhận hoạt động che dữ liệu  ·  `Should`

**Mô tả.** Ghi lại số lượng và loại dữ liệu đã che phục vụ kiểm toán bảo mật, nhưng không ghi giá trị gốc dưới bất kỳ hình thức nào.

**Tiêu chí chấp nhận.** Bản ghi kiểm toán không chứa giá trị gốc, kể cả trong nhật ký gỡ lỗi.

### 3.3. Chẩn đoán

#### FR-B-10 — Tìm sự cố tương tự  ·  `Must`

**Mô tả.** Truy vấn kho tri thức tìm các sự cố cũ có triệu chứng tương đồng, trả về kèm mức độ tương đồng.

**Tiêu chí chấp nhận.** Kết quả sắp theo mức tương đồng giảm dần; kho rỗng thì trả danh sách rỗng tường minh.

#### FR-B-11 — Phân loại nhanh trước khi phân tích sâu  ·  `Should`

**Mô tả.** Với lỗi đã có dấu hiệu nhận diện rõ ràng, dùng lớp đối chiếu mẫu nhanh để kết luận, chỉ chuyển sang phân tích bằng mô hình ngôn ngữ khi lớp đầu không khớp.

**Tiêu chí chấp nhận.** Lỗi có mẫu nhận diện sẵn được kết luận mà không cần gọi mô hình ngôn ngữ.

#### FR-B-12 — Sinh giả thuyết nguyên nhân gốc  ·  `Must`

**Mô tả.** Sinh một hoặc nhiều giả thuyết, mỗi giả thuyết bắt buộc kèm trích dẫn bằng chứng cụ thể từ dữ liệu đã thu thập.

**Tiêu chí chấp nhận.** Không giả thuyết nào được trả về nếu thiếu ít nhất một trích dẫn bằng chứng cụ thể.

#### FR-B-13 — Tính mức độ tin cậy  ·  `Must`

**Mô tả.** Tính điểm tin cậy định lượng cho từng giả thuyết dựa trên độ khớp bằng chứng và mức tương đồng với tiền lệ đã được xác nhận đúng.

**Tiêu chí chấp nhận.** Mức tin cậy luôn trả về cùng giả thuyết; không có trường hợp trả giả thuyết mà giấu điểm số.

#### FR-B-14 — Ghi lại chuỗi suy luận  ·  `Must`

**Mô tả.** Lưu đầy đủ các bước dẫn tới kết luận để khối A hiển thị lại cho người duyệt kiểm chứng.

**Tiêu chí chấp nhận.** Mọi giả thuyết đều truy ngược được về dữ liệu nguồn và các bước lập luận đã dùng.

#### FR-B-15 — Trả kết quả không đủ tin cậy một cách tường minh  ·  `Must`

**Mô tả.** Khi không đạt mức tin cậy tối thiểu, trả về kết luận không đủ căn cứ kèm lý do và các giả thuyết yếu để tham khảo. Không đưa ra phỏng đoán như thể chắc chắn.

**Tiêu chí chấp nhận.** Trường hợp không đủ tin cậy được A nhận biết rõ ràng và chuyển thẳng sang leo thang, không đi tiếp sang sinh bản vá.

### 3.4. Kiểm soát tài nguyên

#### FR-B-16 — Giới hạn tài nguyên & huỷ tác vụ  ·  `Must`

**Mô tả.** Áp trần chi phí và thời gian cho mỗi lần chẩn đoán, dừng và báo về A khi vượt trần. Nhận và tuân thủ tín hiệu huỷ từ A tại bất kỳ thời điểm nào.

**Tiêu chí chấp nhận.** Một lần chẩn đoán không thể chạy vô hạn; khi A ra lệnh huỷ, tác vụ dừng và không tiêu tốn thêm tài nguyên.

---

## 4. KHỐI C — PATCH & SANDBOX

Worker sinh bản vá và kiểm chứng trong môi trường cô lập. Bắt buộc chạy trong hạ tầng của tổ chức vận hành vì có quyền đọc mã nguồn. Không có quyền ghi vào production.

Tổng cộng 14 yêu cầu, chia thành 4 nhóm chức năng.

### 4.1. Sinh bản vá

#### FR-C-01 — Nhận yêu cầu sinh vá từ A  ·  `Must`

**Mô tả.** Nhận yêu cầu gồm giả thuyết nguyên nhân, dữ liệu ngữ cảnh và mức quyền hiện hành của dịch vụ. Chỉ nhận từ A.

**Tiêu chí chấp nhận.** Yêu cầu thiếu giả thuyết nguyên nhân bị từ chối, khối C không tự suy diễn thay.

#### FR-C-02 — Sinh bản vá đúng loại theo mức quyền  ·  `Must`

**Mô tả.** Tuỳ mức quyền mà sinh loại vá tương ứng: kế hoạch quay lui (Tier 2), thay đổi cấu hình (Tier 3), thay đổi mã nguồn (Tier 4).

**Tiêu chí chấp nhận.** Loại bản vá sinh ra luôn nằm trong phạm vi quyền được cấp cho dịch vụ đó.

#### FR-C-03 — Từ chối sinh vá vượt quyền  ·  `Must`

**Mô tả.** Nếu yêu cầu đòi loại vá vượt quá mức quyền, từ chối và báo về A thay vì tự hạ cấp hoặc tự ý thực hiện.

**Tiêu chí chấp nhận.** Không bản vá nào vượt quyền được sinh ra, kể cả khi A gửi yêu cầu sai.

#### FR-C-04 — Gắn bản vá với giả thuyết nguyên nhân  ·  `Must`

**Mô tả.** Mỗi bản vá phải liên kết ngược về đúng giả thuyết đã dẫn tới nó.

**Tiêu chí chấp nhận.** Từ bản vá luôn truy ngược được giả thuyết và bằng chứng tương ứng.

### 4.2. Môi trường kiểm chứng

#### FR-C-05 — Cấp phát môi trường cô lập  ·  `Must`

**Mô tả.** Tạo môi trường thực thi cô lập mô phỏng dịch vụ bị lỗi, riêng cho từng lần kiểm chứng.

**Tiêu chí chấp nhận.** Hai lần kiểm chứng khác nhau không dùng chung môi trường và không ảnh hưởng lẫn nhau.

#### FR-C-06 — Bảo đảm không chạm production  ·  `Must`

**Mô tả.** Môi trường kiểm chứng không có đường kết nối nào tới hệ thống production, kể cả kết nối chỉ đọc.

**Tiêu chí chấp nhận.** Kiểm tra tự động xác nhận không tồn tại kết nối tới production trong suốt vòng đời môi trường.

#### FR-C-07 — Nạp dữ liệu và tải mô phỏng  ·  `Should`

**Mô tả.** Nạp dữ liệu mẫu và phát lại lưu lượng đã ghi nhận quanh thời điểm sự cố để tái tạo điều kiện gần thực tế.

**Tiêu chí chấp nhận.** Dữ liệu nạp vào đã được che thông tin nhạy cảm trước khi đưa vào môi trường kiểm chứng.

#### FR-C-08 — Tái hiện lỗi gốc trước khi vá  ·  `Must`

**Mô tả.** Trước khi áp bản vá, chạy kịch bản kiểm thử để chứng minh nó thực sự tái hiện được triệu chứng lỗi. Nếu không tái hiện được thì dừng, vì khi đó kết quả sau khi vá không có giá trị chứng minh.

**Tiêu chí chấp nhận.** Bản vá chỉ hợp lệ khi kịch bản kiểm thử THẤT BẠI trước khi vá và THÀNH CÔNG sau khi vá.

#### FR-C-09 — Áp bản vá & chạy kiểm thử  ·  `Must`

**Mô tả.** Áp bản vá vào môi trường kiểm chứng, chạy bộ kiểm thử tái hiện lỗi cùng bộ kiểm thử hồi quy sẵn có của dịch vụ.

**Tiêu chí chấp nhận.** Kết quả phân biệt rõ hai điều: lỗi gốc đã hết, và không phát sinh lỗi mới ở phần chức năng khác.

#### FR-C-10 — Ghi nhận kết quả kiểm chứng  ·  `Must`

**Mô tả.** Lưu kết quả đạt hoặc không đạt kèm toàn bộ nhật ký thực thi làm bằng chứng.

**Tiêu chí chấp nhận.** Từ kết quả luôn mở lại được nhật ký chi tiết của lần chạy tương ứng.

### 4.3. Kiểm soát vòng lặp & tài nguyên

#### FR-C-11 — Giới hạn số lần thử lại  ·  `Must`

**Mô tả.** Khi kiểm chứng thất bại, được điều chỉnh và thử lại trong giới hạn số lần do A cấu hình; hết giới hạn thì dừng và báo về A.

**Tiêu chí chấp nhận.** Sau số lần thất bại đã cấu hình, khối C dừng hẳn và không tự thử thêm.

#### FR-C-12 — Thu hồi môi trường sau khi xong  ·  `Must`

**Mô tả.** Giải phóng toàn bộ tài nguyên sau khi kiểm chứng kết thúc, kể cả khi kết thúc do lỗi hoặc bị huỷ.

**Tiêu chí chấp nhận.** Không tồn tại môi trường kiểm chứng nào còn sống sau khi tác vụ đã kết thúc.

#### FR-C-13 — Quản lý hạn mức tài nguyên  ·  `Should`

**Mô tả.** Giới hạn số môi trường chạy đồng thời để không cạn tài nguyên hạ tầng; vượt hạn mức thì xếp hàng.

**Tiêu chí chấp nhận.** Việc kiểm chứng nhiều sự cố cùng lúc không làm cạn tài nguyên của hệ thống vận hành.

### 4.4. Kết quả đầu ra

#### FR-C-14 — Đóng gói bằng chứng & tạo pull request nháp  ·  `Must`

**Mô tả.** Tổng hợp giả thuyết, bản vá, kết quả kiểm chứng thành gói bằng chứng chuẩn hoá trả về A; đồng thời tạo pull request ở trạng thái nháp trên kho mã nguồn nhưng không tự hợp nhất.

**Tiêu chí chấp nhận.** Pull request được tạo luôn ở trạng thái chờ; không tồn tại đường đi nào cho phép khối C tự hợp nhất vào nhánh chính.

---

## 5. KHỐI D — DEPLOYMENT & ROLLBACK PLANE

Khối duy nhất được phép ghi vào production. Toàn bộ yêu cầu thiên về kiểm soát và khả năng dừng lại, hơn là khả năng làm được nhiều việc.

Tổng cộng 14 yêu cầu, chia thành 4 nhóm chức năng.

### 5.1. Kiểm soát đầu vào

#### FR-D-01 — Chỉ nhận lệnh kèm chứng thực phê duyệt  ·  `Must`

**Mô tả.** Mỗi lệnh thực thi phải kèm chứng thực phê duyệt do A cấp, gắn với đúng bản vá, đúng dịch vụ, và có thời hạn hiệu lực.

**Tiêu chí chấp nhận.** Lệnh không có chứng thực hợp lệ bị từ chối và ghi cảnh báo an ninh.

#### FR-D-02 — Từ chối chứng thực hết hạn hoặc dùng lại  ·  `Must`

**Mô tả.** Chứng thực đã dùng hoặc quá hạn không được chấp nhận lần nữa.

**Tiêu chí chấp nhận.** Cùng một chứng thực không thể kích hoạt hai lần triển khai.

#### FR-D-03 — Kiểm tra lại phạm vi quyền khi thực thi  ·  `Must`

**Mô tả.** Trước khi ghi, kiểm tra lại mức quyền và whitelist hiện hành, vì cấu hình có thể đã thay đổi sau thời điểm phê duyệt.

**Tiêu chí chấp nhận.** Hành động vượt phạm vi quyền bị chặn tại khối D ngay cả khi đã được phê duyệt trước đó.

#### FR-D-04 — Tôn trọng kill-switch và chế độ quan sát  ·  `Must`

**Mô tả.** Kiểm tra trạng thái kill-switch và chế độ quan sát trước mỗi hành động ghi.

**Tiêu chí chấp nhận.** Khi kill-switch bật hoặc đang ở chế độ quan sát, khối D không thực hiện bất kỳ hành động ghi nào.

### 5.2. Thực thi thay đổi

#### FR-D-05 — Hợp nhất pull request đã duyệt  ·  `Must`

**Mô tả.** Hợp nhất bản vá mã nguồn đã được phê duyệt và kích hoạt pipeline triển khai tương ứng.

**Tiêu chí chấp nhận.** Chỉ pull request có chứng thực phê duyệt hợp lệ mới được hợp nhất.

#### FR-D-06 — Áp dụng thay đổi cấu hình  ·  `Must`

**Mô tả.** Thực hiện thay đổi cấu hình nằm trong whitelist, lưu lại giá trị trước khi đổi để phục vụ hoàn tác.

**Tiêu chí chấp nhận.** Mọi thay đổi cấu hình đều hoàn tác được về giá trị trước đó.

#### FR-D-07 — Thực hiện quay lui phiên bản  ·  `Must`

**Mô tả.** Đưa dịch vụ về phiên bản trước đã biết là ổn định.

**Tiêu chí chấp nhận.** Phiên bản đích của thao tác quay lui phải là phiên bản đã từng chạy ổn định, không phải phiên bản tuỳ ý.

#### FR-D-08 — Triển khai theo từng mốc lưu lượng  ·  `Must`

**Mô tả.** Đưa thay đổi ra theo các mốc phần trăm lưu lượng đã cấu hình, dừng lại chờ đánh giá ở mỗi mốc.

**Tiêu chí chấp nhận.** Không lần triển khai nào nhảy thẳng lên toàn bộ lưu lượng mà bỏ qua các mốc trung gian.

### 5.3. Giám sát & Hoàn tác

#### FR-D-09 — Thu thập chỉ số sau triển khai  ·  `Must`

**Mô tả.** Theo dõi tỷ lệ lỗi, độ trễ và các chỉ số then chốt của phần lưu lượng đã nhận thay đổi, so sánh với mức nền trước khi vá.

**Tiêu chí chấp nhận.** Mỗi mốc triển khai có báo cáo so sánh trước và sau, trước khi được phép sang mốc kế tiếp.

#### FR-D-10 — Tự động hoàn tác khi lệch ngưỡng  ·  `Must`

**Mô tả.** Khi chỉ số vượt ngưỡng lệch cho phép, tự động quay lui về trạng thái ổn định và báo động cho người trực.

**Tiêu chí chấp nhận.** Việc hoàn tác diễn ra không cần chờ con người xác nhận, vì đây là tình huống đang gây thiệt hại.

#### FR-D-11 — Hoàn tác theo lệnh thủ công  ·  `Must`

**Mô tả.** Cho phép người có thẩm quyền ra lệnh quay lui bất cứ lúc nào, kể cả khi các chỉ số vẫn trong ngưỡng.

**Tiêu chí chấp nhận.** Lệnh quay lui thủ công được ưu tiên thực hiện ngay, không xếp hàng chờ.

#### FR-D-12 — Tôn trọng cửa sổ đóng băng  ·  `Should`

**Mô tả.** Không triển khai tự động trong các khoảng thời gian bị đóng băng; xếp lại chờ hết cửa sổ hoặc chờ người quyết định.

**Tiêu chí chấp nhận.** Không triển khai tự động nào rơi vào cửa sổ đóng băng đã khai báo.

### 5.4. Chống trùng lặp & Báo cáo trạng thái

#### FR-D-13 — Chống thực thi trùng lặp  ·  `Must`

**Mô tả.** Cùng một bản vá không được triển khai hai lần do gửi lại lệnh hoặc lỗi mạng.

**Tiêu chí chấp nhận.** Gửi lặp cùng một lệnh chỉ sinh đúng một lần thực thi.

#### FR-D-14 — Báo cáo tiến trình & ghi kiểm toán  ·  `Must`

**Mô tả.** Báo trạng thái từng mốc triển khai về A theo thời gian thực; ghi nhật ký kiểm toán cho mọi hành động ghi kèm chứng thực phê duyệt tương ứng.

**Tiêu chí chấp nhận.** Từ nhật ký kiểm toán luôn xác định được ai duyệt, dựa trên bằng chứng nào, hệ thống đã làm gì lên môi trường nào.

---

## 6. KHỐI E — KNOWLEDGE & DATA LAYER

Tầng dữ liệu dùng chung cho cả bốn khối A, B, C, D: sự cố, tri thức tích luỹ, nhật ký kiểm toán và cấu hình. Bốn khối kia không truy cập trực tiếp cơ sở dữ liệu mà chỉ đi qua giao diện dữ liệu do khối E cung cấp.

Tổng cộng 22 yêu cầu, chia thành 5 nhóm chức năng.

### 6.1. Lưu trữ sự cố

#### FR-E-01 — Lưu bản ghi sự cố  ·  `Must`

**Mô tả.** Lưu toàn bộ vòng đời một sự cố: nguồn cảnh báo, dịch vụ, mức nghiêm trọng, các mốc thời gian, trạng thái hiện tại và toàn bộ lịch sử chuyển trạng thái.

**Tiêu chí chấp nhận.** Từ một sự cố bất kỳ dựng lại được đầy đủ trình tự đã diễn ra kèm thời điểm của từng bước.

#### FR-E-02 — Lưu chuỗi suy luận  ·  `Must`

**Mô tả.** Lưu các bước suy luận do khối B sinh ra: dữ liệu đã dùng, sự cố cũ đã tham chiếu, giả thuyết, mức tin cậy và căn cứ của mức tin cậy đó.

**Tiêu chí chấp nhận.** Chuỗi suy luận truy xuất lại được nguyên vẹn kể cả sau khi sự cố đã đóng, phục vụ FR-A-39.

#### FR-E-03 — Lưu bản vá & kết quả kiểm chứng  ·  `Must`

**Mô tả.** Lưu nội dung bản vá, loại vá, kết quả từng lần kiểm chứng kèm nhật ký thực thi và liên kết tới pull request tương ứng.

**Tiêu chí chấp nhận.** Mỗi bản vá truy được về giả thuyết sinh ra nó và toàn bộ các lần kiểm chứng đã chạy.

#### FR-E-04 — Lưu quyết định phê duyệt  ·  `Must`

**Mô tả.** Lưu người duyệt, thời điểm, quyết định, lý do từ chối nếu có, và việc quyết định có phải theo uỷ quyền hay không.

**Tiêu chí chấp nhận.** Không có bản vá nào được triển khai mà thiếu bản ghi quyết định tương ứng.

#### FR-E-05 — Truy vấn & lọc sự cố  ·  `Must`

**Mô tả.** Cung cấp khả năng truy vấn theo dịch vụ, khoảng thời gian, trạng thái, kết quả, người duyệt, mức nghiêm trọng và tổ hợp các tiêu chí này.

**Tiêu chí chấp nhận.** Kết quả truy vấn khớp chính xác điều kiện lọc và có phân trang ổn định khi dữ liệu lớn.

### 6.2. Kho tri thức & Tìm kiếm ngữ nghĩa

#### FR-E-06 — Sinh và lưu biểu diễn ngữ nghĩa  ·  `Must`

**Mô tả.** Với mỗi sự cố đã đóng, sinh biểu diễn ngữ nghĩa từ triệu chứng và nguyên nhân, lưu cùng bản ghi gốc.

**Tiêu chí chấp nhận.** Sự cố đã đóng đều có biểu diễn ngữ nghĩa tương ứng và tìm kiếm được ở lần sau.

#### FR-E-07 — Tìm kiếm ngữ nghĩa  ·  `Must`

**Mô tả.** Trả về danh sách sự cố tương tự nhất kèm điểm tương đồng, giới hạn số lượng cấu hình được.

**Tiêu chí chấp nhận.** Kết quả sắp theo điểm tương đồng giảm dần; kho rỗng trả danh sách rỗng tường minh, không báo lỗi.

#### FR-E-08 — Đánh dấu bản ghi đã xác nhận sai  ·  `Must`

**Mô tả.** Cho phép con người đánh dấu một bản ghi có nguyên nhân từng bị kết luận sai. Bản ghi đó bị loại khỏi kết quả tìm kiếm dùng làm tiền lệ tin cậy nhưng vẫn giữ lại để tra cứu lịch sử.

**Tiêu chí chấp nhận.** Bản ghi đã đánh dấu sai không còn được trả về như tiền lệ đáng tin cậy trong bất kỳ lần tìm kiếm nào sau đó.

#### FR-E-09 — Gắn nhãn kết quả cuối  ·  `Must`

**Mô tả.** Mỗi sự cố khi đóng được gắn nhãn: AI chẩn đoán đúng, chẩn đoán sai, hoặc không xác định được. Nhãn lấy từ quyết định của người duyệt và kết quả triển khai thực tế.

**Tiêu chí chấp nhận.** Tỷ lệ chẩn đoán đúng tính được trực tiếp từ dữ liệu này, không cần thống kê thủ công.

#### FR-E-10 — Tái lập chỉ mục khi đổi mô hình nhúng  ·  `Should`

**Mô tả.** Khi mô hình sinh biểu diễn ngữ nghĩa thay đổi phiên bản, hỗ trợ sinh lại chỉ mục cho toàn bộ kho mà không mất dữ liệu gốc và không phải dừng hệ thống.

**Tiêu chí chấp nhận.** Sau khi tái lập chỉ mục, các sự cố cũ vẫn tìm kiếm được bình thường; dữ liệu gốc không bị thay đổi.

#### FR-E-11 — Phát hiện bản ghi trùng lặp & mâu thuẫn  ·  `Should`

**Mô tả.** Phát hiện các bản ghi mô tả cùng một sự cố hoặc có kết luận nguyên nhân mâu thuẫn nhau, đưa vào danh sách chờ con người rà soát.

**Tiêu chí chấp nhận.** Danh sách cần rà soát được sinh định kỳ, giúp ngăn kho tri thức tích tụ nhiễu theo thời gian.

### 6.3. Nhật ký kiểm toán

#### FR-E-12 — Lưu nhật ký chỉ ghi thêm  ·  `Must`

**Mô tả.** Bản ghi kiểm toán chỉ được thêm mới, không cho phép sửa hoặc xoá qua bất kỳ giao diện nào, kể cả bởi quản trị viên cao nhất.

**Tiêu chí chấp nhận.** Không tồn tại thao tác sửa hoặc xoá bản ghi kiểm toán trong toàn hệ thống.

#### FR-E-13 — Bảo đảm toàn vẹn nhật ký  ·  `Should`

**Mô tả.** Áp dụng cơ chế kiểm tra toàn vẹn (chuỗi giá trị băm hoặc tương đương) để phát hiện nếu nhật ký bị can thiệp ở tầng lưu trữ.

**Tiêu chí chấp nhận.** Bất kỳ thay đổi nào ở tầng dưới đều bị phát hiện khi chạy kiểm tra toàn vẹn.

#### FR-E-14 — Truy vấn nhật ký đa chiều  ·  `Must`

**Mô tả.** Truy vấn theo sự cố, dịch vụ, người thực hiện, loại hành động, khoảng thời gian và tổ hợp các tiêu chí.

**Tiêu chí chấp nhận.** Phục vụ được FR-A-38 mà không cần truy cập trực tiếp tầng lưu trữ.

#### FR-E-15 — Chính sách lưu giữ & lưu trữ lạnh  ·  `Should`

**Mô tả.** Nhật ký cũ được chuyển sang lưu trữ chi phí thấp theo thời hạn cấu hình được, nhưng vẫn truy xuất lại được khi cần kiểm toán.

**Tiêu chí chấp nhận.** Dữ liệu đã chuyển sang lưu trữ lạnh vẫn lấy lại được, không bị mất.

### 6.4. Kho cấu hình

#### FR-E-16 — Lưu cấu hình theo phiên bản  ·  `Must`

**Mô tả.** Mọi cấu hình quyền hạn và ngưỡng được lưu dạng có phiên bản, mỗi lần thay đổi tạo một phiên bản mới thay vì ghi đè.

**Tiêu chí chấp nhận.** Không có thay đổi cấu hình nào làm mất giá trị trước đó.

#### FR-E-17 — Truy xuất cấu hình tại một thời điểm  ·  `Must`

**Mô tả.** Cho phép hỏi: tại thời điểm sự cố X xảy ra, dịch vụ Y đang ở mức quyền nào, ngưỡng nào đang áp dụng.

**Tiêu chí chấp nhận.** Khi kiểm toán một sự cố cũ, xác định được chính xác cấu hình có hiệu lực lúc đó, không phải cấu hình hiện tại.

#### FR-E-18 — Lưu bí mật kết nối tách biệt  ·  `Must`

**Mô tả.** Thông tin xác thực tới hệ thống ngoài được lưu mã hoá, tách khỏi dữ liệu nghiệp vụ thông thường, và không đọc lại được dạng rõ qua giao diện.

**Tiêu chí chấp nhận.** Không tồn tại đường đi nào cho phép đọc lại giá trị gốc của bí mật đã lưu.

### 6.5. Cô lập dữ liệu & Vòng đời dữ liệu

#### FR-E-19 — Cô lập dữ liệu theo tổ chức  ·  `Must`

**Mô tả.** Mọi truy vấn bắt buộc lọc theo organization_id ở tầng dữ liệu, không phụ thuộc việc tầng ứng dụng có nhớ lọc hay không.

**Tiêu chí chấp nhận.** Truy vấn thiếu điều kiện tổ chức bị chặn ở tầng dữ liệu, không trả về dữ liệu của tổ chức khác.

#### FR-E-20 — Chính sách lưu giữ & xoá dữ liệu  ·  `Should`

**Mô tả.** Cho phép khai báo thời hạn lưu giữ theo loại dữ liệu và thực hiện xoá khi hết hạn, trừ dữ liệu kiểm toán có quy định riêng.

**Tiêu chí chấp nhận.** Dữ liệu hết hạn được xoá theo đúng chính sách; dữ liệu kiểm toán không bị xoá nhầm theo chính sách chung.

#### FR-E-21 — Sao lưu & khôi phục  ·  `Must`

**Mô tả.** Sao lưu định kỳ toàn bộ tầng dữ liệu và có quy trình khôi phục đã được kiểm chứng bằng diễn tập thực tế.

**Tiêu chí chấp nhận.** Việc khôi phục được diễn tập thành công ít nhất một lần trước khi hệ thống chạy thật.

#### FR-E-22 — Giao diện dữ liệu thống nhất  ·  `Must`

**Mô tả.** Cung cấp một giao diện dữ liệu duy nhất cho A, B, C, D. Bốn khối này không được kết nối trực tiếp tới cơ sở dữ liệu.

**Tiêu chí chấp nhận.** Không khối nào ngoài E chứa chuỗi kết nối cơ sở dữ liệu hoặc câu truy vấn trực tiếp.

---

## 7. KHỐI F — INTEGRATION LAYER

Tầng chuyển đổi giữa AutoSRE và thế giới bên ngoài: hệ thống giám sát, kho mã nguồn, CI/CD, kênh chat, môi trường production. Adapter chỉ dịch dữ liệu, không chứa logic nghiệp vụ.

Tổng cộng 20 yêu cầu, chia thành 5 nhóm chức năng.

### 7.1. Khung adapter

#### FR-F-01 — Định nghĩa giao diện adapter chuẩn  ·  `Must`

**Mô tả.** Định nghĩa giao diện chuẩn cho từng loại nguồn: giám sát/cảnh báo, log, chỉ số, dấu vết, kho mã nguồn, CI/CD, kênh chat, đích triển khai.

**Tiêu chí chấp nhận.** Thêm một nhà cung cấp mới cùng loại chỉ cần hiện thực giao diện tương ứng, không sửa lõi hệ thống.

#### FR-F-02 — Nạp adapter dạng cắm thêm  ·  `Must`

**Mô tả.** Adapter được nạp như thành phần cắm thêm, bật/tắt qua cấu hình, không cần biên dịch lại hệ thống.

**Tiêu chí chấp nhận.** Bật một adapter mới không đòi hỏi triển khai lại các khối A, B, C, D.

#### FR-F-03 — Khai báo năng lực  ·  `Must`

**Mô tả.** Mỗi adapter tự khai báo nó hỗ trợ được những thao tác nào, để khối A biết chức năng nào khả dụng với tổ chức đang dùng.

**Tiêu chí chấp nhận.** Khi một tổ chức chưa có hệ thống tracing, giao diện không hiển thị chức năng phụ thuộc tracing như thể nó đang hoạt động.

#### FR-F-04 — Phiên bản hoá adapter  ·  `Should`

**Mô tả.** Adapter có phiên bản riêng; nâng cấp một adapter không làm hỏng các adapter khác đang chạy.

**Tiêu chí chấp nhận.** Nhiều phiên bản adapter cùng loại có thể tồn tại song song trong giai đoạn chuyển đổi.

### 7.2. Chuẩn hoá dữ liệu

#### FR-F-05 — Ánh xạ về mô hình dữ liệu chuẩn  ·  `Must`

**Mô tả.** Chuyển dữ liệu từ định dạng riêng của từng nhà cung cấp về mô hình chuẩn nội bộ trước khi giao cho khối B.

**Tiêu chí chấp nhận.** Khối B không chứa bất kỳ đoạn xử lý nào phụ thuộc định dạng riêng của một nhà cung cấp cụ thể.

#### FR-F-06 — Đánh dấu trường không hỗ trợ  ·  `Must`

**Mô tả.** Khi nguồn dữ liệu không cung cấp một trường nào đó, đánh dấu rõ là không có, không điền giá trị mặc định để lấp chỗ trống.

**Tiêu chí chấp nhận.** Khối B phân biệt được ba trạng thái: có dữ liệu, dữ liệu bằng không, và không có dữ liệu — vì ba trạng thái này dẫn tới kết luận chẩn đoán khác nhau.

#### FR-F-07 — Chuẩn hoá dấu thời gian  ·  `Must`

**Mô tả.** Đưa mọi dấu thời gian về một múi giờ chuẩn, xử lý sai lệch đồng hồ giữa các hệ thống nguồn.

**Tiêu chí chấp nhận.** Các sự kiện từ nhiều nguồn khác nhau xếp được theo đúng trình tự thời gian thực tế đã xảy ra.

### 7.3. Kết nối & Xác thực

#### FR-F-08 — Quản lý bí mật kết nối  ·  `Must`

**Mô tả.** Lấy thông tin xác thực từ kho bí mật của khối E, không lưu trong tệp cấu hình và không ghi ra nhật ký.

**Tiêu chí chấp nhận.** Không xuất hiện thông tin xác thực dạng rõ trong bất kỳ nhật ký hoặc thông báo lỗi nào.

#### FR-F-09 — Hỗ trợ nhiều cơ chế xác thực  ·  `Should`

**Mô tả.** Hỗ trợ các cơ chế phổ biến: khoá tĩnh, OAuth, chứng chỉ hai chiều, tài khoản dịch vụ.

**Tiêu chí chấp nhận.** Tích hợp được với hệ thống ngoài mà không buộc tổ chức hạ thấp tiêu chuẩn xác thực của họ.

#### FR-F-10 — Xoay vòng khoá không gián đoạn  ·  `Should`

**Mô tả.** Hỗ trợ thay khoá xác thực mà không phải dừng hệ thống.

**Tiêu chí chấp nhận.** Trong lúc xoay vòng khoá, không có yêu cầu nào bị thất bại do xác thực.

#### FR-F-11 — Nguyên tắc đặc quyền tối thiểu  ·  `Must`

**Mô tả.** Mỗi adapter chỉ yêu cầu tập quyền tối thiểu cần cho chức năng của nó; adapter đọc log không xin quyền ghi.

**Tiêu chí chấp nhận.** Không adapter nào nắm quyền vượt quá phạm vi chức năng đã khai báo ở FR-F-03.

### 7.4. Độ bền & Kiểm soát lỗi

#### FR-F-12 — Thử lại có kiểm soát  ·  `Must`

**Mô tả.** Khi hệ thống ngoài lỗi tạm thời, thử lại với khoảng chờ tăng dần và giới hạn số lần.

**Tiêu chí chấp nhận.** Việc thử lại không kéo dài vô hạn và không làm nghẽn hàng đợi xử lý sự cố.

#### FR-F-13 — Ngắt mạch khi lỗi kéo dài  ·  `Must`

**Mô tả.** Khi một hệ thống ngoài lỗi liên tục, tạm ngừng gọi tới nó trong một khoảng thời gian thay vì tiếp tục dồn yêu cầu.

**Tiêu chí chấp nhận.** Một hệ thống ngoài đang sập không kéo theo toàn bộ AutoSRE chậm hoặc treo.

#### FR-F-14 — Tôn trọng giới hạn tần suất  ·  `Must`

**Mô tả.** Tuân thủ giới hạn số lượt gọi của hệ thống ngoài, tự điều tiết để không bị chặn.

**Tiêu chí chấp nhận.** AutoSRE không bao giờ là nguyên nhân khiến tổ chức bị hệ thống ngoài chặn truy cập.

#### FR-F-15 — Suy giảm có kiểm soát  ·  `Must`

**Mô tả.** Khi một nguồn dữ liệu không khả dụng, báo rõ là thiếu nguồn đó và để pipeline tiếp tục với dữ liệu còn lại, thay vì làm hỏng toàn bộ tiến trình.

**Tiêu chí chấp nhận.** Mất một nguồn phụ không làm dừng chẩn đoán; khối B nhận được thông tin rõ ràng về nguồn nào đang thiếu.

#### FR-F-16 — Bộ nhớ đệm ngắn hạn  ·  `Should`

**Mô tả.** Lưu tạm kết quả truy vấn giống nhau trong thời gian ngắn để giảm tải cho hệ thống ngoài khi nhiều sự cố cùng truy vấn một khoảng dữ liệu.

**Tiêu chí chấp nhận.** Nhiều sự cố liên quan cùng một dịch vụ không tạo ra số lượt truy vấn nhân lên tương ứng.

### 7.5. Kiểm thử & Vận hành

#### FR-F-17 — Chế độ mô phỏng  ·  `Should`

**Mô tả.** Cung cấp chế độ thay thế hệ thống ngoài bằng dữ liệu mô phỏng hoặc dữ liệu ghi lại, phục vụ phát triển và kiểm thử.

**Tiêu chí chấp nhận.** Toàn bộ luồng xử lý chạy được từ đầu đến cuối trong môi trường kiểm thử mà không cần kết nối hệ thống thật.

#### FR-F-18 — Kiểm tra kết nối định kỳ  ·  `Must`

**Mô tả.** Kiểm tra tình trạng từng kết nối theo yêu cầu và theo lịch, báo trạng thái về khối A.

**Tiêu chí chấp nhận.** Phục vụ FR-A-44 và FR-A-46; sự cố kết nối được phát hiện trước khi có sự cố thật cần xử lý.

#### FR-F-19 — Ghi nhật ký lời gọi ra ngoài  ·  `Must`

**Mô tả.** Ghi lại mọi lời gọi tới hệ thống ngoài kèm thời gian, kết quả, độ trễ, không kèm thông tin xác thực.

**Tiêu chí chấp nhận.** Khi nghi ngờ lỗi tích hợp, xác định được adapter nào, lời gọi nào, thất bại vì lý do gì.

#### FR-F-20 — Không chứa logic nghiệp vụ  ·  `Must`

**Mô tả.** Adapter chỉ làm nhiệm vụ dịch dữ liệu và gọi hệ thống ngoài. Mọi quyết định nghiệp vụ đều thuộc khối A.

**Tiêu chí chấp nhận.** Không tồn tại đoạn mã nào trong khối F quyết định phạm vi quyền hoặc điều kiện phê duyệt.

---

## 8. HỢP ĐỒNG GIAO TIẾP GIỮA CÁC KHỐI

Bảng này xác định ranh giới trách nhiệm giữa các khối. Đây là ràng buộc bắt buộc khi hiện thực, không phải gợi ý: nếu ranh giới bị phá vỡ, các khối sẽ phụ thuộc chéo và không còn tách rời được.

| Chiều gọi | Ai khởi xướng | Dữ liệu truyền đi | Ràng buộc bắt buộc |
|---|---|---|---|
| A → B | Khối A | Mã sự cố, dịch vụ, khung thời gian, mức quyền hiện hành | B không nhận yêu cầu từ nguồn nào khác ngoài A (FR-B-01) |
| B → A | Khối B trả kết quả | Giả thuyết, bằng chứng, mức tin cậy, chuỗi suy luận | Không đủ tin cậy phải trả về tường minh, không phỏng đoán (FR-B-15) |
| A → C | Khối A | Giả thuyết đã chọn, ngữ cảnh sự cố, mức quyền hiện hành | C từ chối nếu loại vá yêu cầu vượt quyền (FR-C-03) |
| C → A | Khối C trả kết quả | Gói bằng chứng, kết quả kiểm chứng, liên kết pull request nháp | C không bao giờ tự hợp nhất pull request (FR-C-14) |
| A → D | Khối A | Lệnh thực thi kèm chứng thực phê duyệt có thời hạn | D từ chối mọi lệnh không kèm chứng thực hợp lệ (FR-D-01) |
| D → A | Khối D báo trạng thái | Tiến trình từng mốc, chỉ số sau triển khai, kết quả hoặc lý do hoàn tác | Mọi hành động ghi đều kèm bản ghi kiểm toán (FR-D-14) |
| A/B/C/D → E | Khối gọi dữ liệu | Truy vấn và ghi qua giao diện dữ liệu thống nhất | Không khối nào kết nối trực tiếp cơ sở dữ liệu (FR-E-22) |
| B/C/D → F | Khối cần dữ liệu ngoài | Yêu cầu đọc/ghi tới hệ thống ngoài qua adapter | Adapter không chứa quyết định nghiệp vụ (FR-F-20) |
| B ↔ C ↔ D | Không tồn tại | — | Ba khối worker không gọi lẫn nhau; mọi phối hợp đều qua A |


---

## Phụ lục — Đối chiếu với mã nguồn hiện tại

> **Phần này không thuộc tài liệu gốc.** Đây là kết quả đối chiếu repo tại thời
> điểm chuyển đổi, thêm vào để người đọc biết đang đứng ở đâu. Chỉ đối chiếu
> mục 2.1, là phần duy nhất đã có mã nguồn.

| Mã | Ưu tiên | Trạng thái | Ghi chú |
| --- | --- | --- | --- |
| FR-A-01 | Must | ❌ Chưa làm | Chưa có luồng OIDC/SAML nào |
| FR-A-02 | Should | 🟡 Dở | Đăng nhập bằng mật khẩu chạy được, nhưng thiếu nhật ký kiểm toán riêng mà tiêu chí đòi |
| FR-A-03 | Must | ❌ Chưa làm | Không có endpoint quản trị; khoá tài khoản hiện phải sửa SQL tay |
| FR-A-04 | Must | ❌ Chưa làm | JWT không mang vai trò; chưa có middleware phân quyền |
| FR-A-05 | Must | 🟡 Dở | `POST /auth/logout-all` xong. Thiếu tự kết thúc phiên theo thời gian **không hoạt động** — hiện là TTL cố định |
| FR-A-06 | Must | ⚪ Chưa tới lúc | Bốn loại bảng nghiệp vụ mà yêu cầu này nhắc tới (dịch vụ, sự cố, cấu hình, kiểm toán) đều chưa tồn tại |

Các mục 2.2 đến 2.10 của khối A, và toàn bộ khối B, C, D, E, F: **chưa bắt đầu**.

### Một điểm cần làm rõ trước khi làm tiếp

Mã nguồn hiện có hai bảng `organization_members` và `user_roles`, cả hai đều
dùng khoá chính tổ hợp có `org_id`. Thiết kế đó nói rằng **một người dùng thuộc
được nhiều tổ chức** và mang **vai trò khác nhau ở mỗi tổ chức**.

Tài liệu này không nói rõ điều đó có đúng ý không. Câu trả lời quyết định hai
việc lớn:

- Phiên đăng nhập có gắn với một tổ chức cụ thể không, tức token có cần mang
  `org_id` và đăng nhập có cần bước chọn tổ chức
- Cách hiện thực FR-A-04, vì vai trò được cấp theo từng tổ chức

Cần chốt trước khi bắt tay vào FR-A-04.

### Nợ kỹ thuật ngoài phạm vi tài liệu

Nhánh `main` từng commit file `.env` chứa `DB_PASSWORD`, `JWT_SECRET`,
`GITHUB_CLIENT_SECRET`, `GITLAB_CLIENT_SECRET` thật. Nhánh `staging` đã gỡ file
và thêm `.gitignore`, nhưng lịch sử git vẫn giữ nguyên nội dung cũ. Bốn giá trị
này cần được xoay lại.

Mức độ nghiêm trọng gắn với chính tài liệu này: theo FR-A-11, hệ thống ở Tier 4
được **tạo pull request sửa mã nguồn**, nên thông tin xác thực Git bị lộ không
còn là rủi ro lý thuyết.
