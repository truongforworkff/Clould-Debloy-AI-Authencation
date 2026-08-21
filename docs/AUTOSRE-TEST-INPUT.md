# AutoSRE — Nguồn input test cho Core Reasoning Engine (Giai đoạn 1: RCA)

> Tài liệu chọn nguồn dữ liệu để **test** Core, bám theo phạm vi đã chốt ở `AUTOSRE-DOMAIN.md` (giai đoạn 1 = RCA thuần túy) và các yêu cầu input FR-B-02 → FR-B-06 ở `REQUIREMENTS.md`.

---

## 1. Một test case hợp lệ phải có gì

Theo FR-B-06 (chuẩn hoá dữ liệu đa nguồn), Core nhận vào 1 "ngữ cảnh sự cố". Vậy 1 test case tối thiểu phải gồm:

| Thành phần | Bắt buộc | Ghi chú |
|---|---|---|
| Log của dịch vụ + dịch vụ phụ thuộc | Có (FR-B-02) | phải liền mạch theo khung thời gian |
| Chỉ số vận hành (metric time-series) | Có (FR-B-03) | |
| Dấu vết phân tán (trace) | Nên có (FR-B-04) | thiếu thì đánh dấu "thiếu", không tính là lỗi |
| Thay đổi mã nguồn / lịch sử triển khai | Có (FR-B-05) | **đây là chỗ thiếu hụt lớn nhất, xem mục 4** |
| Mốc thời gian sự cố bắt đầu | Có | để cắt cửa sổ quan sát |
| **Ground truth nguyên nhân gốc** | Có | để chấm top-1 / top-3 |

Bộ nào thiếu ground truth thì chỉ dùng để test đường ống thu thập (FR-B-02→06), **không** dùng để chấm độ chính xác chẩn đoán.

---

## 2. Nguồn đã research — xếp theo thứ tự nên dùng

| # | Nguồn | Modality | Số case | Ground truth | Dung lượng / License | Dùng làm gì |
|---|---|---|---|---|---|---|
| 1 | **RCAEval** (`github.com/phamquiluan/RCAEval`) | metric + log + trace | 735 (RE1 375 / RE2 270 / RE3 90) | Có — dịch vụ gốc + chỉ báo gốc + loại lỗi | 3.4GB (HuggingFace, parquet) hoặc ~38GB (Zenodo, zip) | **Bộ chính để bắt đầu** |
| 2 | **OpenRCA** (`github.com/microsoft/OpenRCA`, ICLR'25) | metric + log + trace | 335 | Có — `query.csv` + `record.csv` | ~68GB telemetry, cần ≥80GB đĩa; MIT | Bộ khó, sát production thật |
| 3 | **Nezha** (`github.com/IntelligentDDS/Nezha`, FSE'23) | metric + log + trace | — | Có — inject ở mức code region + resource type | Nhỏ, tải trực tiếp từ repo | Test chẩn đoán **mức mịn** (không chỉ tên service) |
| 4 | **LEMMA-RCA** (`lemma-rca.github.io`) | metric + log + trace (raw JSON) | Hàng trăm entity | Có | HuggingFace; **CC BY-ND 4.0** (không được phân phối bản sửa đổi) | Bộ bổ sung, đa domain (IT + OT) |
| 5 | **AIOpsLab** (Microsoft, MLSys'25) | Môi trường sống, không phải dataset tĩnh | 4 loại task | Có — oracle theo từng problem | Cần cụm K8s chạy thật | Giai đoạn 2 (auto-remediation), không phải giai đoạn 1 |
| 6 | Harness tự sinh (podinfo, Chaos Mesh, stress-ng, Toxiproxy) | tuỳ mình | không giới hạn | Có — do chính mình tạo | Tự host | Bù đắp chỗ thiếu (mục 4) |

**Theo dõi thêm (chưa kiểm chứng sâu, mới xuất hiện):** Cloud-OpsBench (452 case, 40 loại nguyên nhân gốc, toàn stack K8s, dùng snapshot tất định nên tái lập được 100%) và RCA Benchmark của Alibaba Cloud (công bố 6/2026). Cả hai đáng đánh giá lại trước khi chốt bộ test cuối, nhưng **không** nên chặn tiến độ giai đoạn 1.

### Vì sao RCAEval là bộ chính

- Là bộ duy nhất vừa **đủ 3 modality**, vừa **nhẹ** (3.4GB parquet), vừa có **API Python sẵn** để tải và đọc — chạy được trên máy cá nhân, không cần dựng cụm.
- Cấu trúc mỗi case rất khớp với FR-B-06:
  ```
  {benchmark}_{service}_{fault}_{instance}/
    metrics.parquet   # hoặc metrics.json — chuỗi thời gian
    logs.csv          # RE2 / RE3
    traces.csv        # RE2 / RE3
    inject_time.txt   # mốc bắt đầu sự cố (Unix timestamp)
  ```
  `cases.parquet` là chỉ mục trung tâm: liệt kê cả 735 case kèm dịch vụ gốc, loại lỗi, thời điểm inject.
- Hệ thống nguồn (Online Boutique, Sock Shop, Train Ticket) trùng với harness đã liệt kê ở `AUTOSRE-DOMAIN.md` mục 4 → sau này tự sinh thêm case cũng cùng hình dạng dữ liệu.
- Có 15 baseline tái lập được để so sánh, khỏi phải tự dựng đường cơ sở.

**Cách lấy:**
```python
from huggingface_hub import snapshot_download
snapshot_download(repo_id="phamquiluan/RCAEval", repo_type="dataset",
                  allow_patterns="re2*")   # RE2 = bộ đủ metric + log + trace
```

---

## 3. Lộ trình dùng — 3 bước

**Bước 1 — RCAEval RE2 (270 case, đủ 3 modality).** Dùng để dựng và test toàn bộ đường ống FR-B-02→06 rồi chấm top-1/top-3 lần đầu. Chia train/test rõ ràng ngay từ đầu; **không** tinh chỉnh prompt trên chính tập dùng để báo cáo số.

**Bước 2 — RCAEval RE3 (90 case lỗi mức code) + Nezha.** Hai bộ này ép Core phải chỉ ra nguyên nhân **mịn hơn tên service** — đúng thứ tạo ra giá trị khác biệt so với K8s/CodeDeploy đã nêu ở `AUTOSRE-DOMAIN.md` mục 1.3.

**Bước 3 — OpenRCA.** Chỉ chạy sau khi bước 1–2 ổn định, vì đây là bộ khó nhất và nặng nhất (68GB). Đây là bộ dùng để báo cáo con số "thật".

---

## 4. Chỗ thiếu hụt phải tự bù: input triển khai / CI-CD

**Không có bộ dữ liệu công khai nào gắn sự kiện triển khai (deploy/change) với sự cố kèm ground truth.** Các nghiên cứu về đề tài này đều chạy trên kho sự cố nội bộ của doanh nghiệp, không phát hành ra ngoài. Trong khi đó thay đổi/triển khai là nguyên nhân của tới ~70% sự cố hệ thống đang chạy — tức đây là nguồn tín hiệu quan trọng bậc nhất.

Hệ quả trực tiếp:

- FR-B-05 (thu thập mã nguồn + lịch sử triển khai) **không test được bằng dataset có sẵn**.
- Toàn bộ 4 bộ ở mục 2 chỉ phủ 3/5 nguồn dữ liệu mà `AUTOSRE-DOMAIN.md` mục 1.2 liệt kê.
- → Phải tự dựng harness cho nhánh này. Pattern đã nêu sẵn ở `AUTOSRE-DOMAIN.md` mục 4: `nginx` bad-image-tag + `kubectl rollout undo`, ground truth là chính commit/deploy mình cố ý đẩy lên.

Đây nên là hạng mục harness tự sinh **đầu tiên**, không phải làm sau, vì nó là chỗ duy nhất dataset công khai không đỡ được.

---

## 5. Hiệu chỉnh kỳ vọng — số liệu GROOT không dùng làm điều kiện mở giai đoạn 2 được

`AUTOSRE-DOMAIN.md` mục 2 đang lấy GROOT (top-1 78%, top-3 95%) làm mốc để mở giai đoạn 2. Cần chỉnh lại cách hiểu mốc này:

- GROOT đo trên **kho sự cố nội bộ của eBay**, không công khai → không tái lập, không so sánh trực tiếp được.
- Trên benchmark công khai, khoảng cách rất lớn: trên OpenRCA, mô hình tốt nhất kèm agent thiết kế riêng chỉ giải được **11.34%** số case.

Nghĩa là: **GROOT là mốc tham chiếu về mặt kiến trúc, không phải ngưỡng nghiệm thu.** Ngưỡng mở giai đoạn 2 nên đặt theo số đo trên chính bộ test đã chọn ở mục 3, và nên đặt tương đối (vượt baseline mạnh nhất của RCAEval trên cùng tập) thay vì tuyệt đối. Lấy 78%/95% làm điều kiện cứng thì gần như chắc chắn giai đoạn 2 sẽ không bao giờ mở.

---

## 6. Việc cần làm tiếp

- [ ] Tải RCAEval RE2, viết adapter đọc `metrics.parquet` / `logs.csv` / `traces.csv` → cấu trúc ngữ cảnh sự cố thống nhất (FR-B-06)
- [ ] Viết bộ chấm top-1/top-3 đối chiếu với `cases.parquet`, cố định tập train/test
- [ ] Dựng harness deploy-correlation (mục 4) — không có nguồn công khai thay thế
- [ ] Chuẩn bị bộ dữ liệu nhạy cảm mẫu để nghiệm thu FR-B-07/FR-B-08 (log công khai đã được làm sạch sẵn, không chứa token/PII thật nên không test được che dữ liệu)
- [ ] Đánh giá lại Cloud-OpsBench và RCA Benchmark (Alibaba Cloud) trước khi chốt bộ test cuối
- [ ] Cập nhật lại điều kiện mở giai đoạn 2 ở `AUTOSRE-DOMAIN.md` theo mục 5

---

## Nguồn tham khảo

- RCAEval — https://github.com/phamquiluan/RCAEval · https://arxiv.org/abs/2412.17015 · https://zenodo.org/records/14590730
- OpenRCA (ICLR'25) — https://github.com/microsoft/OpenRCA · https://openreview.net/forum?id=M4qNIzQYpd
- Nezha (FSE'23) — https://github.com/IntelligentDDS/Nezha · https://dl.acm.org/doi/10.1145/3611643.3616249
- LEMMA-RCA — https://lemma-rca.github.io/ · https://arxiv.org/abs/2406.05375
- AIOpsLab — https://arxiv.org/abs/2501.06706
- Cloud-OpsBench — https://arxiv.org/html/2603.00468
- Alibaba Cloud RCA Benchmark — https://www.alibabacloud.com/blog/alibaba-cloud-releases-rca-benchmark-the-industrys-first-open-source-root-cause-analysis-benchmark-system-for-agentic-ops_603252
