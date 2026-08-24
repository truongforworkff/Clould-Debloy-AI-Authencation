# AutoSRE — Domain & Phạm vi Core Reasoning Engine

> Tài liệu chốt lại domain hệ thống và phạm vi Core sau quá trình research, sửa các hiểu nhầm nền tảng đã phát sinh trong quá trình thảo luận.

---

## 1. Domain của hệ thống — AutoSRE làm gì, không làm gì

### 1.1. AutoSRE KHÔNG phải PaaS/hosting

AutoSRE không phải nơi user deploy/host app lên. Đây là hiểu nhầm ban đầu đã sửa. AutoSRE **không** cần:
- Git server nội bộ để user push code vào
- Buildpack/Procfile để tự build và chạy app
- Hạ tầng chạy app 24/7

### 1.2. AutoSRE là 1 lớp quan sát + suy luận + đề xuất, gắn vào hệ thống production đã tồn tại sẵn

Theo đúng ý tưởng gốc (mục 1.2, 1.4), AutoSRE đọc và xử lý 5 nguồn dữ liệu — **không tạo ra, không host** — mà đọc từ hệ thống production của user đã chạy sẵn ở đâu đó (K8s của user, cloud của user...):

| # | Nguồn dữ liệu | AutoSRE có host không |
|---|---|---|
| 1 | Log | Không — chỉ đọc |
| 2 | Metric | Không — chỉ đọc |
| 3 | Trace | Không — chỉ đọc |
| 4 | Mã nguồn (repo) | Không — chỉ đọc + đề xuất PR |
| 5 | Lịch sử triển khai (CI/CD) | Không — chỉ đọc |

### 1.3. Domain chính = Root Cause Analysis (RCA) có bằng chứng, không phải "executor"

Đọc lại đúng câu chữ ý tưởng gốc: "tự đọc log, metric, trace, tự đối chiếu với **kho sự cố cũ**, tự đưa ra **giả thuyết nguyên nhân**". Đây là 3 động từ cốt lõi — không có động từ "thực thi hành động" ở lõi domain.

**Lý do quan trọng:** nếu Core chỉ dừng ở "match pattern đã biết → gọi hành động có sẵn (restart/scale/rollback)", AutoSRE đang làm lại việc Kubernetes/AWS CodeDeploy đã làm miễn phí, sẵn có, không cần AI. Domain thật sự khác biệt (và khó, nên có giá trị) là:
1. **Correlate nhiều tín hiệu rời rạc thành 1 giả thuyết nguyên nhân** — việc hạ tầng cloud không tự làm được (chúng chỉ phản ứng theo 1 metric đơn lẻ)
2. **Xử lý case KHÔNG khớp pattern nào có sẵn** — đây là lúc cần suy luận thật, không phải bảng tra cứu

---

## 2. Core Reasoning Engine — phạm vi theo giai đoạn (staged, không phải cắt bỏ)

**Nguyên tắc:** giữ nguyên toàn bộ ý tưởng gốc làm đích đến cuối cùng (kể cả tự sinh code-fix), nhưng build theo thứ tự từ dễ đến khó — mỗi giai đoạn đứng vững, có test pass, mới mở giai đoạn tiếp. Mẫu tham chiếu: kiến trúc SapFix (Facebook) tách rõ 2 lớp — Sapienz (crash detection/triage) chạy trước, SapFix (sinh patch) chạy sau, dùng kết quả của lớp trước.

### Giai đoạn 1 — RCA thuần túy (bắt đầu ngay, đây là Core hiện tại)

**Việc làm:** nhận tín hiệu (log/metric/trace) → correlate → đưa ra giả thuyết nguyên nhân (text/report). **Không hành động, không sinh code.**

**Tiêu chí đánh giá:** độ chính xác chẩn đoán, đo theo top-1/top-3 accuracy — tham chiếu GROOT (hệ thống RCA thật dùng tại eBay, 159 triệu người mua/năm, đồ thị nhân quả thời gian thực từ metric/log/hoạt động hệ thống, tùy biến được bằng quy tắc SRE). Đánh giá trên 952 sự cố production thật thu thập 15 tháng: top-3 accuracy 95%, top-1 accuracy 78%. Dùng làm baseline tham chiếu.

**Điều kiện mở giai đoạn 2:** đạt độ chính xác đủ tin cậy (tham chiếu benchmark GROOT ở trên).

### Giai đoạn 2 — Auto-remediation (thực thi hành động có sẵn, dựa trên RCA giai đoạn 1)

**Việc làm:** dựa trên giả thuyết nguyên nhân từ giai đoạn 1, chọn hành động trong tập cố định: restart / scale / rollback / isolate / escalate.

**Ranh giới bắt buộc:** MỌI hành động ảnh hưởng production đều qua `approval_grants` (đã spike ở tầng DB) — không có auto-approve, kể cả trường hợp khẩn cấp. Tham chiếu Google SRE: quy trình leo thang (escalation) giúp quyết định nhanh hơn, không phải loại bỏ người quyết định.

**Điều kiện mở giai đoạn 3:** giai đoạn 1+2 chạy ổn định, đã tích lũy đủ "kho sự cố cũ" (Knowledge & Data Layer) làm nền tham chiếu.

### Giai đoạn 3 — Constrained code-fix (SAU CÙNG, chỉ làm nếu khả thi)

**Việc làm:** với case cụ thể có test đang fail, sinh patch, verify trong sandbox bằng test fail-to-pass, đề xuất dưới dạng pull request. Con người duyệt/từ chối.

**Cảnh báo độ khó (để set kỳ vọng đúng, không lạc quan quá mức):**
- Ngay cả Facebook (SapFix) cũng không tự làm việc phát hiện+triage — SapFix chỉ sinh patch sau khi công cụ khác (Sapienz) đã xác định lỗi
- Patch con người viết trung bình sửa 32.8 dòng qua nhiều file; model hiện tại thường chỉ tạo thay đổi nhỏ, cục bộ hơn — khoảng cách độ phức tạp còn lớn
- 1 review thủ công trên SWE-bench phát hiện 32.67% trường hợp "thành công" thực ra đã có đáp án lộ sẵn trong ngữ cảnh — số liệu % thành công công bố không phản ánh đúng khả năng thật

**Ranh giới bắt buộc (không đổi so với giai đoạn 2):** AutoSRE không bao giờ tự merge PR. Quyền tối đa luôn là đọc + đề xuất, quyền thực thi (merge, restart, rollback) luôn qua `approval_grants`.

### Giai đoạn 4 — Full loop (đích cuối, đúng 100% ý tưởng gốc)

Kết hợp toàn bộ: tự chẩn đoán → tự sinh PR → tự chứng minh trong sandbox → duyệt qua Slack (1 thao tác, theo đúng UX mô tả trong ý tưởng gốc, mục 1.3 — chưa được thiết kế trong hội thoại này, cần làm riêng).

---

## 3. Harness — vai trò và ranh giới rõ ràng

### Harness KHÔNG BAO GIỜ fix code cho project thật

| | Harness (podinfo, Chaos Mesh, stress-ng, SWE-bench...) | AutoSRE (giai đoạn 3-4) |
|---|---|---|
| Vai trò | Chỉ tạo lỗi có ground truth, phục vụ TEST AutoSRE | Phần thật của hệ thống, đề xuất patch |
| Chạm vào code project thật? | Không bao giờ | Có, nhưng chỉ dạng đề xuất PR, không tự merge |
| Output | Tín hiệu lỗi (log/metric) để AutoSRE đọc | 1 pull request chờ duyệt |

### Harness đổi tiêu chí đánh giá theo domain (không phải "hành động đúng" mà là "chẩn đoán đúng")

Vì domain là RCA (giai đoạn 1), harness dùng để đo AutoSRE có đoán đúng nguyên nhân đã biết trước (do chính harness tạo ra) hay không — không đo "có tự sửa đúng không".

**Ví dụ 1 test case:**
```
BƯỚC 1 — Harness tạo lỗi có ground truth chắc chắn:
  stress-ng --vm 2 --vm-bytes 90% --timeout 60s trên container test

BƯỚC 2 — Ground truth (biết chắc 100%, vì chính tay tạo ra):
  root_cause = "memory exhaustion, do stress-ng tạo"

BƯỚC 3 — Đưa log/metric quan sát được (KHÔNG đưa ground truth) cho AutoSRE

BƯỚC 4 — So sánh: AutoSRE trả lời đúng "memory exhaustion" → tính là đúng (top-1)
```

---

## 4. Nguồn input theo từng giai đoạn

### Giai đoạn 1 (RCA) — input hiện có, đã research đầy đủ

| Loại lỗi | Harness/nguồn |
|---|---|
| Lỗi ứng dụng (500, crash) | `podinfo` (`github.com/stefanprodan/podinfo`) — `/fault_injection/enable` |
| Lỗi có target chọn lọc theo user/header | Istio Bookinfo (`github.com/istio/istio/samples/bookinfo`) |
| Cascading failure (nhiều service phụ thuộc) | Google Online Boutique (`github.com/GoogleCloudPlatform/microservices-demo`) |
| Memory/CPU | `stress-ng` (`polinux/stress-ng`), `k8s-pod-cpu-stressor` |
| Network (latency, partition, packet loss) | Toxiproxy (`Shopify/toxiproxy`), Chaos Mesh NetworkChaos |
| DNS, clock skew, kernel, pod-kill | Chaos Mesh (`chaos-mesh/chaos-mesh`) — DNSChaos, TimeChaos, KernelChaos, PodChaos |
| Deploy-triggered failure (correlate với deploy event) | Pattern `nginx` bad-image-tag + `kubectl rollout undo`; case thật tham chiếu: Azure Front Door Oct 2025 PIR |
| Dataset quy mô lớn, có ground truth sẵn | Alibaba Cluster Trace Dataset V2, AIOps Challenge 2023, NetMan AIOps datasets (Sougo/eBay/Tencent/Suning/China Mobile Zhejiang) |

### Giai đoạn 3 (code-fix) — input dự kiến, CHƯA dùng ở giai đoạn hiện tại

| Nguồn | Mô tả |
|---|---|
| SWE-bench Verified (`huggingface.co/datasets/SWE-bench/SWE-bench_Verified`) | 500 cặp issue/PR thật đã qua kiểm định thủ công, có gold patch + fail-to-pass test làm ground truth |

---

## 5. Ranh giới quyền hạn — áp dụng cho MỌI giai đoạn, không có ngoại lệ

**AutoSRE chỉ có tối đa 2 quyền: đọc (log/metric/trace/code) và đề xuất (action/PR).**

Quyền **thực thi** (merge PR, restart, scale, rollback) luôn đi qua `approval_grants` (đã spike ở tầng DB, dùng 1 lần, không tái sử dụng) — áp dụng cho cả auto-remediation (giai đoạn 2) và code-fix (giai đoạn 3), không có auto-approve kể cả trường hợp khẩn cấp.

---

## 6. Việc cần làm tiếp — chưa có trong hội thoại này, cần research riêng

- [ ] UX duyệt qua Slack (1 thao tác) — mô tả trong ý tưởng gốc mục 1.3, chưa thiết kế
- [ ] Knowledge & Data Layer — cách lưu và truy vấn "kho sự cố cũ" (pgvector), điều kiện tiên quyết cho bước "match" ở giai đoạn 1, chưa spike
- [ ] Che dữ liệu nhạy cảm (token, dữ liệu khách hàng) trong log trước khi đưa vào model — nêu trong ý tưởng gốc mục 1.4, chưa bàn
- [ ] DORA metrics, % sự cố AI xử lý tự động — cho persona Quản lý kỹ thuật, chưa bàn
- [ ] Cơ chế phân cấp quyền AI (chỉ đọc / được rollback / được sửa config) — cho persona Quản trị hệ thống, cần map cụ thể vào `approval_grants`
