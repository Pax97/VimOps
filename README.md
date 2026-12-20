# VimMaster — Learn Vim from Basic to Master (VI / EN)

Ứng dụng Terminal (TUI) học Vim từ cơ bản đến trình Master với kiến trúc **Hybrid: Go (Bubble Tea) + Neovim (Lua Sandbox)**:

- **Giao diện TUI đẹp bằng Go (Bubble Tea + Lipgloss):** Menu, chọn Chặng, đọc lý thuyết song ngữ **Tiếng Việt / English** (đổi tức thì bằng phím `L`), bảng phím tắt, lưu tiến độ & huy chương cục bộ.
- **100% Neovim thật (`nvim --clean`):** Không giả lập, không xung đột phím tắt trình duyệt (`Ctrl-r`, `Ctrl-w`, `Ctrl-v`, Macros `qa/@a`, Named Registers `"a`, `:global` hoạt động chuẩn 100%).
- **2 chế độ tách biệt:**
  1. **Tutor (38 bài học × 3 bài thực hành = 114 bài tập đủ 6 Tier — Basic → Master):** Phủ 100% `vimtutor` 1 (Bài 1.1 → 7.3), `vimtutor` 2 (Text Objects, Registers, Expression Register, Marks) và Vim `:help user-manual` (`usr_02` → `usr_32`, Macros, `:norm`, Regex `\v`/`\=`, `:global`, Splits `Ctrl-w`, `:bufdo`, Quickfix `:cdo`, `q:`, `:%!sort`). Mỗi bài đi kèm khung **Lý thuyết & Phím tắt** mở song song ngay trong Neovim (`<Space>t` bật/tắt).
  2. **Rush & Exams (Luyện phản xạ 60s + Bài kiểm tra mọi cấp độ — `games/*.json`):**
     - **60s Motion Sniper Rush** (`hjkl`, `w/W`, `0/^/$`, `f/t`, `%`, `{ }`)
     - **60s JSON Config Rush** (`package.json`, `tsconfig.json`, API config — tự kiểm tra `valid_json`)
     - **60s YAML & DevOps Rush** (`docker-compose.yml`, Kubernetes, GitHub Actions CI, Prometheus)
     - **60s Code Refactor Rush** (Go / TypeScript / Python)
     - **Master Certification Exam (180s)** — Bài kiểm tra 8 kỹ năng cấp Master (`Marks`, `Registers`, `Visual Block`, `Regex`, `:global`, `Splits`, `:bufdo`, `Quickfix :cdo`)
     - Hỗ trợ đủ **10 kiểu chấm điểm** (`text`, `checklist`, `cursor`, `cursor_sequence`, `text_and_cursor`, `write`, `register`, `mark`, `splits`, `multi_buffer`) & 3 chế độ (Endless Rush / Timed Exam / Untimed Exam) — xem [games/AUTHORING_GUIDE.md](./games/AUTHORING_GUIDE.md).

## Yêu cầu (Prerequisites)

- **Go 1.22+** (để build từ mã nguồn)
- **Neovim 0.9+** (lõi thực hành):
  ```bash
  brew install neovim
  ```

## Chạy nhanh (Quick Start)

```bash
# Kiểm tra môi trường Neovim
make check-env

# Build và chạy ứng dụng
make run

# Hoặc chọn ngôn ngữ khởi động trực tiếp
./vimmaster --lang vi
./vimmaster --lang en
```

## Phím tắt trong Neovim Sandbox

- `<Space>h`: Bật/tắt gợi ý song ngữ (**H**int) — ở Normal mode
- `<Space>d`: Xem đáp án mong muốn & so sánh từng dòng (`✓`/`✗`) (**D**iff)
- `<Space>t`: Bật/tắt khung **Lý thuyết & Bảng phím tắt** bên phải màn hình (**T**heory)
- `<Space>s`: Bỏ qua câu hiện tại trong chế độ **60s Rush** (**S**kip — đặt lại Combo)
- `<Space>r`: Đặt lại bài tập hiện tại để săn Huy chương Vàng (**R**eset)
- `:q`: Quay về menu Bubble Tea

## Cấu hình (`config.toml` & CLI Flags)

Thứ tự ưu tiên: **CLI Flags > `config.toml` > Giá trị mặc định**.
Các tùy chọn soạn thảo của Neovim (`[neovim]`) **chỉ cấu hình qua file `config.toml`** để giữ CLI gọn gàng.

### 1. Tạo & kiểm tra file cấu hình

```bash
# Tạo file cấu hình mẫu ngay tại thư mục dự án (./config.toml)
./vimmaster --init-config

# Tạo ở đường dẫn tùy chọn (thêm --force để ghi đè nếu đã tồn tại)
./vimmaster --init-config --config ~/.config/vimmaster/config.toml

# Xem cấu hình hiệu lực sau khi gộp Defaults + config.toml + CLI flags
./vimmaster --print-config
```

### 2. Danh sách CLI Flags

| Flag | Mô tả |
| :--- | :--- |
| `--config <path>` | Đường dẫn file `config.toml` (mặc định tự tìm `./config.toml` → `~/.config/vimmaster/config.toml`) |
| `--init-config` | Sinh file `config.toml` mẫu có đầy đủ chú thích rồi thoát |
| `--force` | Cho phép `--init-config` ghi đè file đã tồn tại |
| `--print-config` | In ra cấu hình hiệu lực dạng TOML rồi thoát |
| `--check-env` | Kiểm tra cài đặt Neovim rồi thoát |
| `--lang <vi\|en>` | Chọn ngôn ngữ giao diện & giáo trình |
| `--progress <path>` | Đường dẫn file lưu tiến độ (mặc định: `./progress.json` tại thư mục hiện tại) |
| `--curriculum-dir <path>` | Thư mục giáo trình JSON (mặc định: `./curriculum` tại thư mục hiện tại, fallback sang bản nhúng sẵn) |
| `--games-dir <path>` | Thư mục gói đề 60s Rush JSON (mặc định: `./games` tại thư mục hiện tại, fallback sang bản nhúng sẵn) |
| `--nvim <path>` | Đường dẫn tới binary `nvim` tùy chọn |
| `--debug` | Bật ghi log debug chi tiết cho cả Go TUI (`[GO]`) và Neovim (`[LUA]`) |
| `--log <path>` | Đường dẫn file log (tự động bật `--debug`) |
| `--keep-temp` | Giữ lại thư mục phiên tạm (`spec.json`, `init.lua`, `result.json`) sau khi thoát Neovim |
| `--strict-arrows` | Chế độ kỷ luật thép: khóa hẳn phím mũi tên (`<Nop>`) trong Neovim |

Ví dụ chạy với CLI flags:
```bash
./vimmaster --progress ~/vim-profile.json --debug --log /tmp/vimmaster.log --keep-temp --strict-arrows
```

### 3. Mẫu file `./config.toml`

```toml
# Ngôn ngữ mặc định: "vi" hoặc "en" (để trống = dùng ngôn ngữ đã lưu trong progress.json)
lang = "vi"

# Đường dẫn lưu tiến độ học & kỷ lục Game (để trống = ./progress.json tại thư mục gốc đang chạy)
progress_path = ""

# Thư mục giáo trình JSON (để trống = ./curriculum tại thư mục gốc đang chạy, fallback bản nhúng sẵn)
curriculum_dir = ""

# Đường dẫn binary Neovim riêng (để trống = tự tìm "nvim" trong PATH)
nvim_path = ""

[debug]
enabled = false
log_path = "vimmaster.log"
keep_temp = false

[neovim]
# Các tùy chọn Neovim (chỉ cấu hình qua file này)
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
# Theme có sẵn trong Neovim: "habamax", "retrobox", "slate", "desert", "wildcharm"
colorscheme = "habamax"
# Đặt "unnamedplus" nếu muốn đồng bộ thẳng với clipboard hệ thống
clipboard = ""
# Các lệnh Ex hoặc keymap tùy biến thêm (chạy khi mở sandbox)
# Ví dụ: extra_commands = ["inoremap jk <Esc>", "set list"]
extra_commands = []

[practice]
strict_no_arrows = false
show_keystrokes = true
show_timer = true
hud_height = 7
par_multiplier = 1.0
```

## Mở rộng giáo trình

Toàn bộ giáo trình nằm trong thư mục `curriculum/*.json` (được nhúng sẵn vào binary qua `go:embed`). Bạn có thể chỉnh sửa hoặc chạy thử giáo trình ngoài mà không cần build lại:

```bash
./vimmaster --curriculum-dir ./curriculum
```
