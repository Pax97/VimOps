# Hướng dẫn Mở rộng Giáo trình Tutor (`curriculum/<category>/*.json`)

Thư mục `curriculum/` cho phép biên soạn **bất kỳ lộ trình học lý thuyết + thực hành tương tác trong Neovim nào** (Vim Mastery, Kubernetes CKAD/CKA/CKS, Nginx, Docker, Terraform, Linux/Systemd, SQL, AWS IAM...) với cơ chế **Zero-Code Extensibility**: chỉ cần tạo thư mục con và file JSON, **không phải sửa bất kỳ dòng code Go, Lua hay test nào**.

---

## 1. Kiến trúc Thư mục theo Tab & Đánh số Chặng độc lập

Mỗi thư mục con bên trong `curriculum/` tương ứng **1-1 với một tab Category** trên màn hình Tutor (`Tab` / `Shift+Tab`, `[` / `]`):

```text
curriculum/
├── AUTHORING_GUIDE.md
├── vim/                          # Tab [VIM]  — Chặng 1 → Chặng 6 (1.1 → 6.6)
│   ├── tier1_survival.json
│   └── ...
├── ckad/                         # Tab [CKAD] — Chặng 1 (1.1 → 1.6), có thể thêm tier2_*.json
│   └── tier1_workloads.json
├── cka/                          # Tab [CKA]  — Chặng 1 (1.1 → 1.6)
│   └── tier1_cluster_ops.json
├── cks/                          # Tab [CKS]  — Chặng 1 (1.1 → 1.6)
│   └── tier1_security.json
└── nginx/                        # (Ví dụ mở rộng mới) Tự xuất hiện tab [NGINX]!
    └── tier1_reverse_proxy.json  # Reset lại thành Chặng 1 (1.1 → 1.N) của riêng NGINX
```

### Quy tắc nạp & sắp xếp tự động
1. **Duyệt đệ quy (`fs.WalkDir`):** Tự nạp tất cả `*.json` trong `curriculum/` và mọi thư mục con (bỏ qua file không phải `.json` như `AUTHORING_GUIDE.md`).
2. **Tự nhận diện `category`:** Nếu file nằm tại `curriculum/nginx/tier1_reverse_proxy.json` và bỏ trống trường `"category"`, hệ thống tự gán `category = "nginx"` và tự thêm tab `[NGINX]` vào thanh lọc TUI (thanh lọc hỗ trợ trượt ngang tự động cho 10+ tab trên cả màn hình `80×24`).
3. **Đánh số Chặng reset theo từng tab:** Mỗi lộ trình bắt đầu độc lập từ `"number": 1` (`Tier 1` / `Chặng 1`, bài `1.1`, `1.2`...). Trong chế độ xem `Tất cả` (`All`) và màn hình Thống kê (`Stats`), TUI tự gắn nhãn `[VIM]`, `[CKAD]`, `[CKA]`, `[CKS]`, `[NGINX]` trước mỗi Chặng để không bị nhầm lẫn.
4. **Thứ tự nạp ưu tiên (Hot-Load):**
   - CLI `--curriculum-dir <path>` → `config.vops` (`curriculum_dir`) → thư mục `./curriculum` hiện tại (**thả file mới vào chạy ngay không cần build lại!**) → bản nhúng sẵn `//go:embed curriculum games` (chạy `make build` nếu muốn nhúng vào binary `./vops`).

---

## 2. Cấu trúc đầy đủ một file Chặng (`Tier` → `Lesson` → `Exercise`)

### Cấp 1: Chặng (`Tier` — Root Object)

| Trường | Kiểu | Bắt buộc | Mô tả |
| :--- | :--- | :---: | :--- |
| `id` | `string` | Có | Mã duy nhất trên **toàn bộ** `curriculum/` (vd: `"nginx-tier1-reverse-proxy"`, dùng tiền tố tên track để không bao giờ trùng!) |
| `number` | `int` | Có | Số thứ tự Chặng **trong riêng Category này** (`1, 2, 3...` — reset từ `1` cho mỗi tab) |
| `category` | `string` | Khuyên dùng | Tên nhóm tab (`"vim"`, `"ckad"`, `"cka"`, `"cks"`, `"nginx"`...). Nếu bỏ trống sẽ tự lấy tên thư mục con |
| `level` | `{en, vi}` | Có | Nhãn cấp độ ngắn hiển thị cạnh tên Chặng (vd: `{"en": "CKA", "vi": "CKA"}` hoặc `{"en": "Basic", "vi": "Cơ bản"}`) |
| `title` | `{en, vi}` | Có | Tiêu đề Chặng song ngữ (vd: `"Tier 1: Nginx — Reverse Proxy & TLS"` / `"Chặng 1: Nginx — Reverse Proxy & TLS"`) |
| `description` | `{en, vi}` | Có | Mô tả ngắn nội dung Chặng |
| `help_manual` | `string` | Không | Nguồn tài liệu chính hiển thị cuối dòng Chặng (vd: `":help usr_01.txt"`, `"CKAD • k8s.io"`, `"nginx.org/docs"`) |
| `lessons` | `Lesson[]` | Có | Danh sách bài học trong Chặng (ít nhất 1 bài) |

### Cấp 2: Bài học (`Lesson`)

| Trường | Kiểu | Bắt buộc | Mô tả |
| :--- | :--- | :---: | :--- |
| `id` | `string` | Có | Mã duy nhất trên **toàn bộ** `curriculum/` (khóa lưu tiến độ trong `progress.vops`, vd: `"nginx-t1-01-upstream"`) |
| `order` | `int` | Có | Thứ tự sắp xếp bài trong Chặng (`1, 2, 3...`) |
| `title` | `{en, vi}` | Có | Tiêu đề bài song ngữ, nên bắt đầu bằng `<tier>.<order>` (vd: `"1.1 Upstream & Load Balancing"`) |
| `summary` | `{en, vi}` | Có | Tóm tắt 1 dòng hiện trong khung xem trước ở danh sách Tutor |
| `theory` | `{en, vi}` | Có | Nội dung lý thuyết chi tiết (khái niệm công nghệ + cách kết hợp phím Vim tối ưu), hiện ở màn hình Lý thuyết TUI & Sidebar Neovim (`<Space>t`) |
| `keys` | `KeyItem[]` | Khuyên dùng | Bảng phím tắt Vim trọng tâm (`[{"keys": "f: w C", "desc": {"en": "...", "vi": "..."}}]`) |
| `help_ref` | `string` | Không | Tham chiếu `:help` hoặc tài liệu gốc (vd: `":help :substitute"`, `"nginx.org/r/proxy_pass"`) |
| `vimtutor_ref` | `string` | Không | Nhãn nguồn bổ sung (vd: `"Lesson 1.1"`, `"CKS NetworkPolicy"`) |
| `filetype` | `string` | Có | Syntax highlighting mặc định (`"yaml"`, `"json"`, `"toml"`, `"nginx"`, `"dockerfile"`, `"terraform"`, `"sql"`, `"sh"`, `"go"`, `"text"`...) |
| `discourage_arrows` | `bool` | Không | `true` để rèn thói quen dùng `h/j/k/l` (chấm điểm thao tác Vim song song với bài DevOps) |
| `skill_tags` | `string[]` | Không | Thẻ kỹ năng phân loại (vd: `["nginx", "tls", "visual-block"]`) |
| `exercises` | `Exercise[]` | Có | Danh sách bài tập thực hành tăng dần (**tối thiểu 1 bài**, khuyến nghị 3 bài/lesson) |

### Cấp 3: Bài tập thực hành (`Exercise`)

| Trường | Kiểu | Bắt buộc | Mô tả |
| :--- | :--- | :---: | :--- |
| `title` | `{en, vi}` | Khuyên dùng | Tiêu đề ngắn của bước thực hành (hiển thị trên lộ trình Sidebar `1/3`, `2/3`, `3/3`) |
| `objective` | `{en, vi}` | Có | Yêu cầu đề bài cụ thể hiển thị ở dòng 2 HUD |
| `hint` | `{en, vi}` | Có | Gợi ý chi tiết khi người học nhấn `<Space>h` |
| `tip_keys` | `string` | Không | Tổ hợp phím gợi ý nhanh riêng cho bài tập này |
| `recommended_keys` | `KeyItem[]` | Không | Bộ phím Vim riêng cho bài tập này (nếu có sẽ ưu tiên hiện trên đỉnh Sidebar thay cho `lesson.keys`) |
| `theory` | `{en, vi}` | Không | Lý thuyết bổ sung riêng cho bài tập này (nếu bỏ trống sẽ dùng `lesson.theory`) |
| `help_ref` | `string` | Không | Tài liệu tham khảo riêng cho bài tập này |
| `filetype` | `string` | Không | Ghi đè syntax highlighting cho riêng bài tập này |
| `highlight_row` | `int` | Không | Dòng mục tiêu (1-based) cần sửa |
| `initial_lines` | `string[]` | Có | Nội dung buffer ban đầu (không được rỗng và **không được pass sẵn** điều kiện chấm!) |
| `initial_cursor` | `{row, col}` | Có | Vị trí con trỏ xuất phát (`row` từ **1**, `col` từ **0**) |
| `extra_buffers` | `ExtraBuffer[]` | Không | File phụ nạp sẵn cho bài `:bufdo` / `:vimgrep` + `:cdo` |
| `validation` | `ValidationSpec` | Có | Quy tắc chấm tự động (**đủ cả 11 kiểu**, chi tiết bên dưới) |
| `par_keys` | `int` | Có | Ngân sách phím Vim chuẩn để đạt Huy chương Vàng (`> 0`) |

---

## 3. Chọn Bộ Chấm Phù Hợp Cho Khóa Học Mới (Zero-Code!)

| Loại khóa học / bài tập | `validation.type` | `validation.format` | Ghi chú thực tế |
| :--- | :---: | :---: | :--- |
| **Kubernetes (CKAD / CKA / CKS)** | `config_semantic` | `"k8s_yaml"` | Hỗ trợ multi-doc `---`, `doc_match`, 12 toán tử, kèm `external_check: "k8s_dry_run_server"` |
| **Docker Compose, GitHub Actions, Ansible, Helm, Prometheus** | `config_semantic` | `"yaml"` | Parse YAML chuẩn + truy vấn `path` + không ép thứ tự dòng |
| **AWS IAM Policy, Docker `daemon.json`, `tsconfig.json`, OpenAPI** | `config_semantic` | `"json"` | Kiểm tra cú pháp JSON nghiêm ngặt + báo dòng lỗi + truy vấn `path` |
| **containerd `config.toml`, Traefik, `pyproject.toml`, `Cargo.toml`** | `config_semantic` | `"toml"` | Kiểm tra cú pháp TOML nghiêm ngặt + truy vấn `path` |
| **Nginx (`nginx.conf`), Dockerfile, Terraform HCL, Systemd `.service`, SQL, Bash** | `config_semantic` | `"text_pattern"` | Kiểm tra `content` / `lines` bằng `regex`, `not_regex`, `contains`, `not_contains`, `len_gte` kèm bảng `✓`/`✗` sống trên Sidebar |
| **Kỹ năng Vim thuần (di chuyển, text objects, marks, registers, splits, quickfix)** | `text`, `checklist`, `cursor`, `cursor_sequence`, `text_and_cursor`, `write`, `register`, `mark`, `splits`, `multi_buffer` | *(bỏ qua)* | Xem chi tiết cú pháp tại [games/AUTHORING_GUIDE.md](../games/AUTHORING_GUIDE.md) |

*(Nguyên tắc bảo mật: `external_check` chỉ chấp nhận allowlist cứng `""`, `"k8s_dry_run_client"`, `"k8s_dry_run_server"`, `"kubeconform"` — tuyệt đối không nhúng lệnh shell hay thông tin SSH vào file JSON; người học tự cấu hình SSH/CLI trong `config.vops`.)*

---

## 4. Mẫu Khởi Tạo Nhanh (Copy-Paste để tạo khóa học mới trong 5 phút)

### Mẫu A: Tạo lộ trình **Nginx** mới (`curriculum/nginx/tier1_reverse_proxy.json`)
```json
{
  "id": "nginx-tier1-reverse-proxy",
  "number": 1,
  "category": "nginx",
  "level": { "en": "Nginx", "vi": "Nginx" },
  "title": {
    "en": "Tier 1: Nginx — Reverse Proxy, TLS & Hardening",
    "vi": "Chặng 1: Nginx — Reverse Proxy, TLS & Bảo mật"
  },
  "description": {
    "en": "Hands-on Nginx server blocks, upstream pools, TLS 1.2/1.3 hardening paired with fast Vim edits.",
    "vi": "Thực hành cấu hình Nginx server block, upstream và bảo mật TLS 1.2/1.3 kết hợp thao tác Vim nhanh."
  },
  "help_manual": "nginx.org/docs",
  "lessons": [
    {
      "id": "nginx-t1-01-tls-hardening",
      "order": 1,
      "title": {
        "en": "1.1 HTTPS Termination & TLS Hardening",
        "vi": "1.1 Cấu hình HTTPS & Gia cố TLS"
      },
      "summary": {
        "en": "Disable legacy TLS 1.0/1.1, hide server_tokens, and proxy /api to backend_pool.",
        "vi": "Tắt TLS 1.0/1.1 cũ, ẩn server_tokens và chuyển tiếp /api tới backend_pool."
      },
      "theory": {
        "en": "Nginx Security Essentials:\n  • Always restrict ssl_protocols to TLSv1.2 TLSv1.3.\n  • Set server_tokens off; to avoid leaking Nginx version numbers.\n\nVim Pairing:\n  • Use f; or cw / C to edit directives cleanly before the trailing semicolon.",
        "vi": "Cốt lõi bảo mật Nginx:\n  • Luôn giới hạn ssl_protocols ở TLSv1.2 TLSv1.3.\n  • Đặt server_tokens off; để không lộ phiên bản Nginx.\n\nKết hợp Vim:\n  • Dùng f; hoặc cw / C để sửa nhanh giá trị trước dấu chấm phẩy."
      },
      "keys": [
        { "keys": "dt;", "desc": { "en": "Delete up to semicolon", "vi": "Xóa tới trước dấu ';'" } },
        { "keys": "cw", "desc": { "en": "Change directive token", "vi": "Đổi nhanh tham số" } },
        { "keys": "<Space>c", "desc": { "en": "Check config assertions (free)", "vi": "Kiểm tra tiêu chí (không tính Par)" } }
      ],
      "help_ref": "nginx.org/r/ssl_protocols",
      "filetype": "nginx",
      "discourage_arrows": true,
      "skill_tags": ["nginx", "tls", "hardening"],
      "exercises": [
        {
          "title": { "en": "Harden TLS Protocols & Hide Version", "vi": "Gia cố TLS & Ẩn Phiên bản" },
          "objective": {
            "en": "Update ssl_protocols to 'TLSv1.2 TLSv1.3;' and set 'server_tokens off;'.",
            "vi": "Cập nhật ssl_protocols thành 'TLSv1.2 TLSv1.3;' và đặt 'server_tokens off;'."
          },
          "hint": {
            "en": "Delete TLSv1 TLSv1.1 with 2dw, then change server_tokens on -> off with cw.",
            "vi": "Xóa TLSv1 TLSv1.1 bằng 2dw, rồi đổi server_tokens on -> off bằng cw."
          },
          "initial_lines": [
            "server {",
            "    listen 443 ssl http2;",
            "    server_name api.example.com;",
            "    ssl_protocols TLSv1 TLSv1.1 TLSv1.2 TLSv1.3;",
            "    server_tokens on;",
            "}"
          ],
          "initial_cursor": { "row": 4, "col": 0 },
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
                "label": { "en": "Allows TLSv1.2 and TLSv1.3", "vi": "Chỉ bật TLSv1.2 và TLSv1.3" },
                "path": "content",
                "op": "regex",
                "value": "ssl_protocols\\s+TLSv1\\.2\\s+TLSv1\\.3;"
              },
              {
                "label": { "en": "Disables TLSv1 / TLSv1.1", "vi": "Đã loại bỏ TLSv1 / TLSv1.1" },
                "path": "content",
                "op": "not_regex",
                "value": "TLSv1(\\.1)?\\b"
              },
              {
                "label": { "en": "server_tokens is off", "vi": "server_tokens đã đặt off" },
                "path": "lines",
                "op": "contains",
                "value": "server_tokens off;"
              }
            ]
          },
          "par_keys": 24
        }
      ]
    }
  ]
}
```

### Mẫu B: Mở rộng thêm Chặng 2 cho CKA / CKAD / CKS
Chỉ cần tạo `curriculum/cka/tier2_etcd_backup_upgrade.json` với `"id": "cka-tier2-..."`, `"number": 2`, `"category": "cka"` và các bài học `2.1`, `2.2`... VimOps tự xếp Chặng 2 ngay dưới Chặng 1 trong tab `[CKA]`!

---

## 5. Checklist Chất lượng & Kiểm chứng Tự động

Trước khi hoàn tất hoặc commit một file giáo trình mới:
1. **ID không trùng lặp:** Luôn đặt tiền tố theo track cho `tier.id` và `lesson.id` (vd: `nginx-tier1-...`, `nginx-t1-01-...`).
2. **Đủ song ngữ VI/EN:** Điền cả `en` và `vi` cho mọi `title`, `summary`, `theory`, `objective`, `hint`, `recommended_keys[].desc` và `assertions[].label`.
3. **Chấm điểm kép công bằng:** Luôn đặt `par_keys > 0` thực tế (có cộng biên an toàn cho người gõ chuẩn) và đưa phím tắt gợi ý vào `keys` / `recommended_keys`.
4. **Chạy bộ kiểm chứng tự động (không bao giờ phải sửa test Go):**
   ```bash
   # 1. Preflight linter kiểm tra trùng tier/lesson ID, song ngữ, tọa độ, 11 validator & 5 format config_semantic
   python3 .agents/skills/author-curriculum-track/scripts/validate_curriculum.py --strict curriculum/

   # 2. Bộ kiểm chứng tự động của Go (chạy validator thật chứng minh initial_lines FAIL và expected_lines PASS 100%)
   go test -v -run TestCurriculumIntegrity ./tests

   # 3. (Tùy chọn) Kiểm tra bố cục TUI không tràn dòng ở 80x24..150x40 cho cả VI & EN
   go test -v -run TestLayoutFitsTerminalHeight ./internal/ui
   ```
5. **Chạy thử ngay (Hot-load) hoặc nhúng vào binary:**
   - Chạy `./vops` tại thư mục repo để thử ngay bài mới từ `./curriculum/<category>/` mà **không cần build lại**.
   - Chạy `make build` nếu muốn nhúng cố định giáo trình mới vào binary `./vops`.
