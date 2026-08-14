# Thiết kế cơ sở dữ liệu — Nền tảng AutoSRE

Thiết kế lại từ đầu, bám theo [`REQUIREMENTS.md`](REQUIREMENTS.md) (AUTOSR4 v6.0,
132 yêu cầu chức năng). Mỗi bảng tồn tại vì có yêu cầu cụ thể đòi nó. Những chỗ
đặc tả chưa quyết được, schema để lộ ra thay vì đoán hộ.

| | |
| --- | --- |
| Phạm vi | Toàn bộ khối A–F |
| Số bảng | 64 |
| Số schema | 6 — mỗi khối chức năng một schema |
| Cô lập tổ chức | Row Level Security, ép ở tầng dữ liệu |
| Câu còn để ngỏ | 3 |

Các sơ đồ dưới đây dùng cú pháp Mermaid, GitHub render trực tiếp.

Cùng lược đồ này ở dạng DBML: [`database.dbml`](database.dbml). Dán vào
[dbdiagram.io](https://dbdiagram.io/d) để xem sơ đồ tương tác, hoặc xuất ra SQL:

```bash
npx @dbml/cli dbml2sql --postgres docs/database.dbml -o schema.sql
```

---

## Tổng quan

Sáu schema, tương ứng một-một với sáu khối chức năng ở mục 8 của đặc tả. Ranh
giới schema chính là đường cắt dịch vụ sau này, nên khi tách khối nào ra chạy
riêng thì biên đã vạch sẵn — không phải sắp xếp lại bảng.

| Schema | Khối | Bảng | Tiền tố tên bảng |
| --- | --- | ---: | --- |
| `a_control` | A · Control Panel | 39 | `iam_` `svc_` `pol_` `inc_` `apr_` |
| `b_reasoning` | B · Core Reasoning | 5 | `rsn_` |
| `c_patch` | C · Patch & Sandbox | 3 | `pch_` |
| `d_deploy` | D · Deployment & Rollback | 6 | `dep_` |
| `e_knowledge` | E · Knowledge & Data | 5 | `kb_` `aud_` |
| `f_integration` | F · Integration | 6 | `int_` |

Tên schema có tiền tố chữ cái để mọi công cụ — psql, dbdiagram, IDE — xếp chúng
đúng thứ tự luồng A → F. Tên bảng mang tiền tố vùng nghiệp vụ, nên đọc tên bảng
là biết ngay nó thuộc đâu, không cần tra lại sơ đồ.

```mermaid
flowchart LR
  subgraph A["a_control · 39 bảng"]
    iam[("iam_* · 12")]
    cat[("svc_* · 5")]
    pol[("pol_* · 8")]
    inc[("inc_* · 6")]
    app[("apr_* · 8")]
  end
  subgraph B["b_reasoning · 5"]
    rea[("rsn_*")]
  end
  subgraph C["c_patch · 3"]
    pat[("pch_*")]
  end
  subgraph D["d_deploy · 6"]
    dep[("dep_*")]
  end
  subgraph E["e_knowledge · 5"]
    kno[("kb_* · 3")]
    aud[("aud_* · 2")]
  end
  subgraph F["f_integration · 6"]
    int[("int_*")]
  end

  iam --> cat
  iam --> app
  cat --> pol
  cat --> inc
  pol -.->|ghim phiên bản| inc
  inc --> rea
  rea --> pat
  pat --> app
  app -->|chứng thực| dep
  inc --> kno
  dep --> aud
  app --> aud
  cat --> int
  int -.->|bí mật| pol
```

Nét liền là khoá ngoại theo hướng phụ thuộc. Nét đứt là quan hệ ghim phiên bản:
sự cố giữ lại đúng bản chính sách đang hiệu lực lúc nó mở, không đọc bản hiện tại.

Đọc sơ đồ theo một câu: sự cố vào ở `inc_*`, AI đoán ở `rsn_*`, vá ở `pch_*`,
người duyệt ở `apr_*`, triển khai ở `dep_*`, đúc kết ở `kb_*` — mọi bước ghi
vào `aud_*`.

---

## Bảy nguyên tắc chi phối toàn bộ schema

Mỗi nguyên tắc đến từ một yêu cầu cụ thể, không phải từ thói quen thiết kế.

| Nguyên tắc | Vì yêu cầu | Thể hiện trong schema |
| --- | --- | --- |
| Cô lập tổ chức ép ở tầng dữ liệu | FR-E-19 | Mọi bảng nghiệp vụ có `organization_id` và bật RLS. Truy vấn quên lọc trả rỗng, không trả nhầm dữ liệu tổ chức khác |
| Cấu hình không bao giờ bị ghi đè | FR-E-16, FR-A-14 | Bảng chính sách dùng dòng phiên bản `valid_from`/`valid_to`. Sửa là thêm dòng mới |
| Sự cố ghim phiên bản chính sách | FR-A-11 | `incidents.permission_scope_id` và `threshold_set_id` trỏ tới đúng phiên bản lúc mở, nên đổi quyền giữa chừng không hồi tố |
| Kiểm toán chỉ thêm, có xích băm | FR-E-12, FR-E-13 | Thu hồi quyền `UPDATE`/`DELETE` của vai trò ứng dụng; mỗi dòng mang `prev_hash` |
| Chứng thực dùng đúng một lần | FR-D-01, FR-D-02 | `attestations.nonce` duy nhất, `used_at` đặt bằng `UPDATE … WHERE used_at IS NULL` |
| Ba trạng thái dữ liệu, không phải hai | FR-F-06 | `context_snapshots.collection_status` phân biệt *có dữ liệu*, *dữ liệu bằng 0*, *nguồn không hỗ trợ* |
| Không xoá cứng người dùng | FR-A-03 | `users.status` và `disabled_at`, không có đường xoá dòng |

---

## A.1 · `iam_*` — danh tính và truy cập

Danh tính là dữ liệu toàn cục, không thuộc tổ chức nào — nên `iam_users` **không**
mang `organization_id`. Quan hệ với tổ chức nằm ở `iam_org_members`, vai trò
cấp theo từng tổ chức qua `iam_user_roles` (FR-A-04).

```mermaid
erDiagram
  IAM_ORGS ||--o{ IAM_ORG_MEMBERS : "có thành viên"
  IAM_ORGS ||--o{ IAM_IDENTITY_PROVIDERS : "cấu hình"
  IAM_ORGS ||--o{ IAM_TEAMS : "sở hữu"
  IAM_USERS ||--o{ IAM_ORG_MEMBERS : "tham gia"
  IAM_USERS ||--o{ IAM_USER_IDENTITIES : "liên kết"
  IAM_USERS ||--o{ IAM_SESSIONS : "mở"
  IAM_USERS ||--o{ IAM_USER_ROLES : "được cấp"
  IAM_USERS ||--o{ IAM_TEAM_MEMBERS : "thuộc"
  IAM_IDENTITY_PROVIDERS ||--o{ IAM_USER_IDENTITIES : "xác thực"
  IAM_ROLES ||--o{ IAM_USER_ROLES : "định nghĩa"
  IAM_TEAMS ||--o{ IAM_TEAM_MEMBERS : "gồm"
  IAM_SESSIONS ||--o{ IAM_REFRESH_TOKENS : "phát hành"
  IAM_REFRESH_TOKENS ||--o| IAM_REFRESH_TOKENS : "xoay vòng thành"

  IAM_ORGS {
    uuid id PK
    text name
    citext slug UK
    text status
  }
  IAM_USERS {
    uuid id PK
    citext email UK
    citext username UK
    text password_hash "chỉ tài khoản dự phòng"
    bool is_break_glass "FR-A-02"
    text status "active|disabled"
    timestamptz disabled_at
    timestamptz last_login_at
  }
  IAM_IDENTITY_PROVIDERS {
    uuid id PK
    uuid organization_id FK
    text kind "oidc|saml"
    text issuer UK
    bool enabled
  }
  IAM_USER_IDENTITIES {
    uuid id PK
    uuid user_id FK
    uuid identity_provider_id FK
    text subject "UK cùng provider"
  }
  IAM_ORG_MEMBERS {
    uuid organization_id PK
    uuid user_id PK
    timestamptz joined_at
  }
  IAM_ROLES {
    uuid id PK
    text code UK "on_call_sre|developer|eng_manager|system_admin"
  }
  IAM_USER_ROLES {
    uuid organization_id PK
    uuid user_id PK
    uuid role_id PK
    uuid granted_by FK
    timestamptz revoked_at
  }
  IAM_TEAMS {
    uuid id PK
    uuid organization_id FK
    text name
  }
  IAM_TEAM_MEMBERS {
    uuid team_id PK
    uuid user_id PK
  }
  IAM_SESSIONS {
    uuid id PK
    uuid user_id FK
    uuid organization_id FK "tổ chức đang thao tác"
    timestamptz last_seen_at "FR-A-05 idle"
    timestamptz idle_expires_at
    timestamptz absolute_expires_at
    timestamptz revoked_at
  }
  IAM_REFRESH_TOKENS {
    uuid id PK
    uuid session_id FK
    text token_hash UK "sha256, không lưu token thô"
    timestamptz used_at
    uuid replaced_by_id FK
  }
  IAM_LOGIN_ATTEMPTS {
    uuid id PK
    citext email
    inet ip_address
    bool succeeded
    timestamptz attempted_at
  }
```

`refresh_tokens.replaced_by_id` tự trỏ vào chính bảng, tạo chuỗi xoay vòng. Khi
một token đã tiêu bị dùng lại, lần theo chuỗi là biết toàn bộ phiên cần thu hồi.

> **Thêm ngoài đặc tả — `iam_login_attempts`.** Không phục vụ yêu cầu nào. Đặc tả
> **không có** yêu cầu nào về giới hạn tần suất hay chống dò mật khẩu ở đăng
> nhập, dù FR-F-14 lo rất kỹ chiều AutoSRE gọi ra ngoài. Với hệ thống có quyền
> ghi vào production, tôi cho đây là thiếu sót của đặc tả. Không đồng ý thì bỏ
> bảng này đi, không ảnh hưởng phần còn lại.

---

## A.2 · `svc_*` — dịch vụ và sở hữu

FR-A-09 đòi *"mỗi dịch vụ luôn xác định được ai là người duyệt hợp lệ tại một
thời điểm bất kỳ"* — nên lịch trực phải là các ca có mốc thời gian, không phải
một danh sách người.

```mermaid
erDiagram
  SVC_SERVICES ||--o{ SVC_DATA_SOURCES : "khai báo"
  SVC_SERVICES ||--o{ SVC_TEAMS : "được sở hữu bởi"
  SVC_SERVICES ||--o{ SVC_ONCALL_SCHEDULES : "có lịch"
  SVC_ONCALL_SCHEDULES ||--o{ SVC_ONCALL_SHIFTS : "chia ca"

  SVC_SERVICES {
    uuid id PK
    uuid organization_id FK
    text name
    text environment
    text criticality
    bool autosre_enabled "FR-A-10"
    text mode "normal|shadow (FR-A-42)"
  }
  SVC_DATA_SOURCES {
    uuid id PK
    uuid service_id FK
    text source_kind "logs|metrics|traces|repo|cicd|chat"
    uuid integration_id FK
    bool required "FR-A-08"
  }
  SVC_TEAMS {
    uuid service_id PK
    uuid team_id PK
    text relation "owner|responder"
  }
  SVC_ONCALL_SCHEDULES {
    uuid id PK
    uuid service_id FK
    text timezone
  }
  SVC_ONCALL_SHIFTS {
    uuid id PK
    uuid schedule_id FK
    uuid user_id FK
    timestamptz starts_at
    timestamptz ends_at
  }
```

`service_data_sources.required` là cách thực thi tiêu chí của FR-A-08: bật
AutoSRE bị chặn nếu chưa khai báo tối thiểu nguồn log và kho mã nguồn.

---

## A.3 · `pol_*` — chính sách và an toàn

Phần nhiều ràng buộc nhất, vì nó giữ những thứ quyết định AI được phép làm gì.
Mọi bảng ở đây đều có phiên bản.

```mermaid
erDiagram
  POL_PERMISSION_SCOPES ||--o{ POL_CONFIG_WHITELIST : "cho phép sửa"
  POL_THRESHOLD_SETS ||--o{ POL_THRESHOLD_VALUES : "chứa"
  POL_RULES ||--o{ POL_VIOLATIONS : "bị vi phạm bởi"

  POL_PERMISSION_SCOPES {
    uuid id PK
    uuid organization_id FK
    uuid service_id FK
    int tier "1..4 (FR-A-11)"
    timestamptz effective_from
    timestamptz superseded_at "NULL = đang hiệu lực"
    uuid changed_by FK
    text change_reason "FR-A-14"
  }
  POL_CONFIG_WHITELIST {
    uuid id PK
    uuid permission_scope_id FK
    text config_key "FR-A-12 mặc định rỗng"
  }
  POL_THRESHOLD_SETS {
    uuid id PK
    uuid organization_id FK
    uuid service_id FK "NULL = toàn tổ chức"
    timestamptz valid_from
    timestamptz valid_to "FR-E-17"
    uuid changed_by FK
    text change_reason
  }
  POL_THRESHOLD_VALUES {
    uuid threshold_set_id PK
    text key PK "min_confidence|approval_deadline|…"
    numeric value
    numeric allowed_min "xem ghi chú"
    numeric allowed_max
  }
  POL_RULES {
    uuid id PK
    uuid organization_id FK
    text code
    text expression
    bool enabled
  }
  POL_VIOLATIONS {
    uuid id PK
    uuid policy_rule_id FK
    uuid attempted_by FK
    jsonb attempted_payload
  }
  POL_KILL_SWITCHES {
    uuid id PK
    uuid organization_id FK
    uuid service_id FK "NULL = toàn hệ thống"
    bool engaged
    bool allows_rollback "xem ghi chú"
    uuid engaged_by FK
  }
  POL_FREEZE_WINDOWS {
    uuid id PK
    uuid organization_id FK
    uuid service_id FK
    timestamptz starts_at
    timestamptz ends_at
  }
```

> **⚠ Mâu thuẫn trong đặc tả — schema buộc phải chọn.**
> FR-D-04 nói khi kill-switch bật thì khối D *"không thực hiện bất kỳ hành động
> ghi nào"*. Nhưng FR-D-10 đòi tự động quay lui khi chỉ số vượt ngưỡng — mà quay
> lui **là** hành động ghi. Bấm kill-switch giữa lúc triển khai ở mốc 50% lưu
> lượng sẽ khoá dịch vụ lại ở đúng trạng thái hỏng dở.
>
> Cột `kill_switches.allows_rollback` mặc định `true` là cách tôi đọc đúng ý:
> chặn hành động tiến tới, không chặn đường lùi. Nó nằm trong schema thay vì ẩn
> trong mã nguồn, để đây là quyết định có người ký.

> **Thêm ngoài đặc tả — `allowed_min`/`allowed_max`.** FR-A-13 (Must) cho người
> quản trị đặt ngưỡng tự do, còn thứ chặn giá trị vô lý là FR-A-15 — chỉ mức
> *Should*. Nghĩa là đặt mức tin cậy tối thiểu bằng 0 vẫn hợp lệ theo đặc tả, và
> mọi giả thuyết yếu đi thẳng sang sinh vá. Đặt khoảng hợp lệ ngay cạnh giá trị
> làm ràng buộc này không phụ thuộc việc FR-A-15 có được làm hay không.

---

## A.4 · `inc_*` — vòng đời sự cố

`alerts.dedup_key` có ràng buộc duy nhất theo tổ chức — đó là cách thực thi
FR-A-23 ở tầng dữ liệu, không phải bằng một đoạn kiểm tra trong mã có thể bị bỏ
sót khi chạy nhiều tiến trình.

```mermaid
erDiagram
  INC_INGEST_ENDPOINTS ||--o{ INC_ALERTS : "nhận qua"
  INC_ALERTS }o--o| INC_INCIDENTS : "gộp vào"
  INC_INCIDENTS ||--o{ INC_TRANSITIONS : "chuyển trạng thái"
  INC_INCIDENTS ||--o{ INC_PIPELINE_RUNS : "chạy"
  INC_PIPELINE_RUNS ||--o{ INC_PIPELINE_STEPS : "gồm bước"

  INC_INGEST_ENDPOINTS {
    uuid id PK
    uuid organization_id FK
    text token_hash "FR-A-16"
    bool enabled
  }
  INC_ALERTS {
    uuid id PK
    uuid organization_id FK
    uuid ingest_endpoint_id FK
    uuid incident_id FK "NULL nếu bị từ chối"
    text dedup_key UK "FR-A-23"
    jsonb payload
    bool accepted
    text rejection_reason "FR-A-07"
  }
  INC_INCIDENTS {
    uuid id PK
    uuid organization_id FK
    uuid service_id FK
    text severity
    text status "8 trạng thái FR-A-18"
    int alert_count "FR-A-17"
    uuid permission_scope_id FK "ghim FR-A-11"
    uuid threshold_set_id FK "ghim FR-A-13"
    text outcome_label "FR-E-09"
    timestamptz opened_at
    timestamptz closed_at
  }
  INC_TRANSITIONS {
    uuid id PK
    uuid incident_id FK
    text from_status
    text to_status
    text actor_type "user|block|system"
    uuid actor_user_id FK
    timestamptz occurred_at
  }
  INC_PIPELINE_RUNS {
    uuid id PK
    uuid incident_id FK
    timestamptz cancel_requested_at "FR-A-21"
    uuid cancelled_by FK
    text outcome
  }
  INC_PIPELINE_STEPS {
    uuid id PK
    uuid pipeline_run_id FK
    text block "B|C|D"
    int attempt_no "FR-A-22"
    text status
  }
```

`pipeline_steps.attempt_no` là lý do FR-A-22 không ghi đè kết quả cũ: chạy lại
tạo dòng mới với số lần thử tăng lên, hai lần chạy cùng tồn tại.

---

## A.5 · `apr_*` — phê duyệt

`apr_evidence_views` là bảng khiến FR-A-25 thực thi được ở phía máy chủ. Nếu chỉ khoá
nút Duyệt trên giao diện thì gọi thẳng API là xong; có bảng này thì tạo quyết
định duyệt mà chưa có dòng xem bằng chứng tương ứng sẽ bị chặn.

```mermaid
erDiagram
  APR_REQUESTS ||--o{ APR_EVIDENCE_VIEWS : "yêu cầu xem trước"
  APR_REQUESTS ||--o{ APR_ESCALATIONS : "leo thang"
  APR_REQUESTS }o--o| APR_REJECTION_REASONS : "từ chối vì"
  APR_REQUESTS }o--o| APR_DELEGATIONS : "quyết theo uỷ quyền"
  APR_ESCALATION_POLICIES ||--o{ APR_ESCALATION_STEPS : "gồm bước"
  APR_ESCALATION_STEPS ||--o{ APR_ESCALATIONS : "kích hoạt"
  APR_REQUESTS ||--o{ APR_NOTIFICATIONS : "gửi"

  APR_REQUESTS {
    uuid id PK
    uuid incident_id FK
    uuid patch_id FK
    timestamptz deadline_at "FR-A-27"
    text decision "approved|rejected|expired"
    uuid decided_by FK
    uuid rejection_reason_id FK "FR-A-26"
    uuid delegation_id FK "FR-A-28"
  }
  APR_EVIDENCE_VIEWS {
    uuid id PK
    uuid approval_request_id FK
    uuid user_id FK
    text section "hypothesis|patch|verification"
    timestamptz viewed_at
  }
  APR_REJECTION_REASONS {
    uuid id PK
    text code "wrong_diagnosis|wrong_patch|too_risky|handled_otherwise"
  }
  APR_DELEGATIONS {
    uuid id PK
    uuid delegator_user_id FK
    uuid delegate_user_id FK
    timestamptz starts_at
    timestamptz ends_at
  }
  APR_ESCALATION_POLICIES {
    uuid id PK
    uuid organization_id FK
    uuid service_id FK
  }
  APR_ESCALATION_STEPS {
    uuid id PK
    uuid policy_id FK
    int step_no
    uuid target_user_id FK
    uuid target_team_id FK
    interval wait_for
  }
  APR_ESCALATIONS {
    uuid id PK
    uuid approval_request_id FK
    uuid escalation_step_id FK
    timestamptz escalated_at
  }
  APR_NOTIFICATIONS {
    uuid id PK
    uuid approval_request_id FK
    text channel "slack|email|sms"
    bool is_fallback "FR-A-30"
    uuid reminder_of_id FK "FR-A-32"
    bool delivered
  }
```

> **Đặc tả chưa nói.** FR-A-27 (leo thang khi hết hạn) và FR-A-28 (uỷ quyền) giao
> nhau mà không ai định nghĩa: một yêu cầu đã uỷ quyền rồi hết hạn thì leo thang
> theo chuỗi của người uỷ quyền hay của người được uỷ quyền? Schema cho phép cả
> hai, nhưng quy tắc chọn là quyết định nghiệp vụ còn thiếu.

---

## B.1 · `rsn_*` — chẩn đoán

`rsn_evidence` là bảng riêng chứ không phải một cột văn bản: FR-B-12 nói
*"không giả thuyết nào được trả về nếu thiếu ít nhất một trích dẫn bằng chứng cụ
thể"* — ràng buộc đó chỉ ép được nếu bằng chứng là bản ghi có khoá ngoại.

```mermaid
erDiagram
  RSN_CONTEXT_SNAPSHOTS ||--o{ RSN_EVIDENCE : "được trích dẫn"
  RSN_HYPOTHESES ||--|{ RSN_EVIDENCE : "bắt buộc có"
  RSN_HYPOTHESES ||--o{ RSN_STEPS : "ghi lại"

  RSN_CONTEXT_SNAPSHOTS {
    uuid id PK
    uuid incident_id FK
    text source_kind "logs|metrics|traces|repo"
    text collection_status "present|empty|unsupported"
    int record_count
    timestamptz range_start
    timestamptz range_end
  }
  RSN_HYPOTHESES {
    uuid id PK
    uuid incident_id FK
    int rank
    text statement
    numeric confidence "FR-B-13"
    text confidence_basis
    bool below_threshold "FR-B-15"
  }
  RSN_EVIDENCE {
    uuid id PK
    uuid hypothesis_id FK
    uuid context_snapshot_id FK
    text excerpt_ref
  }
  RSN_STEPS {
    uuid id PK
    uuid hypothesis_id FK
    int step_no
    text description
    uuid referenced_incident_id FK "tiền lệ đã dùng"
  }
  RSN_MASKING_EVENTS {
    uuid id PK
    uuid incident_id FK
    text detector
    text category "secret|token|pii"
    int occurrences "chỉ đếm, FR-B-09"
  }
```

`rsn_masking_events` cố tình không có cột nào chứa giá trị gốc, kể cả dạng băm.
FR-B-09 chỉ cho ghi số lượng và loại.

---

## C.1 · `pch_*` — bản vá và kiểm chứng

FR-C-08 có tiêu chí chấp nhận sắc nhất trong cả đặc tả: bản vá chỉ hợp lệ khi
kịch bản kiểm thử **thất bại trước** và **thành công sau**. Hai boolean riêng
biệt làm điều đó kiểm chứng được bằng một câu truy vấn.

```mermaid
erDiagram
  PCH_PATCHES ||--o{ PCH_SANDBOX_RUNS : "kiểm chứng qua"
  PCH_SANDBOX_RUNS ||--|| PCH_VERIFICATIONS : "cho kết quả"

  PCH_PATCHES {
    uuid id PK
    uuid incident_id FK
    uuid hypothesis_id FK "FR-C-04"
    text patch_type "rollback_plan|config_change|code_change"
    text content_ref
    text pull_request_url "FR-C-14 luôn ở trạng thái nháp"
  }
  PCH_SANDBOX_RUNS {
    uuid id PK
    uuid patch_id FK
    int attempt_no "FR-C-11"
    text environment_ref
    bool isolation_verified "FR-C-06"
    timestamptz torn_down_at "FR-C-12"
  }
  PCH_VERIFICATIONS {
    uuid id PK
    uuid sandbox_run_id FK
    bool reproduced_before_patch "FR-C-08"
    bool passed_after_patch "FR-C-08"
    bool regression_passed "FR-C-09"
    text log_ref "FR-C-10"
  }
```

`patches.patch_type` phải nằm trong phạm vi mà `incidents.permission_scope_id`
cho phép, và bị kiểm lại lần nữa ở khối D (FR-D-03).

---

## D.1 · `dep_*` — triển khai

Khối duy nhất được ghi vào production, nên schema thiên về khả năng dừng lại hơn
là khả năng làm nhiều việc. `config_changes.previous_value` tồn tại vì FR-D-06
đòi mọi thay đổi cấu hình phải hoàn tác được.

```mermaid
erDiagram
  DEP_ATTESTATIONS ||--o| DEP_DEPLOYMENTS : "cho phép đúng một lần"
  DEP_DEPLOYMENTS ||--o{ DEP_STAGES : "chia mốc"
  DEP_STAGES ||--o{ DEP_STAGE_METRICS : "đo"
  DEP_DEPLOYMENTS ||--o{ DEP_CONFIG_CHANGES : "áp dụng"
  DEP_DEPLOYMENTS ||--o{ DEP_ROLLBACKS : "hoàn tác bởi"

  DEP_ATTESTATIONS {
    uuid id PK
    uuid approval_request_id FK
    uuid patch_id FK
    uuid service_id FK
    text nonce UK "FR-D-02"
    timestamptz expires_at
    timestamptz used_at "NULL = chưa tiêu"
  }
  DEP_DEPLOYMENTS {
    uuid id PK
    uuid attestation_id FK
    text idempotency_key UK "FR-D-13"
    text strategy "merge_pr|config|rollback"
    text status
  }
  DEP_STAGES {
    uuid id PK
    uuid deployment_id FK
    int traffic_percent "FR-D-08"
    timestamptz evaluated_at
    text decision "advance|hold|rollback"
  }
  DEP_STAGE_METRICS {
    uuid id PK
    uuid deployment_stage_id FK
    text metric_key
    numeric baseline_value "FR-D-09"
    numeric observed_value
    bool breached "FR-D-10"
  }
  DEP_CONFIG_CHANGES {
    uuid id PK
    uuid deployment_id FK
    text config_key
    text previous_value "FR-D-06"
    text new_value
  }
  DEP_ROLLBACKS {
    uuid id PK
    uuid deployment_id FK
    text trigger "automatic|manual|kill_switch"
    uuid requested_by FK "NULL nếu tự động"
    text status
  }
```

`attestations.used_at` và `deployments.idempotency_key` là hai cổng chặn trùng
lặp độc lập: một cái chặn dùng lại chứng thực, một cái chặn gửi lại lệnh.

---

## E.1 · `kb_*` và `aud_*` — kho tri thức và kiểm toán

Kho tri thức tách biểu diễn ngữ nghĩa ra bảng riêng, vì FR-E-10 đòi sinh lại chỉ
mục khi đổi mô hình nhúng mà không mất dữ liệu gốc.

```mermaid
erDiagram
  KB_ENTRIES ||--o{ KB_EMBEDDINGS : "được nhúng"
  KB_ENTRIES ||--o{ KB_REVIEWS : "bị đánh dấu"
  AUD_LOGS ||--o| AUD_LOGS : "nối xích băm"
  AUD_ARCHIVE_BATCHES ||--o{ AUD_LOGS : "lưu trữ lạnh"

  KB_ENTRIES {
    uuid id PK
    uuid organization_id FK
    uuid incident_id FK
    text symptom_summary
    text root_cause_summary
    text outcome_label "FR-E-09"
    bool disputed "FR-E-08"
    uuid disputed_by FK
  }
  KB_EMBEDDINGS {
    uuid id PK
    uuid knowledge_entry_id FK
    text model_name
    text model_version "FR-E-10"
    vector embedding
  }
  KB_REVIEWS {
    uuid id PK
    text kind "duplicate|conflict"
    uuid entry_a_id FK
    uuid entry_b_id FK
    timestamptz resolved_at
  }
  AUD_LOGS {
    bigint seq PK "tăng đơn điệu"
    uuid organization_id FK
    text actor_type "user|block|system"
    uuid actor_user_id FK
    text action
    text target_type
    uuid target_id
    uuid incident_id FK
    jsonb payload
    bytea prev_hash "FR-E-13"
    bytea entry_hash
    timestamptz occurred_at
  }
  AUD_ARCHIVE_BATCHES {
    uuid id PK
    bigint from_seq
    bigint to_seq
    text storage_ref "FR-E-15"
  }
```

### Tính chỉ-ghi-thêm ép ở quyền, không ở quy ước

```sql
REVOKE UPDATE, DELETE, TRUNCATE ON e_knowledge.aud_logs FROM autosre_app;
GRANT  INSERT, SELECT                ON e_knowledge.aud_logs TO   autosre_app;
```

FR-E-12 nói *"không cho phép sửa hoặc xoá qua bất kỳ giao diện nào, kể cả bởi
quản trị viên cao nhất"*. Một quy ước trong mã nguồn không thoả được câu đó —
chỉ có quyền ở tầng cơ sở dữ liệu mới thoả.

---

## F.1 · `int_*` — tích hợp

Bí mật kết nối nằm ở bảng riêng, mã hoá, và **không có đường đọc lại dạng rõ**
(FR-E-18, FR-A-45). Ứng dụng chỉ ghi và tham chiếu; giải mã do một dịch vụ khoá
riêng làm.

```mermaid
erDiagram
  INT_ADAPTERS ||--o{ INT_INTEGRATIONS : "hiện thực"
  INT_INTEGRATIONS ||--o{ INT_SECRETS : "cần"
  INT_INTEGRATIONS ||--o{ INT_HEALTH_CHECKS : "kiểm tra"
  INT_INTEGRATIONS ||--o{ INT_EXTERNAL_CALLS : "gọi qua"

  INT_ADAPTERS {
    uuid id PK
    text kind "monitoring|logs|metrics|traces|repo|cicd|chat|deploy"
    text provider
    text version "FR-F-04"
    jsonb capabilities "FR-F-03"
    bool enabled "FR-F-02"
  }
  INT_INTEGRATIONS {
    uuid id PK
    uuid organization_id FK
    uuid adapter_id FK
    text name
    text base_url
    text status
  }
  INT_SECRETS {
    uuid id PK
    uuid organization_id FK
    uuid integration_id FK
    text key
    bytea ciphertext "không đọc lại được"
    int key_version "FR-F-10"
    timestamptz rotated_at
  }
  INT_HEALTH_CHECKS {
    uuid id PK
    uuid integration_id FK
    bool healthy
    int latency_ms
    text error_message "FR-A-46"
  }
  INT_EXTERNAL_CALLS {
    uuid id PK
    uuid integration_id FK
    uuid incident_id FK
    text operation
    int duration_ms
    int status_code "FR-F-19"
  }
  INT_HEARTBEATS {
    uuid id PK
    text block "B|C|D"
    text instance_id
    bool healthy
    timestamptz reported_at "FR-A-44"
  }
```

`adapters.capabilities` là cách FR-F-03 đạt tiêu chí của nó: tổ chức chưa có hệ
thống tracing thì giao diện không hiện chức năng phụ thuộc tracing như thể nó
đang chạy.

---

## Ba câu schema không tự quyết thay

Thiết kế cố ý dừng lại ở ba chỗ, vì trả lời hộ sẽ khoá cứng một lựa chọn mà sửa
về sau rất đắt.

### 1 · Một người dùng thuộc một hay nhiều tổ chức?

Schema hiện chọn **nhiều**: `iam_users` không có `organization_id`, quan hệ nằm ở
`iam_org_members`, và `sessions.organization_id` ghi tổ chức mà phiên đang
thao tác. Đặc tả không nói gì, nhưng FR-A-04 cấp vai trò theo từng tổ chức nên
mô hình nhiều-nhiều là cách đọc nhất quán nhất.

Nếu thực tế mỗi người chỉ thuộc một tổ chức, bỏ `iam_org_members` và đưa
`organization_id` vào `iam_users` sẽ đơn giản hơn đáng kể — và đăng nhập không cần
bước chọn tổ chức.

### 2 · Chế độ quan sát có cho tạo pull request nháp không?

FR-A-42 nói shadow mode *"không thực hiện thay đổi nào lên production"*, nhưng
FR-C-14 vẫn tạo pull request nháp trên kho mã nguồn thật. Kho mã không phải
production runtime, nhưng vẫn là ghi ra hệ thống thật của tổ chức. Câu trả lời
quyết định `services.mode` chặn khối C hay chỉ chặn khối D.

### 3 · Kill-switch có chặn cả đường lùi không?

Cột `kill_switches.allows_rollback` đang mặc định `true`. Muốn đúng theo chữ của
FR-D-04 thì đổi mặc định thành `false` — nhưng nên biết rõ hệ quả trước khi chọn.

---

## Ghi chú

Thiết kế dẫn xuất từ đặc tả AUTOSR4 v6.0 ngày 06/08/2026, 132 yêu cầu. Bản đặc
tả là nguồn sự thật; sơ đồ này phải được cập nhật khi nó đổi.

Ba chỗ trong schema **không** đến từ yêu cầu nào và được đánh dấu tại chỗ: bảng
`iam_login_attempts`, hai cột `allowed_min`/`allowed_max` trong `pol_threshold_values`,
và cột `kill_switches.allows_rollback`. Chúng có vì tôi cho rằng đặc tả thiếu,
không phải vì đặc tả yêu cầu.

Schema hiện tại của repo (`internal/model`) là một tập con nhỏ và **không tương
thích** với thiết kế này — xem [`TESTING.md`](TESTING.md) và phụ lục của
[`REQUIREMENTS.md`](REQUIREMENTS.md) để biết hiện trạng.
