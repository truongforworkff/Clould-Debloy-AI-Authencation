# AutoSRE — Domain & Phạm vi Core Reasoning Engine

> Tài liệu chốt lại domain hệ thống và phạm vi Core sau quá trình research, sửa các hiểu nhầm nền tảng đã phát sinh trong quá trình thảo luận.

---

## 1. Domain của hệ thống — AutoSRE làm gì, không làm gì

> **Sửa ngày 24/08/2026.** Mục 1.1 trước đây khẳng định AutoSRE *không* phải PaaS. Điều đó đã được chốt lại: **phạm vi hệ thống là deployment → maintain**, tức nền tảng có nhận app của user và đưa lên chạy. Phần dưới viết lại theo quyết định này. Các doc khác chưa được cập nhật theo — xem mục 6.

### 1.1. Phạm vi = deployment → maintain

AutoSRE là nền tảng user mang ứng dụng đến, nền tảng đưa lên chạy rồi **duy trì** nó: quan sát, chẩn đoán khi có sự cố, đề xuất và thực thi khắc phục.

Nghĩa là ba hạng mục dưới đây **nằm trong phạm vi**, không phải nằm ngoài như bản trước viết:

| Hạng mục | Vì sao bắt buộc |
|---|---|
| Nơi nhận mã nguồn của user | Không có thì không có gì để build |
| Cơ chế build (buildpack/Dockerfile) | Biến mã nguồn thành thứ chạy được |
| Hạ tầng chạy app 24/7 | "Maintain" chỉ có nghĩa khi app đang chạy trên hạ tầng mình quản |

Đây là khối lượng công việc lớn và **chưa có yêu cầu nào mô tả** trong `REQUIREMENTS.md` hiện tại (xem mục 6).

### 1.2. Năm nguồn dữ liệu — sau khi tự host thì phần lớn là nội sinh

Bản trước ghi cả 5 nguồn đều "chỉ đọc, không host". Khi nền tảng tự chạy app thì bảng này đổi:

| # | Nguồn dữ liệu | Ai tạo ra |
|---|---|---|
| 1 | Log | **Nền tảng tự sinh** — app chạy trên hạ tầng mình |
| 2 | Metric | **Nền tảng tự sinh** |
| 3 | Trace | **Nền tảng tự sinh** (nếu app có instrument) |
| 4 | Mã nguồn (repo) | Đọc từ repo của user + đề xuất PR |
| 5 | Lịch sử triển khai | **Nền tảng tự sinh** — chính mình deploy nên chính mình biết |

Nguồn 5 là thay đổi đáng giá nhất: trước đây phải đi xin từ CI/CD của user và **không có bộ dữ liệu công khai nào** để test (xem `AUTOSRE-TEST-INPUT.md` mục 6). Nay deploy event là dữ liệu nội sinh, nên FR-B-05 từ chỗ "không test được" thành "test được bằng chính hệ thống".

### 1.3. Lõi khác biệt vẫn là RCA có bằng chứng

Phạm vi là deploy → maintain, nhưng **giá trị khác biệt nằm ở bước chẩn đoán**, không nằm ở bước deploy.

Lý do giữ nguyên như bản trước, và giờ còn đúng hơn: phần deploy/host là thứ Heroku, Render, Fly.io đã làm tốt và làm lâu rồi. Nếu Core chỉ dừng ở "match pattern đã biết → gọi hành động có sẵn (restart/scale/rollback)" thì AutoSRE đang làm lại việc Kubernetes/AWS CodeDeploy đã làm miễn phí. Hai năng lực thật sự khác biệt:

1. **Correlate nhiều tín hiệu rời rạc thành 1 giả thuyết nguyên nhân** — hạ tầng cloud không tự làm được, chúng chỉ phản ứng theo 1 metric đơn lẻ
2. **Xử lý case KHÔNG khớp pattern nào có sẵn** — đây là lúc cần suy luận thật, không phải bảng tra cứu

Hệ quả về ưu tiên: phần deploy/host là **điều kiện cần**, làm cho đủ dùng và đúng chuẩn có sẵn; đừng dồn phần lớn công sức vào đó, vì nó không phải chỗ tạo ra khác biệt.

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

Vì lõi khác biệt là RCA (giai đoạn 1), harness dùng để đo AutoSRE có đoán đúng nguyên nhân đã biết trước (do chính harness tạo ra) hay không — không đo "có tự sửa đúng không".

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

### Giai đoạn 1 (RCA) — input, đã kiểm chứng

Chi tiết đầy đủ ở `AUTOSRE-TEST-INPUT.md`. Tóm tắt:

**a) Bộ dữ liệu đã ghi sẵn, có ground truth — dùng được ngay, không cần dựng cụm:**

| Bộ | Phủ loại lỗi | Ghi chú |
|---|---|---|
| **Nezha** (`IntelligentDDS/Nezha`) | cpu_contention, cpu_consumed, network_delay, exception, return | 101 case, MIT, `git clone` là có; có pha không lỗi làm đường cơ sở |
| **RCAEval** (`phamquiluan/RCAEval`) | cpu, mem, disk, delay, loss, socket + lỗi mức code | 735 case; cần Zenodo hoặc HuggingFace |
| **OpenRCA** (`microsoft/OpenRCA`) | sự cố hệ thống doanh nghiệp thật | 335 case, ~68GB; để cuối, rất khó |

**b) Harness tự dựng — chỉ dùng cho phần (a) không phủ:**

| Loại lỗi | Harness |
|---|---|
| Lỗi ứng dụng (500, crash) | `podinfo` (`stefanprodan/podinfo`) — `/fault_injection/enable` |
| Lỗi target chọn lọc theo user/header | Istio Bookinfo (`istio/istio/samples/bookinfo`) |
| Cascading failure | Google Online Boutique (`GoogleCloudPlatform/microservices-demo`) |
| DNS, clock skew, kernel, pod-kill | Chaos Mesh — DNSChaos, TimeChaos, KernelChaos, PodChaos |
| Network partition, packet loss | Toxiproxy (`Shopify/toxiproxy`), Chaos Mesh NetworkChaos |

**c) Deploy-triggered failure — nay là dữ liệu nội sinh.** Trước đây đây là chỗ thiếu hụt lớn nhất: không bộ công khai nào gắn deploy event với sự cố kèm ground truth. Sau khi chốt phạm vi PaaS (mục 1.1), nền tảng tự deploy nên tự biết deploy nào gây ra sự cố — ground truth có sẵn, không phải đi xin.

> **Đã bỏ khỏi bảng:** *Alibaba Cluster Trace Dataset V2*. Kiểm chứng trực tiếp README của `alibaba/clusterdata`: chương trình chính thức (v2017, v2018, gpu-v2020, microservices-v2021, microarchitecture-v2022, gpu-v2023, gpu-v2025/2026, v2026-GenAI) là dữ liệu workload và scheduling, **không bộ nào có nhãn nguyên nhân gốc**. *AIOps Challenge 2023* và *NetMan AIOps datasets* vẫn là ứng viên hợp lệ nhưng chưa kiểm chứng được khả năng truy cập.

### Giai đoạn 3 (code-fix) — input dự kiến, CHƯA dùng ở giai đoạn hiện tại

| Nguồn | Mô tả |
|---|---|
| SWE-bench Verified (`huggingface.co/datasets/SWE-bench/SWE-bench_Verified`) | 500 cặp issue/PR thật đã qua kiểm định thủ công, có gold patch + fail-to-pass test làm ground truth |

---

## 5. Ranh giới quyền hạn — sau khi chốt PaaS phải tách làm hai

Bản trước viết gọn: *"AutoSRE chỉ có tối đa 2 quyền: đọc và đề xuất."* Câu đó nay không còn đủ, vì khi nền tảng tự deploy app thì theo định nghĩa nó **có** quyền ghi lên runtime. Phải tách rõ hai đường:

| Đường | Ai kích hoạt | Quyền |
|---|---|---|
| **Đường vận hành thường** | User chủ động (push code, bấm deploy, scale) | Nền tảng thực thi bình thường — đây là chức năng PaaS |
| **Đường AI khắc phục sự cố** | Core tự đề xuất sau khi chẩn đoán | **Chỉ đọc + đề xuất.** Mọi hành động ghi phải qua `approval_grants` |

Ranh giới cốt lõi không đổi và không có ngoại lệ: **AI không bao giờ tự ý thay đổi production, kể cả trường hợp khẩn cấp, kể cả khi rất tự tin.** `approval_grants` dùng 1 lần, không tái sử dụng — áp cho cả auto-remediation (giai đoạn 2) và code-fix (giai đoạn 3). AutoSRE không bao giờ tự merge PR.

Điểm dễ nhầm cần canh khi hiện thực: user bấm deploy là đường 1, AI đề xuất rollback là đường 2. Cùng chạm vào runtime nhưng phải đi qua hai cơ chế kiểm soát khác nhau.

---

## 6. Hệ quả của quyết định PaaS — các doc khác chưa theo kịp

Quyết định ở mục 1.1 làm lộ ra khoảng trống trong hai tài liệu còn lại. Ghi ra đây để không quên, chưa sửa:

**`REQUIREMENTS.md` thiếu hẳn một khối.** 132 yêu cầu chia 6 khối A–F, không khối nào nhận mã nguồn, build, và chạy app:
- FR-A-07/A-08 chỉ *đăng ký* dịch vụ vào phạm vi giám sát và *liên kết* tới repo, pipeline CI/CD, nguồn log/metric/trace **đã có sẵn** — tức giả định app chạy ở nơi khác
- Khối D tuy tên "Deployment & Rollback Plane" nhưng 14 yêu cầu đều là triển khai **bản vá đã được duyệt** trong một sự cố, không phải deploy ứng dụng của user

→ Cần thêm một khối mới (tạm gọi **G — Build & Runtime Plane**): tiếp nhận mã nguồn, build, chạy, scale, quản lý vòng đời app và release.

**`DATABASE-DESIGN.md` thiếu schema tương ứng.** 10 schema hiện có (iam, catalog, policy, incident, reasoning, patch, approval, deploy, knowledge, audit, integration) không có chỗ cho artifact build, image, release, runtime instance. Schema `catalog` là "dịch vụ và sở hữu", không phải app do nền tảng chạy.

**Ước lượng quy mô.** Phần build + runtime là hạ tầng, không phải tính năng — và nó cạnh tranh trực tiếp với Heroku/Render/Fly.io. Theo mục 1.3, đây là điều kiện cần chứ không phải chỗ tạo khác biệt, nên cân nhắc dựng trên nền có sẵn (K8s + buildpack có sẵn) thay vì tự viết từ đầu.

---

## 7. Việc cần làm tiếp — chưa research

- [ ] **Khối G — Build & Runtime Plane**: viết yêu cầu chức năng, chưa tồn tại (mục 6)
- [ ] **Schema build/release/runtime** cho `DATABASE-DESIGN.md` (mục 6)
- [ ] Chốt: giai đoạn 1 có bao gồm bước đối chiếu kho sự cố cũ không? Mục 1.3 liệt kê đây là 1 trong 3 động từ cốt lõi, nhưng phần mô tả giai đoạn 1 ở mục 2 lại không có bước này. Câu trả lời quyết định cách chia tập test.
- [ ] UX duyệt qua Slack (1 thao tác) — mô tả trong ý tưởng gốc mục 1.3, chưa thiết kế
- [ ] Knowledge & Data Layer — cách lưu và truy vấn "kho sự cố cũ" (pgvector), chưa spike
- [ ] Che dữ liệu nhạy cảm (token, dữ liệu khách hàng) trong log trước khi đưa vào model — chưa bàn
- [ ] DORA metrics, % sự cố AI xử lý tự động — cho persona Quản lý kỹ thuật, chưa bàn
- [ ] Cơ chế phân cấp quyền AI — đã có sẵn trong `REQUIREMENTS.md` dưới dạng Tier 1–4 (FR-A-11); cần map giai đoạn 1/2/3 của mục 2 vào Tier tương ứng thay vì thiết kế lại
