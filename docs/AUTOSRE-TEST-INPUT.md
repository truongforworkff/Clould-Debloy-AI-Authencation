# AutoSRE — Nguồn input test cho Core Reasoning Engine (Giai đoạn 1: RCA)

> Tài liệu chọn nguồn dữ liệu để **test** Core, bám theo phạm vi đã chốt ở `AUTOSRE-DOMAIN.md` (giai đoạn 1 = RCA thuần túy) và yêu cầu input FR-B-02 → FR-B-06 ở `REQUIREMENTS.md`.
>
> Các số liệu ở mục 2–4 đã được **kiểm chứng trực tiếp** (tải dataset, cài thư viện, đọc mã nguồn) chứ không lấy từ tóm tắt README. Chỗ nào chưa kiểm chứng được đều ghi rõ.

---

## 1. Một test case hợp lệ phải có gì

Theo FR-B-06 (chuẩn hoá dữ liệu đa nguồn), Core nhận vào 1 "ngữ cảnh sự cố". Vậy 1 test case tối thiểu phải gồm:

| Thành phần | Bắt buộc | Ghi chú |
|---|---|---|
| Log của dịch vụ + dịch vụ phụ thuộc | Có (FR-B-02) | phải liền mạch theo khung thời gian |
| Chỉ số vận hành (metric time-series) | Có (FR-B-03) | |
| Dấu vết phân tán (trace) | Nên có (FR-B-04) | thiếu thì đánh dấu "thiếu", không tính là lỗi |
| Thay đổi mã nguồn / lịch sử triển khai | Có (FR-B-05) | **không bộ công khai nào có — xem mục 5** |
| Mốc thời gian sự cố bắt đầu | Có | để cắt cửa sổ quan sát |
| **Ground truth nguyên nhân gốc** | Có | để chấm top-1 / top-3 |

Bộ nào thiếu ground truth thì chỉ dùng test đường ống thu thập (FR-B-02→06), **không** dùng để chấm độ chính xác chẩn đoán.

---

## 2. Kết luận: dùng Nezha trước, RCAEval sau, OpenRCA cuối

| Thứ tự | Bộ | Vì sao ở vị trí này |
|---|---|---|
| **1** | **Nezha** | Bộ duy nhất tải được bằng `git clone` thuần; có **giai đoạn không lỗi** làm đường cơ sở; log mang sẵn `TraceID` nên nối log↔trace không tốn công |
| **2** | **RCAEval** | Quy mô lớn nhất (735 case), có 15 baseline tái lập được để so sánh; nhưng cần tải từ Zenodo/HuggingFace |
| **3** | **OpenRCA** | Sát production nhất và khó nhất, nhưng nặng (~68GB) và tải qua Google Drive |

Thứ tự này khác đề xuất ban đầu (RCAEval trước): sau khi thử tải thật, Nezha là bộ **chắc chắn lấy được**, và nó có 2 thứ RCAEval không có — pha không lỗi để so sánh, và liên kết log↔trace sẵn.

---

## 3. Nezha — đã tải và kiểm chứng đầy đủ

`github.com/IntelligentDDS/Nezha` (FSE 2023) · **MIT** · dataset nằm ngay trong repo, `git clone --depth 1` ra **3.2GB**.

**101 test case**, phân bố theo hệ thống và ngày:

| Ngày | Hệ thống | Số case | Dung lượng |
|---|---|---|---|
| 2022-08-22 | Online Boutique | 24 | 1.1GB |
| 2022-08-23 | Online Boutique | 32 | 1.5GB |
| 2023-01-29 | Train Ticket | 28 | 201MB |
| 2023-01-30 | Train Ticket | 17 | 116MB |

**5 loại lỗi:** `network_delay` (30), `cpu_contention` (23), `exception` (20), `return` (18), `cpu_consumed` (10).

**Ground truth — 2 mức, đúng thứ giai đoạn 1 cần:**
- Mức dịch vụ: `{ngày}-fault_list.json`, mỗi case là
  `{"inject_time", "inject_timestamp", "inject_pod", "inject_type"}`
- Mức trong dịch vụ: `construct_data/root_cause_hipster.json` (Online Boutique) và `root_cause_ts.json` (Train Ticket) — ánh xạ `service → fault_type → chỉ báo gốc`, ví dụ `frontend.cpu_contention = "CpuUsageRate(%)"`, `checkoutservice.return = "Start charge card_Charge successfully"`

**Schema thật (đã đọc header file):**
```
log/{HH_MM}_log.csv
  Timestamp, TimeUnixNano, Node, PodName, Container, TraceID, SpanID, Log

trace/{HH_MM}_trace.csv
  TraceID, SpanID, ParentID, PodName, OperationName,
  StartTimeUnixNano, EndTimeUnixNano, Duration

metric/{pod}_metric.csv
  Time, TimeStamp, PodName, CpuUsage(m), CpuUsageRate(%), MemoryUsage(Mi),
  MemoryUsageRate(%), SyscallRead, SyscallWrite, NetworkReceiveBytes,
  NetworkTransmitBytes, PodClient/ServerLatencyP90|P95|P99(s),
  PodWorkload(Ops), PodSuccessRate(%), NodeCpuUsageRate(%),
  NodeMemoryUsageRate(%), NodeNetworkReceiveBytes
```

Hai điểm đáng giá:
- **Log có sẵn cột `TraceID`** → join log ↔ trace không cần suy đoán. Đây đúng là năng lực "correlate nhiều tín hiệu rời rạc" mà `AUTOSRE-DOMAIN.md` mục 1.3 coi là điểm khác biệt cốt lõi.
- **`construct_data/` là pha không lỗi** cùng hệ thống → có đường cơ sở để so sánh, thay vì phải tự đoán ngưỡng "thế nào là bất thường".

**Cảnh báo khối lượng:** log bị cắt theo từng phút, và **1 shard 1 phút có ~24.800 dòng log**. Không thể nhét thẳng cửa sổ sự cố vào mô hình — bắt buộc phải có bước lọc/tóm tắt trước. Điều này cũng khiến FR-B-02 (phân trang không bỏ sót) trở thành yêu cầu thật chứ không phải hình thức.

---

## 4. RCAEval — kiểm chứng qua thư viện và mã nguồn

`github.com/phamquiluan/RCAEval` · 735 case · 3 hệ thống (Online Boutique, Sock Shop, Train Ticket).

### 4.1. Không phải case nào cũng đủ 3 modality

Đây là điểm quan trọng bị bỏ sót ở bản trước — **Sock Shop không có trace ở mọi suite**:

| Suite | Hệ thống | Case | Metric | Log | Trace |
|---|---|---|---|---|---|
| RE1-OB / SS / TT | cả ba | 125 mỗi bộ | Có | Không | Không |
| RE2-OB | Online Boutique | 90 | Có | Có | **Có** |
| RE2-SS | Sock Shop | 90 | Có | Có | **Không** |
| RE2-TT | Train Ticket | 90 | Có | Có | **Có** |
| RE3-OB | Online Boutique | 30 | Có | Có | **Có** |
| RE3-SS | Sock Shop | 30 | Có | Có | **Không** |
| RE3-TT | Train Ticket | 30 | Có | Có | **Có** |

→ Số case **đủ cả metric + log + trace chỉ là 240** (RE2-OB, RE2-TT, RE3-OB, RE3-TT), không phải 270 như ghi ở bản trước. Nếu muốn test FR-B-04 thì chỉ dùng được 240 case này.

Loại lỗi: RE1 có cpu/mem/disk/delay/loss; RE2 thêm socket; RE3 là lỗi mức code (f1–f5).

### 4.2. Cài đặt — có vướng, ghi lại để khỏi mất thời gian

- Trên PyPI, bản mới nhất **1.6.0**; PyPI truy cập được bình thường.
- README yêu cầu **Python 3.12**.
- **Wheel khai thiếu dependency**: cài `pip install RCAEval` xong `import` vẫn lỗi, phải cài thêm thủ công `requests`, `pandas`, `pyarrow`, `tqdm`, `scikit-learn`. (Cài `RCAEval[default]` thì nặng hơn nhiều.)

API đọc dữ liệu có thật và đúng như mô tả: `read_metrics`, `read_logs`, `read_traces` — trong đó `read_logs`/`read_traces` **trả về `None` khi case không có modality đó**, khớp thẳng với yêu cầu FR-B-04 (thiếu thì đánh dấu tường minh, không coi là lỗi). Có sẵn hàm tải theo từng bộ nhỏ: `download_re2ob_dataset()`, `download_re2tt_dataset()`, … nên không cần tải cả suite.

### 4.3. Chỉ số chấm điểm — phải nói rõ "mức nào", nếu không so sánh sẽ sai

Đọc `RCAEval/benchmark/evaluation.py`, lớp `Evaluator` định nghĩa:

- `AC@k` = tỷ lệ case mà đáp án nằm trong top-k. **Chỉ hỗ trợ k = 1…5.**
- `Avg@k` = trung bình cộng của `AC@1 … AC@k`.
- Có **2 mức chấm tách biệt**:
  - `accuracy(k)` — *fine-grained*: khớp cả dịch vụ **và** chỉ báo gốc
  - `accuracy_service(k)` — *coarse-grained*: chỉ khớp tên dịch vụ

Ánh xạ về tiêu chí ở `AUTOSRE-DOMAIN.md`: **top-1 = `AC@1`, top-3 = `AC@3`**, khớp chính xác.

Nhưng phải chốt mức: **GROOT báo cáo ở mức dịch vụ**, nên nếu muốn so với GROOT thì phải dùng `accuracy_service`, không phải `accuracy`. Lấy số fine-grained đem so với số coarse-grained của GROOT là so sai — và sẽ tự đánh giá thấp mình một cách vô lý.

### 4.4. Ràng buộc mạng

Cả hai đường tải đều **không** đi qua PyPI:
- `download_*_dataset()` trong thư viện tải từ **zenodo.org** (RE1.zip 390MB · RE2.zip 4.21GB · RE3.zip 534MB, giải nén ra ~38GB)
- Đường HuggingFace (parquet, 3.4GB, tải lẻ từng case được) cần **huggingface.co**

Máy chạy test phải mở được ít nhất một trong hai host. (Môi trường phiên làm việc này chặn cả `zenodo.org`, `huggingface.co`, `figshare.com` và `drive.google.com` — nên phần RCAEval/OpenRCA mới chỉ kiểm chứng được ở mức thư viện + mã nguồn, chưa chạy trên dữ liệu thật.)

---

## 5. OpenRCA — để cuối, và biết trước là rất khó

`github.com/microsoft/OpenRCA` (ICLR'25) · **MIT** · Python ≥ 3.10.

- 335 sự cố, 3 hệ thống: **Bank**, **Telecom**, **Market** (Market tách 2 nhóm `cloudbed-1` / `cloudbed-2`, telemetry thu riêng nên phải chạy riêng từng nhóm).
- Ground truth: `query.csv` + `record.csv` mỗi dataset. Múi giờ **UTC+8**.
- Chấm điểm: `python -m main.evaluate -p <predict.csv> -q <groundtruth.csv>`; file dự đoán phải có cột `prediction` chứa chuỗi JSON; nhiều sự cố thì liệt kê theo thứ tự thời gian.
- Yêu cầu máy: **≥80GB đĩa và ≥32GB RAM**.

**Đặt kỳ vọng:** đây là bộ mà agent chuyên dụng của chính nhóm tác giả, chạy trên mô hình mạnh nhất, chỉ giải được **11,34%** số case. Đừng dùng bộ này để đánh giá giai đoạn 1 sớm — nó sẽ chỉ cho ra một con số gần 0 và không nói lên điều gì hữu ích.

---

## 6. Chỗ thiếu hụt phải tự bù: input triển khai / CI-CD

**Không có bộ dữ liệu công khai nào gắn sự kiện triển khai (deploy/change) với sự cố kèm ground truth.** Nghiên cứu về mảng này đều chạy trên kho sự cố nội bộ doanh nghiệp, không phát hành. Trong khi thay đổi/triển khai là nguyên nhân của tới ~70% sự cố hệ thống đang chạy.

Hệ quả:
- FR-B-05 (thu thập mã nguồn + lịch sử triển khai) **không test được bằng dataset có sẵn**.
- Cả 3 bộ ở trên chỉ phủ **3/5** nguồn dữ liệu mà `AUTOSRE-DOMAIN.md` mục 1.2 liệt kê.
- → Phải tự dựng harness. Pattern đã có sẵn ở `AUTOSRE-DOMAIN.md` mục 4: `nginx` bad-image-tag + `kubectl rollout undo`, ground truth chính là commit/deploy mình cố ý đẩy lên.

Đây nên là hạng mục harness tự sinh **đầu tiên**, vì là chỗ duy nhất dataset công khai không đỡ được.

Tương tự, FR-B-07/FR-B-08 (phát hiện + che dữ liệu nhạy cảm) cũng **không test được bằng các bộ trên** — log công khai đã được làm sạch, không còn token/PII thật. Phải tự chèn dữ liệu nhạy cảm giả vào log để nghiệm thu.

---

## 7. Hiệu chỉnh kỳ vọng — số GROOT không dùng làm điều kiện mở giai đoạn 2

`AUTOSRE-DOMAIN.md` mục 2 đang lấy GROOT (top-1 78%, top-3 95%) làm mốc mở giai đoạn 2. Cần chỉnh cách hiểu:

- GROOT đo trên **kho sự cố nội bộ eBay**, không công khai → không tái lập, không so sánh trực tiếp.
- Trên benchmark công khai khoảng cách rất xa (OpenRCA: 11,34%).
- Và như mục 4.3, nếu không chốt rõ *coarse* hay *fine* thì hai con số vốn không cùng đơn vị đo.

→ **GROOT là mốc tham chiếu kiến trúc, không phải ngưỡng nghiệm thu.** Ngưỡng mở giai đoạn 2 nên đặt: `accuracy_service(1)` và `accuracy_service(3)` trên tập test cố định đã chọn, **vượt baseline mạnh nhất của RCAEval trên cùng tập** — tương đối, không tuyệt đối. Giữ 78%/95% làm điều kiện cứng thì gần như chắc chắn giai đoạn 2 không bao giờ mở.

---

## 8. Việc cần làm tiếp

- [ ] Clone Nezha, viết adapter đọc `log/` + `trace/` + `metric/` → cấu trúc ngữ cảnh sự cố thống nhất (FR-B-06); dùng `TraceID` làm khoá nối
- [ ] Viết bước lọc/tóm tắt log trước khi đưa vào mô hình (~24.800 dòng/phút, không nhét thẳng được)
- [ ] Viết bộ chấm `AC@1`/`AC@3` ở **cả 2 mức** (service và inner-service), đối chiếu `fault_list.json` + `root_cause_*.json`
- [ ] Cố định tập train/test ngay từ đầu; không tinh chỉnh prompt trên tập dùng để báo cáo số
- [ ] Xin/mở truy cập `huggingface.co` hoặc `zenodo.org` cho máy chạy test, rồi bổ sung RCAEval (240 case đủ 3 modality)
- [ ] Dựng harness deploy-correlation (mục 6) — không có nguồn công khai thay thế
- [ ] Chuẩn bị bộ dữ liệu nhạy cảm giả để nghiệm thu FR-B-07/FR-B-08
- [ ] Cập nhật điều kiện mở giai đoạn 2 ở `AUTOSRE-DOMAIN.md` theo mục 7

---

## 9. Bộ theo dõi thêm (chưa kiểm chứng)

- **LEMMA-RCA** (`lemma-rca.github.io`) — đa domain IT + OT, có raw JSON đủ 3 modality. Lưu ý license **CC BY-ND 4.0**: không được phân phối bản đã sửa đổi.
- **AIOpsLab** (Microsoft, MLSys'25) — là **môi trường sống** cần cụm K8s, không phải dataset tĩnh; phù hợp giai đoạn 2 (auto-remediation) hơn giai đoạn 1.
- **Cloud-OpsBench** (2026) — 452 case, 40 loại nguyên nhân gốc, dùng snapshot tất định nên tái lập 100%.
- **RCA Benchmark** của Alibaba Cloud (công bố 6/2026).

Bốn bộ này đáng đánh giá lại trước khi chốt bộ test cuối, nhưng **không** nên chặn tiến độ giai đoạn 1.

---

## Nguồn tham khảo

- Nezha (FSE'23) — https://github.com/IntelligentDDS/Nezha · https://dl.acm.org/doi/10.1145/3611643.3616249
- RCAEval — https://github.com/phamquiluan/RCAEval · https://arxiv.org/abs/2412.17015 · https://zenodo.org/records/14590730
- OpenRCA (ICLR'25) — https://github.com/microsoft/OpenRCA · https://openreview.net/forum?id=M4qNIzQYpd
- LEMMA-RCA — https://lemma-rca.github.io/ · https://arxiv.org/abs/2406.05375
- AIOpsLab — https://arxiv.org/abs/2501.06706
- Cloud-OpsBench — https://arxiv.org/html/2603.00468
- Alibaba Cloud RCA Benchmark — https://www.alibabacloud.com/blog/alibaba-cloud-releases-rca-benchmark-the-industrys-first-open-source-root-cause-analysis-benchmark-system-for-agentic-ops_603252
