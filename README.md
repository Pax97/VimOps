# VimOps (`vops`) — Learn & Master Vim & DevOps Config Authoring (VI / EN)

Ứng dụng Terminal (TUI) song ngữ **Tiếng Việt / English** giúp học **Vim từ Cơ bản đến Master** và **thực chiến viết/sửa cấu hình DevOps** (ưu tiên chuyên sâu cho **Kubernetes CKAD / CKA / CKS**, kiến trúc mở rộng sẵn cho Nginx, Docker, Terraform...) trực tiếp bên trong **Neovim thật**.

---

## Điểm nổi bật & Kiến trúc

VimOps kết hợp 3 thành phần gọn, không cần daemon nền:

1. **Giao diện TUI bằng Go (`Bubble Tea` + `Lipgloss`):**
   - Thanh lọc **Category động (`Tab` / `Shift+Tab`, `[` / `]`)** trên cả Tutor và Rush/Exams (`All · VIM · CKAD · CKA · CKS`) — tự nhận diện thêm tab mới khi bạn tạo thư mục con mới trong `curriculum/` hoặc `games/`.
   - Đọc lý thuyết song ngữ **VI ⇄ EN** tức thì bằng phím `L`.
   - Phòng chờ (**Pre-Game Lobby**) cấu hình tạm thời cho từng phiên chơi (Độ khó, Thời lượng, Chế độ Rush/Exam, Thứ tự, Gợi ý — tự đặt lại về mặc định khi thoát).
   - Màn hình Thống kê **3 tab** (Tổng quan tiến độ từng lộ trình / Phân tích hiệu suất Rush / Lịch sử chơi lưu tại `progress.vops`).
2. **100% Neovim thật (`nvim --clean -i NONE -u init.lua`):**
   - Chạy Neovim gốc không giả lập — mọi tổ hợp `Ctrl-r`, `Ctrl-w`, `Ctrl-v`, Macros `qa/@a`, Named Registers `"a`, `:global`, `:sort`, `:bufdo`, Quickfix `:cdo` hoạt động chuẩn 100%.
   - **Chấm điểm kép (Đúng cấu hình DevOps + Chuẩn thao tác Vim):** Mọi bài Kubernetes vẫn chấm song song độ chính xác ngữ nghĩa YAML/K8s và độ gọn thao tác Vim (`par_keys`, Combo `x1..x5`, thưởng `PERFECT +150 × Combo`, Huy chương Vàng/Bạc/Đồng, cảnh báo phím mũi tên).
   - **Sidebar động (`<Space>t`):** Hiển thị song song **Bộ phím Vim trọng tâm**, **Kết quả kiểm tra cấu hình (`✓`/`✗`)** và **Lý thuyết K8s/Vim** ngay bên phải mà không che vùng soạn thảo.
3. **Bộ kiểm tra Ngữ nghĩa Config 2 tầng (`internal/validator/` + `vops validate`):**
   - **Tầng 1 (Offline Built-in — 5 format tích hợp sẵn):**
     - `k8s_yaml` / `yaml` (`gopkg.in/yaml.v3` multi-doc `---` + path query), `json` (strict JSON), `toml` (strict TOML), và `text_pattern` (`regex`/`not_regex`/`contains`/`lines` cho **Nginx, Dockerfile, Terraform HCL, Systemd, SQL, Bash** — mở rộng zero-code không cần sửa Go/Lua!), kèm 12 toán tử (`exists`, `not_exists`, `equals`, `not_equals`, `contains`, `not_contains`, `regex`, `not_regex`, `gte`, `lte`, `len_gte`, `len_eq`).
   - **Tầng 2 (External CLI & SSH Dry-run chỉ-đọc):** Kích hoạt bằng `<Space>c` (không tính vào Par Vim) hoặc `:w`. Hỗ trợ `kubectl --dry-run=client/server`, `kubeconform` ở máy local hoặc trên server lab từ xa qua **SSH Exec** / **SSH Tunnel (`ssh -N -L`)** cấu hình trong `config.vops` (chỉ chạy lệnh thuộc allowlist an toàn, không bao giờ apply thay đổi trạng thái server).
   - **Mở rộng đa-domain:** Registry pluggable (`FormatValidator` + `ExternalChecker`) cho phép cắm thêm parser AST chuyên sâu cho bất kỳ công cụ nào ở phía Go mà không cần sửa lõi Neovim Lua hay TUI.

---

## Học liệu & Bộ đề có sẵn trong Repo

Toàn bộ học liệu được tổ chức theo thư mục từng Category khớp 1-1 với tab trên TUI, và **số Chặng (`Tier 1`, `1.1..1.6`) được đánh số độc lập cho từng tab**:

### 1. Giáo trình Tutor (`curriculum/<category>/*.json` — 56 bài học × 3 = 168 bài thực hành)

| Thư mục | Tab TUI | Nội dung | Quy mô |
| :--- | :---: | :--- | :--- |
| `curriculum/vim/` | **VIM** | Chặng 1–6: Survival, Motions, Grammar/Text Objects, Intermediate, Advanced, Master (`vimtutor` + `:help`) | 6 Chặng • 38 bài • 114 thực hành |
| `curriculum/ckad/` | **CKAD** | Chặng 1 (`1.1–1.6`): Deployment/Resources, Multi-Container/Sidecar/InitContainer, ConfigMap/Secret, Probes/preStop, Job/CronJob/RollingUpdate, Service/Ingress | 1 Chặng • 6 bài • 18 thực hành |
| `curriculum/cka/` | **CKA** | Chặng 1 (`1.1–1.6`): Scheduling/Affinity/Tolerations, PV/PVC/StorageClass, DaemonSet/StatefulSet/HPA/PDB, Headless/ExternalName/TLS, Quota/LimitRange/PriorityClass, Troubleshooting | 1 Chặng • 6 bài • 18 thực hành |
| `curriculum/cks/` | **CKS** | Chặng 1 (`1.1–1.6`): Pod Security Standards & SecurityContext, RBAC Least-Privilege & ServiceAccount, NetworkPolicy Default-Deny/DNS/Metadata, Bẫy AND vs OR, Host Hardening/Digest, Audit Policy/Gatekeeper/mTLS | 1 Chặng • 6 bài • 18 thực hành |

### 2. Rush & Đề thi thử (`games/<category>/*.json` — 5 gói đề • 120 câu hỏi)

| File | Tab TUI | Chế độ mặc định | Quy mô & Bộ chấm |
| :--- | :---: | :---: | :--- |
| `games/vim/yaml_devops_rush.json` | **VIM** | Endless Rush `60s` | 36 câu K8s YAML (4 cấp độ: Cơ bản → Master) |
| `games/vim/yaml_devops_rush_v2.json` | **VIM** | Endless Rush `60s` | 36 câu K8s YAML v2 (4 cấp độ: Cơ bản → Master) |
| `games/ckad/ckad_mock_exam.json` | **CKAD** | Timed Exam `300s` | 16 câu (4×4 cấp độ) — `config_semantic` + Vim Par |
| `games/cka/cka_mock_exam.json` | **CKA** | Timed Exam `1200s` | 36 câu (9×4 cấp độ, chuẩn CNCF 2025/2026) — `config_semantic` + Vim Par |
| `games/cks/cks_security_exam.json` | **CKS** | Timed Exam `300s` | 16 câu (4×4 cấp độ) — `config_semantic` + Vim Par |

*(Xem chi tiết cấu trúc 11 bộ chấm và cách tự soạn gói đề tại [games/AUTHORING_GUIDE.md](./games/AUTHORING_GUIDE.md).)*

---

## Cấu trúc Dự án

```text
.
├── assets.go                 # go:embed curriculum games internal/engine/lua/init.lua
├── cmd/vops/                 # Entrypoint CLI (vops, --init-config, --print-config, vops validate)
├── curriculum/               # Giáo trình Tutor chia thư mục theo Category
│   ├── AUTHORING_GUIDE.md    #   Hướng dẫn mở rộng khóa học & Chặng mới (zero-code)
│   ├── vim/                  #   Chặng 1..6 Vim Mastery
│   ├── ckad/                 #   Chặng 1 CKAD
│   ├── cka/                  #   Chặng 1 CKA
│   └── cks/                  #   Chặng 1 CKS
├── games/                    # Gói Rush & Mock Exam chia thư mục theo Category
│   ├── AUTHORING_GUIDE.md    #   Hướng dẫn tự biên soạn gói đề (11 bộ chấm)
│   ├── vim/                  #   60s Kubernetes YAML Rush (v1, v2)
│   ├── ckad/                 #   CKAD Mock Exam
│   ├── cka/                  #   CKA Mock Exam
│   └── cks/                  #   CKS Security Mock Exam
├── internal/
│   ├── config/               # Cấu hình TOML (config.vops) gồm [neovim], [practice], [validators]
│   ├── curriculum/           # Bộ nạp đệ quy curriculum/<category>/*.json + tự nhận diện Category
│   ├── engine/               # Trình chạy Neovim (runner.go, SSH tunnel) & lua/init.lua
│   ├── game/                 # Bộ nạp đệ quy games/<category>/*.json + lọc độ khó
│   ├── logger/               # Logger song song [GO] / [LUA] (vops.log)
│   ├── model/                # Struct lõi (Lesson, Tier, RushPack, SemanticAssertion, Progress)
│   ├── storage/              # Lưu nguyên tử progress.vops & phân tích thống kê
│   ├── ui/                   # Bubble Tea TUI (lọc Category động, Lobby, Stats 3 tab)
│   └── validator/            # Registry kiểm tra ngữ nghĩa YAML/K8s + CLI/SSH Exec & Tunnel
└── tests/
    ├── curriculum_test.go    # Kiểm chứng tự động mọi JSON (kể cả self-proof config_semantic)
    └── engine_integration_test.go # Test tích hợp Neovim headless cho đủ 11 bộ chấm
```

---

## Yêu cầu (Prerequisites)

- **Go 1.25+** (theo `go.mod`: `go 1.25.5`) để build từ mã nguồn
- **Neovim 0.9+** (lõi thực hành):
  ```bash
  brew install neovim
  ```
- *(Tùy chọn cho Tầng 2 External Validation):* `kubectl`, `kubeconform` hoặc kết nối `ssh` tới server lab có cài `kubectl`.

---

## Chạy nhanh (Quick Start)

```bash
# Kiểm tra môi trường Neovim
make check-env

# Build binary ./vops và khởi chạy TUI
make run

# Xem phiên bản & hướng dẫn CLI
./vops --version
./vops -h

# Khởi động trực tiếp bằng Tiếng Việt hoặc English
./vops --lang vi
./vops --lang en

# Chạy toàn bộ test suite (kèm race detector & coverage)
go test -race -count=1 -cover ./...
go vet ./...
```

---

## Phím tắt chính

### Trong giao diện TUI (`vops`)
- `↑/↓` hoặc `j/k`: Di chuyển chọn mục / cuộn nội dung
- `Tab` / `Shift+Tab` (hoặc `]` / `[`): Chuyển nhanh tab nhóm **Category** trong Tutor & Games (`All · VIM · CKAD · CKA · CKS`)
- `Enter`: Mở bài học / vào Phòng chờ cấu hình Rush/Exam
- `p`: Vào thẳng Neovim thực hành từ danh sách Tutor
- `L`: Đổi ngôn ngữ **Tiếng Việt (VI) ⇄ English (EN)** ở mọi màn hình
- `Esc` / `b` / `q`: Quay lại / Thoát

### Trong Neovim Sandbox
- `<Space>c`: Chạy kiểm tra ngữ nghĩa config & Tầng 2 External CLI/SSH dry-run (**C**heck — **không cộng vào số phím Par Vim**; `:w` cũng kích hoạt kiểm tra đầy đủ)
- `<Space>h`: Bật/tắt gợi ý song ngữ & chỉ dẫn dòng (**H**int)
- `<Space>d`: Xem đáp án tham khảo & so sánh từng dòng (`✓`/`✗`) (**D**iff)
- `<Space>t`: Bật/tắt Sidebar phải (**Bộ phím Vim + Kết quả Config Checks `✓`/`✗` + Lý thuyết**) (**T**heory)
- `<Space>s`: Bỏ qua câu hiện tại trong **Rush/Exam** (**S**kip — đặt lại Combo về `x1`)
- `<Space>r`: Đặt lại bài tập hiện tại để săn Huy chương Vàng (**R**eset)
- `:q`: Lưu kết quả và quay về menu Bubble Tea

---

## Cấu hình (`config.vops` & CLI Flags)

Thứ tự ưu tiên: **CLI Flags > `config.vops` > Giá trị mặc định**.
Tự động tìm kiếm file cấu hình theo thứ tự: `./config.vops` → `~/.config/vops/config.vops`.

Mọi tùy chọn soạn thảo Neovim (`[neovim]`) và thông số kiểm tra ngữ nghĩa / SSH (`[validators]`, `[validators.k8s]`, `[validators.k8s.ssh]`) **chỉ cấu hình qua `config.vops` cục bộ** — tuyệt đối không lưu thông tin SSH hay lệnh shell trong file JSON bài tập.

### 1. Sinh & kiểm tra file cấu hình

```bash
# Tạo file cấu hình mẫu có đầy đủ chú thích tại ./config.vops
./vops --init-config

# Tạo ở đường dẫn tùy chọn (thêm --force để ghi đè)
./vops --init-config --config ~/.config/vops/config.vops

# In cấu hình hiệu lực sau khi gộp Defaults + config.vops + CLI flags
./vops --print-config
```

### 2. Danh sách CLI Flags & Lệnh con

| Flag / Subcommand | Mô tả |
| :--- | :--- |
| `-h`, `--help` | Hiển thị hướng dẫn sử dụng và danh sách flags |
| `-v`, `--version` | In phiên bản `VimOps (vops)` |
| `--config <path>` | Đường dẫn file `config.vops` |
| `--init-config` | Sinh file `config.vops` mẫu có chú thích (`--force` để ghi đè) |
| `--print-config` | In cấu hình hiệu lực dạng TOML |
| `--check-env` | Kiểm tra cài đặt Neovim (`nvim`) |
| `--lang <vi\|en>` | Chọn ngôn ngữ giao diện & giáo trình |
| `--progress <path>` | Đường dẫn lưu tiến độ & lịch sử (mặc định `./progress.vops`) |
| `--curriculum-dir <path>` | Thư mục giáo trình JSON (mặc định `./curriculum`, fallback bản nhúng sẵn) |
| `--games-dir <path>` | Thư mục gói đề Rush/Exam JSON (mặc định `./games`, fallback bản nhúng sẵn) |
| `--nvim <path>` | Đường dẫn binary `nvim` tùy chọn |
| `--debug` / `--log <path>` | Bật ghi log debug chi tiết `[GO]` & `[LUA]` (mặc định `vops.log`) |
| `--keep-temp` | Giữ lại thư mục phiên tạm `vops-session-*` sau khi thoát Neovim |
| `--strict-arrows` | Khóa cứng phím mũi tên (`<Nop>`) trong Neovim |
| `vops validate [flags]` | Lệnh con chấm ngữ nghĩa config trực tiếp (`--spec`, `--exercise`, `--tier offline\|full`, `--file`) |

### 3. Cấu hình mẫu `./config.vops` (bao gồm SSH Exec & SSH Tunnel)

```toml
lang = "vi"
# Nhóm Category mở mặc định trong Tutor / Games: "" (Tất cả), "vim", "ckad", "cka", "cks"
default_category = ""
progress_path = ""
curriculum_dir = ""
games_dir = ""
nvim_path = ""

[debug]
enabled = false
log_path = "vops.log"
keep_temp = false

[neovim]
number = true
relativenumber = true
tabstop = 2
shiftwidth = 2
expandtab = true
autoindent = true
cursorline = true
wrap = false
scrolloff = 3
timeoutlen = 500
ignorecase = false
smartcase = false
colorscheme = "habamax"
clipboard = ""
extra_commands = []

[practice]
strict_no_arrows = false
show_keystrokes = true
show_timer = true
hud_height = 7
par_multiplier = 1.0

[validators]
enabled = true
default_debounce_ms = 150
external_timeout_sec = 12
# false = mất kết nối SSH vẫn chấm đạt bằng Tầng 1 Offline; true = bắt buộc Tầng 2 phải pass
strict_external = false
show_diagnostics_panel = true

[validators.k8s]
# Chế độ Tầng 2: "off" | "local" | "ssh_exec" | "ssh_tunnel"
mode = "off"
tool = "kubectl" # "kubectl" hoặc "kubeconform"
kubectl_path = "kubectl"
kubeconform_path = "kubeconform"
kubeconfig = ""
context = ""
dry_run = "server" # "client" hoặc "server" (chỉ đọc, không mutate cluster)
namespace = ""

[validators.k8s.ssh]
# Host hoặc alias trong ~/.ssh/config (tự kế thừa ssh-agent & ProxyJump)
host = ""
port = 22
user = ""
identity_file = ""
proxy_jump = ""
extra_args = []
# Dùng cho mode = "ssh_exec" (gửi YAML qua stdin chạy kubectl dry-run ngay trên server lab)
remote_kubectl = "kubectl"
remote_kubeconfig = ""
# Dùng cho mode = "ssh_tunnel" (tự mở ssh -N -L trong suốt phiên và đóng khi thoát Neovim)
tunnel_local_port = 16443
tunnel_remote_host = "127.0.0.1"
tunnel_remote_port = 6443
```

---

## Mở rộng Học liệu & Domain DevOps mới

- **Thêm lộ trình hoặc gói đề mới (không cần sửa 1 dòng code Go/Lua hay test):**
  - Xem hướng dẫn đầy đủ kèm mẫu khởi tạo tại [curriculum/AUTHORING_GUIDE.md](./curriculum/AUTHORING_GUIDE.md) (cho khóa học Tutor) và [games/AUTHORING_GUIDE.md](./games/AUTHORING_GUIDE.md) (cho Rush & Mock Exam).
  - Tạo thư mục con mới theo tên Category, ví dụ `curriculum/nginx/tier1_reverse_proxy.json` hoặc `games/nginx/nginx_exam.json` (dùng `format: "text_pattern"`, `"yaml"`, `"json"` hoặc `"toml"`).
  - VimOps tự động nạp đệ quy, tự nhận diện tên thư mục làm `category` nếu JSON không khai báo, **tự tạo tab `NGINX`** (thanh tab trượt mượt kể cả với 10+ nhóm ở `80×24`), reset Chặng 1 riêng và hot-load trực tiếp từ `./curriculum` / `./games` mà không cần build lại!
- **Kiểm tra tự động nội dung mới tạo:**
  ```bash
  # Kiểm tra nhanh các gói games/**/*.json
  python3 .agents/skills/author-rush-pack/scripts/validate_pack.py games/

  # Chạy bộ kiểm chứng chuẩn của Go (tự chứng minh đáp án config_semantic pass 100%)
  go test -v -run "TestCurriculumIntegrity|TestRushPacksIntegrity" ./tests
  ```
