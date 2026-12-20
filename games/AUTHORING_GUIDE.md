# Hướng dẫn tạo Game Rush & Đề Thi Thực Chiến (`games/<category>/*.json`)

Thư mục `games/` hỗ trợ tạo **cả Game luyện phản xạ liên tục (Endless Rush) lẫn Đề thi đánh giá / thi thử chứng chỉ (Timed / Untimed Mock Exam)** cho **mọi kỹ năng Vim và cấu hình DevOps** (Kubernetes CKAD/CKA/CKS, Nginx, Dockerfile, Terraform HCL, AWS IAM JSON, TOML, SQL, Go/TS/Python...) mà **hoàn toàn không cần sửa 1 dòng code Go hay Lua nào**.

---

## 1. Kiến trúc Mở rộng Zero-Code & Cách VimOps nạp đề

### Tổ chức theo thư mục Category (khớp 1-1 với tab trên TUI)
```text
games/
├── AUTHORING_GUIDE.md
├── vim/                        # Tab [VIM]  — luyện phản xạ Vim trên YAML/JSON/Code
├── ckad/                       # Tab [CKAD] — đề thi thử CKAD
├── cka/                        # Tab [CKA]  — đề thi thử CKA
├── cks/                        # Tab [CKS]  — đề thi thử bảo mật CKS
└── nginx/                      # (Ví dụ mở rộng) Tự xuất hiện tab [NGINX] không cần sửa code!
    └── nginx_reverse_proxy_exam.json
```

- **Tự nhận diện Category:** Bộ nạp (`fs.WalkDir`) duyệt đệ quy tất cả `*.json` trong `games/` (vẫn hỗ trợ file nằm phẳng `games/*.json`). Nếu file JSON nằm trong `games/<category>/<pack>.json` và bỏ trống trường `"category"`, VimOps tự lấy tên thư mục con làm `category` và **tự động tạo tab mới trên thanh lọc (`Tab` / `Shift+Tab`)** (hỗ trợ trượt ngang mượt kể cả khi có 10+ tab trên terminal `80×24`).
- **Thứ tự ưu tiên nạp đề:**
  1. Cờ CLI: `./vops --games-dir /duong/dan/games`
  2. File cấu hình `config.vops`: `games_dir = "/duong/dan/games"`
  3. Thư mục `./games` ngay tại thư mục gốc đang chạy (**hot-load ngay lập tức**, thả file mới vào là chơi được không cần build lại!)
  4. Fallback về bộ đề nhúng sẵn trong binary (`//go:embed curriculum games ...` — chạy `make build` nếu muốn đóng gói cố định vào `./vops`).

---

## 2. Ba chế độ chơi & thi trong cùng 1 định dạng JSON

Chỉ cần kết hợp 3 trường cấp Pack (`duration_sec`, `shuffle`, `stop_on_complete`):

| Chế độ | `duration_sec` | `shuffle` | `stop_on_complete` | Hành vi |
| :--- | :---: | :---: | :---: | :--- |
| **Endless Rush (Arcade)** | `60` (hoặc `90`) | `true` *(mặc định)* | `false` *(mặc định)* | Xáo trộn vòng lặp liên tục đến khi hết giờ, tối đa hóa Score & Combo `x5 🔥` |
| **Timed Exam (Thi tính giờ)** | `180` / `300` | `false` *(mặc định khi `stop_on_complete: true`)* | `true` | Làm lần lượt `1/N → N/N`, tự kết thúc ngay khi xong câu cuối hoặc hết giờ |
| **Untimed Exam (Thi tự do)** | `0` | `false` | `true` | Không giới hạn thời gian (đếm giờ xuôi), tự kết thúc khi hoàn thành đủ `N/N` |

*(Người chơi có thể ghi đè tạm thời Độ khó, Thời lượng, Chế độ, Thứ tự và Gợi ý ngay trong Phòng chờ Pre-Game Lobby; khi thoát ra mọi tùy chọn tự trở về mặc định trong file JSON.)*

---

## 3. Cấu trúc đầy đủ một file Pack (`games/<category>/<ten_goi>.json`)

### Các trường cấp Pack (Root Object)

| Trường | Kiểu | Bắt buộc | Mô tả |
| :--- | :--- | :---: | :--- |
| `id` | `string` | Có | Mã định danh duy nhất trên toàn bộ `games/` (dùng lưu kỷ lục vào `progress.vops`) |
| `order` | `int` | Có | Thứ tự hiển thị trong menu (`0, 1, 2...`; trùng `order` sẽ xếp theo `id`) |
| `category` | `string` | Khuyên dùng | Tên nhóm tab (`"vim"`, `"ckad"`, `"cka"`, `"cks"`, `"nginx"`, `"docker"`...). Bỏ trống sẽ tự lấy tên thư mục con |
| `difficulty` | `string` | Có | Cấp độ mặc định: `"beginner"`, `"intermediate"`, `"advanced"` hoặc `"master"` |
| `title` | `{en, vi}` | Có | Tên gói song ngữ |
| `description` | `{en, vi}` | Có | Mô tả ngắn song ngữ |
| `duration_sec` | `int` | Không | Thời lượng (giây). Bỏ qua = `60`; đặt `0` = không giới hạn thời gian |
| `shuffle` | `bool` | Không | Xáo trộn thứ tự câu. Mặc định `true` cho Rush, `false` cho Exam |
| `stop_on_complete` | `bool` | Không | `true` = kết thúc sau khi qua hết 1 lượt `N` câu (chế độ Exam) |
| `filetype` | `string` | Có | Syntax highlighting mặc định của Neovim (`"yaml"`, `"json"`, `"toml"`, `"nginx"`, `"dockerfile"`, `"terraform"`, `"sql"`, `"go"`, `"python"`, `"sh"`...) |
| `help_ref` | `string` | Không | Tài liệu `:help` hoặc nguồn tham chiếu mặc định |
| `discourage_arrows` | `bool` | Không | `true` để cảnh báo luyện thói quen bỏ phím mũi tên |
| `recommended_keys` | `KeyItem[]` | Không | Bộ phím chung hiển thị trên Sidebar phải (`<Space>t`) khi câu không khai báo riêng |
| `tasks` | `RushTask[]` | Có | Danh sách câu hỏi/nhiệm vụ (khuyên chia đều 4 cấp độ `beginner` → `master`) |

### Các trường của mỗi câu (`RushTask`)

| Trường | Kiểu | Bắt buộc | Mô tả |
| :--- | :--- | :---: | :--- |
| `id` | `string` | Có | Mã duy nhất của câu trong pack (hiển thị kèm `[#<id>]` trên HUD và statusline) |
| `title` | `{en, vi}` | Khuyên dùng | Tiêu đề ngắn **không lộ phím tắt Vim** hiển thị ở dòng 1 HUD & lộ trình Exam |
| `difficulty` | `string` | Khuyên dùng | Cấp độ riêng (`"beginner"`, `"intermediate"`, `"advanced"`, `"master"`). Bỏ qua sẽ kế thừa của Pack |
| `tags` | `string[]` | Không | Nhãn kỹ năng tùy chọn (vd: `["cks", "networkpolicy", "and-vs-or"]`) |
| `prompt` | `{en, vi}` | Có | Yêu cầu đề bài 1 dòng hiển thị ở dòng 2 HUD (**không lộ phím tắt Vim**) |
| `tip_keys` | `string` | Không | Tổ hợp phím nhanh hiện ở cờ cuối dòng `highlight_row` (chỉ hiện khi Hint đang BẬT) |
| `recommended_keys` | `KeyItem[]` | Khuyên dùng | Bộ phím Vim riêng của câu này (3–4 phím) hiển thị động trên đỉnh Sidebar phải (`<Space>t`) |
| `theory` | `{en, vi}` | Khuyên dùng | Lý thuyết ngắn riêng của câu (kết hợp kiến thức DevOps/K8s + mẹo Vim) hiển thị động trên Sidebar |
| `help_ref` | `string` | Không | Tài liệu `:help` / tham khảo riêng của câu này |
| `hint` | `{en, vi}` | Có | Gợi ý chi tiết khi bấm `<Space>h` |
| `filetype` | `string` | Không | Ghi đè syntax highlighting riêng cho câu này |
| `highlight_row` | `int` | Không | Dòng (tính từ **1**) gắn cờ sáng `◄ Phím nhanh (...)` (bỏ qua với `cursor`/`cursor_sequence`) |
| `initial_lines` | `string[]` | Có | Nội dung buffer ban đầu |
| `initial_cursor` | `{row, col}` | Có | Vị trí con trỏ xuất phát (`row` từ **1**, `col` từ **0**) |
| `extra_buffers` | `ExtraBuffer[]` | Không | Nạp sẵn các file phụ cho `:r file`, `:bufdo`, `:vimgrep` + `:cdo` |
| `validation` | `ValidationSpec` | Có | Quy tắc chấm tự động (**11 kiểu**, gồm cả `config_semantic` 5 format đa-domain) |
| `par_keys` | `int` | Có | Số phím chuẩn Vim để đạt thưởng **PERFECT (`+150 × Combo`)** (`> 0`) |

---

## 4. Toàn bộ 11 kiểu Chấm điểm (`validation.type`)

### 1–10. Nhóm bộ chấm Vim & Văn bản kinh điển
1. **`"text"`** — So khớp nội dung từng dòng (`expected_lines`, hỗ trợ `valid_json: true`, `require_normal: true`).
2. **`"checklist"`** — Kiểm tra nhiều điều kiện chuỗi linh hoạt (`checklist[].must_contain`, `must_not_contain`, `must_contain_line`, hỗ trợ `valid_json: true`).
3. **`"cursor"`** — Kiểm tra nhảy tới 1 tọa độ (`expected_cursor: {row, col}`).
4. **`"cursor_sequence"`** — Kiểm tra chuỗi mốc di chuyển (`target_positions: [{row, col}, ...]`, không trỏ vào dấu cách `' '`).
5. **`"text_and_cursor"`** — Vừa khớp `expected_lines` vừa khớp `expected_cursor`.
6. **`"write"`** — Yêu cầu lưu file thật (`:w`) + khớp `expected_lines`.
7. **`"register"`** — Kiểm tra thanh ghi (`register_name`, `expected_reg_text`) + `expected_lines`.
8. **`"mark"`** — Kiểm tra đặt & quay về Mark (`mark_name`, `expected_mark_row`, `expected_cursor` với `col: -1` cho `'a` hoặc `col >= 0` cho `` `a ``).
9. **`"splits"`** — Kiểm tra chia cửa sổ thực hành (`min_windows >= 2`, không tính HUD/Sidebar).
10. **`"multi_buffer"`** — Kiểm tra sửa đa file kết hợp `extra_buffers` (`:bn`, `:bufdo`, `:vimgrep` + `:cdo`).

---

### 11. `"config_semantic"` — Kiểm tra Ngữ nghĩa Config 2 Tầng (Đa-Domain, Zero-Code!)

Bộ chấm mạnh nhất dành cho các bài viết/sửa cấu hình DevOps (Kubernetes, Nginx, Docker, Terraform, AWS IAM, TOML, Systemd...):
- **Không ép cứng thứ tự dòng hay comment** — người chơi viết đúng cú pháp và thỏa toàn bộ `assertions` sẽ PASS, đồng thời **vẫn chấm điểm thao tác Vim (`par_keys`, Combo, PERFECT, Huy chương)**!
- **Hiển thị chẩn đoán trực tiếp (`✓`/`✗`)** trong Sidebar phải và gắn cảnh báo ngay tại dòng lỗi cú pháp.
- **Kích hoạt Tầng 2 (External CLI / SSH Dry-run):** nhấn `<Space>c` (không cộng vào Par Vim) hoặc `:w`.

#### 5 Format tích hợp sẵn (không cần viết code Go/Lua!)

| `validation.format` | Phạm vi ứng dụng thực tế | Cách kiểm tra cú pháp & `path` |
| :--- | :--- | :--- |
| **`"k8s_yaml"`** *(mặc định)* | Kubernetes (CKAD/CKA/CKS), multi-doc `---` | Parse YAML đa tài liệu (`gopkg.in/yaml.v3`), chọn resource bằng `doc_match`, truy vấn `path` |
| **`"yaml"`** | Docker Compose, GitHub Actions, GitLab CI, Ansible, Helm `values.yaml`, Prometheus | Parse YAML đơn/đa tài liệu + truy vấn `path` |
| **`"json"`** | AWS IAM Policy, Docker `daemon.json`, `package.json`, `tsconfig.json`, Grafana | Kiểm tra cú pháp JSON nghiêm ngặt + báo dòng lỗi + truy vấn `path` |
| **`"toml"`** | `containerd/config.toml`, `traefik.toml`, `pyproject.toml`, `Cargo.toml`, `config.vops` | Kiểm tra cú pháp TOML nghiêm ngặt + truy vấn `path` |
| **`"text_pattern"`** | **Nginx (`nginx.conf`), Dockerfile, Terraform HCL, Systemd `.service`, HAProxy, SQL, Bash** | Kiểm tra `path: "content"` (toàn văn bản) hoặc `path: "lines"` (từng dòng đã trim) với `regex`, `not_regex`, `contains`, `not_contains`, `equals`, `not_equals`, `len_gte`, `len_eq` |

#### Cú pháp `path` (cho `k8s_yaml`, `yaml`, `json`, `toml`)
- Khóa lồng nhau: `spec.replicas`, `metadata.name`
- Khóa chứa dấu `.` hoặc `/` (rất hay gặp ở K8s labels/annotations & ResourceQuota): `metadata.labels['pod-security.kubernetes.io/enforce']`, `spec.hard['requests.cpu']`
- Chỉ mục mảng: `rules[0].verbs`, `spec.containers[0].ports[0].containerPort`
- Wildcard toàn bộ phần tử: `spec.containers[*].image`
- Lọc phần tử mảng theo thuộc tính: `spec.containers[name=app].securityContext.runAsNonRoot`, `rules[resources=secrets].verbs`

#### Đủ 12 toán tử `op` hỗ trợ
- `exists` / `not_exists`: kiểm tra trường có mặt hoặc bị cấm xuất hiện (vd: cấm `hostNetwork`, `hostPath`)
- `equals` / `not_equals`: so sánh chính xác (hỗ trợ số, boolean, chuỗi, mảng, object)
- `contains` / `not_contains`: kiểm tra chuỗi con, phần tử trong mảng, key trong map, hoặc **superset object trong mảng** (vd: kiểm tra `ports` chứa `{"protocol": "TCP", "port": 53}`)
- `regex` / `not_regex`: khớp / cấm khớp biểu thức chính quy chuẩn RE2 (vd: ghim digest `@sha256:[a-f0-9]{64}`, cấm `TLSv1\.[01]\b`)
- `gte` / `lte`: so sánh số học **kèm tự đổi đơn vị Kubernetes** (`250m`, `256Mi`, `1Gi`, `512Ki`)
- `len_gte` / `len_eq`: kiểm tra độ dài mảng/map (vd: `spec.podSelector` có `len_eq: 0` để chứng minh `{}` default-deny, hoặc `spec.ingress[0].from` có `len_eq: 1` cho bẫy AND vs OR!)

#### Ví dụ 1: Kubernetes Multi-Doc YAML (`k8s_yaml`)
```json
"validation": {
  "type": "config_semantic",
  "format": "k8s_yaml",
  "require_normal": true,
  "external_check": "k8s_dry_run_server",
  "expected_lines": ["..."],
  "assertions": [
    {
      "label": { "en": "Replicas is 3", "vi": "Replicas bằng 3" },
      "doc_match": { "kind": "Deployment", "name": "api-gw" },
      "path": "spec.replicas",
      "op": "equals",
      "value": 3
    },
    {
      "label": { "en": "Drops ALL capabilities", "vi": "Bỏ toàn bộ capabilities (ALL)" },
      "doc_match": { "kind": "Deployment" },
      "path": "spec.template.spec.containers[name=api].securityContext.capabilities.drop",
      "op": "contains",
      "value": "ALL"
    }
  ]
}
```

#### Ví dụ 2: Nginx Reverse Proxy (`text_pattern` — zero-code!)
```json
"filetype": "nginx",
"validation": {
  "type": "config_semantic",
  "format": "text_pattern",
  "require_normal": true,
  "expected_lines": [
    "server {",
    "    listen 443 ssl http2;",
    "    server_name api.example.com;",
    "    ssl_protocols TLSv1.2 TLSv1.3;",
    "    server_tokens off;",
    "}"
  ],
  "assertions": [
    {
      "label": { "en": "Enables HTTPS on 443", "vi": "Bật HTTPS cổng 443" },
      "path": "content",
      "op": "regex",
      "value": "listen\\s+443\\s+ssl"
    },
    {
      "label": { "en": "Disables legacy TLS 1.0/1.1", "vi": "Tắt giao thức cũ TLS 1.0/1.1" },
      "path": "content",
      "op": "not_regex",
      "value": "TLSv1\\.[01]\\b"
    },
    {
      "label": { "en": "Hides Nginx version header", "vi": "Ẩn phiên bản Nginx (server_tokens off)" },
      "path": "lines",
      "op": "contains",
      "value": "server_tokens off;"
    }
  ]
}
```

#### Quy tắc Bảo mật cho `external_check`
- Trường `external_check` trong JSON **CHỈ chấp nhận** các mã trong allowlist an toàn: `""` (chỉ offline), `"k8s_dry_run_client"`, `"k8s_dry_run_server"`, `"kubeconform"`.
- **Tuyệt đối không** viết lệnh shell hay thông tin SSH trong file JSON; kết nối `kubectl` / `kubeconform` / SSH Exec / SSH Tunnel chỉ cấu hình tại `[validators.k8s]` trong `config.vops` của máy người dùng.
- **Luôn điền `expected_lines`:** vừa phục vụ phím xem đáp án tham khảo (`<Space>d`), vừa để bộ test Go tự chứng minh `expected_lines` đạt 100% `assertions` còn `initial_lines` chưa đạt!

---

## 5. Công thức Tính điểm, Combo & Huy chương

- **Điểm mỗi câu:** `+100 × Combo` (hoặc **`+150 × Combo` PERFECT!** nếu số phím Vim `<= par_keys`). Các phím trợ giúp `<Space>c`, `<Space>h`, `<Space>d`, `<Space>t` đều được hoàn lại phím để không ảnh hưởng Par.
- **Combo:** tăng liên tiếp `x1 → x2 → x3 → x4 → x5 🔥`; bấm `<Space>s` (Skip) đặt lại về `x1`.
- **Huy chương:**
  - *Endless Rush (`stop_on_complete: false`):* **★ GOLD** (`Score >= 1500` hoặc `Cleared >= 8`), **◆ SILVER** (`Score >= 700` hoặc `Cleared >= 4`), **● BRONZE** (`Cleared >= 1`).
  - *Exam (`stop_on_complete: true`):* **★ GOLD** (`100%` câu và `0` skip), **◆ SILVER** (`>= 70%` số câu), **● BRONZE** (`>= 1` câu).

---

## 6. Kiểm tra tự động đề mới tạo (Zero Go Test Edits!)

Thêm, sửa hoặc xóa bất kỳ file nào trong `games/<category>/*.json` **không bao giờ cần sửa code test Go**. Chỉ cần chạy 2 lệnh:

```bash
# 1. Preflight linter kiểm tra schema, tọa độ, spoiler, song ngữ (hỗ trợ duyệt đệ quy)
python3 .agents/skills/author-rush-pack/scripts/validate_pack.py --strict games/

# 2. Bộ kiểm chứng tự động của Go (tự chạy validator chứng minh initial_lines FAIL & expected_lines PASS 100%)
go test -v -run TestRushPacksIntegrity ./tests
```

Tham khảo trực tiếp các file mẫu có sẵn:
- `games/vim/yaml_devops_rush.json` — Endless Rush 60s (36 câu YAML, 4 cấp độ, đa dạng bộ chấm Vim)
- `games/cka/cka_mock_exam.json` (36 câu chuẩn CNCF 2025/2026, 1200s), `games/ckad/ckad_mock_exam.json`, `games/cks/cks_security_exam.json` — Đề thi thử (`stop_on_complete: true`) dùng `config_semantic` kết hợp chấm điểm thao tác Vim!
