# VimOps (`vops`) — Learn & Master Vim for DevOps & Engineering (VI / EN)

Ứng dụng Terminal (TUI) học và luyện phản xạ Vim từ cơ bản đến Master dành cho lập trình viên & DevOps với kiến trúc **Hybrid: Go (Bubble Tea) + Neovim (Lua Sandbox)**:

- **Giao diện TUI bằng Go (Bubble Tea + Lipgloss):** Menu trực quan, chọn Chặng, đọc lý thuyết song ngữ **Tiếng Việt / English** (đổi tức thì bằng phím `L`), Phòng chờ cấu hình Rush/Exam, Thống kê 3 tab (Tổng quan / Phân tích / Lịch sử) & huy chương cục bộ.
- **100% Neovim thật (`nvim --clean`):** Không giả lập, không xung đột phím tắt trình duyệt (`Ctrl-r`, `Ctrl-w`, `Ctrl-v`, Macros `qa/@a`, Named Registers `"a`, `:global`, `:sort`, `:bufdo`, Quickfix `:cdo` hoạt động chuẩn 100%).
- **2 chế độ tách biệt:**
  1. **Tutor (38 bài học × 3 bài thực hành = 114 bài tập đủ 6 Tier — Basic → Master):** Phủ 100% `vimtutor` 1, `vimtutor` 2 và Vim `:help user-manual`. Mỗi bài đi kèm khung **Lý thuyết & Phím tắt** mở song song ngay trong Neovim (`<Space>t` bật/tắt).
  2. **Rush & Exams (`games/*.json`):** Luyện phản xạ tốc độ cao (Endless Rush) và Kiểm tra đánh giá trình độ (Timed / Untimed Exam) hỗ trợ đủ **10 kiểu chấm điểm**, 4 cấp độ (`beginner`, `intermediate`, `advanced`, `master`), bộ phím & lý thuyết riêng từng câu, popup kết quả không che bài làm và bật/tắt Hint tức thì (`<Space>h`) — xem [games/AUTHORING_GUIDE.md](./games/AUTHORING_GUIDE.md).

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

# Build binary ./vops và chạy ứng dụng
make run

# Xem phiên bản & hướng dẫn CLI
./vops --version
./vops -h
./vops --help

# Chọn ngôn ngữ khởi động trực tiếp
./vops --lang vi
./vops --lang en
```

## Phím tắt trong Neovim Sandbox

- `<Space>h`: Bật/tắt gợi ý song ngữ & chỉ dẫn dòng (**H**int) — ở Normal mode
- `<Space>d`: Xem đáp án mong muốn & so sánh từng dòng (`✓`/`✗`) (**D**iff)
- `<Space>t`: Bật/tắt khung **Lý thuyết & Bảng phím tắt** bên phải màn hình (**T**heory)
- `<Space>s`: Bỏ qua câu hiện tại trong chế độ **Rush/Exam** (**S**kip — đặt lại Combo)
- `<Space>r`: Đặt lại bài tập hiện tại để săn Huy chương Vàng (**R**eset)
- `:q`: Quay về menu Bubble Tea

## Cấu hình (`config.vops` & CLI Flags)

Thứ tự ưu tiên: **CLI Flags > `config.vops` > Giá trị mặc định**.
Các tùy chọn soạn thảo của Neovim (`[neovim]`) **chỉ cấu hình qua file `config.vops`** (cú pháp TOML) để giữ CLI gọn gàng.

### 1. Tạo & kiểm tra file cấu hình

```bash
# Tạo file cấu hình mẫu ngay tại thư mục dự án (./config.vops)
./vops --init-config

# Tạo ở đường dẫn tùy chọn (thêm --force để ghi đè nếu đã tồn tại)
./vops --init-config --config ~/.config/vops/config.vops

# Xem cấu hình hiệu lực sau khi gộp Defaults + config.vops + CLI flags
./vops --print-config
```

### 2. Danh sách CLI Flags (`vops`)

| Flag | Mô tả |
| :--- | :--- |
| `-h`, `--help` | Hiển thị hướng dẫn sử dụng và danh sách flags rồi thoát |
| `-v`, `--version` | In phiên bản `VimOps (vops)` rồi thoát |
| `--config <path>` | Đường dẫn file `config.vops` (mặc định tự tìm `./config.vops` → `~/.config/vops/config.vops`) |
| `--init-config` | Sinh file `config.vops` mẫu có đầy đủ chú thích rồi thoát |
| `--force` | Cho phép `--init-config` ghi đè file đã tồn tại |
| `--print-config` | In ra cấu hình hiệu lực dạng TOML rồi thoát |
| `--check-env` | Kiểm tra cài đặt Neovim rồi thoát |
| `--lang <vi\|en>` | Chọn ngôn ngữ giao diện & giáo trình |
| `--progress <path>` | Đường dẫn file lưu tiến độ & lịch sử (mặc định: `./progress.vops` tại thư mục hiện tại) |
| `--curriculum-dir <path>` | Thư mục giáo trình JSON (mặc định: `./curriculum`, fallback sang bản nhúng sẵn) |
| `--games-dir <path>` | Thư mục gói đề Rush/Exam JSON (mặc định: `./games`, fallback sang bản nhúng sẵn) |
| `--nvim <path>` | Đường dẫn tới binary `nvim` tùy chọn |
| `--debug` | Bật ghi log debug chi tiết cho cả Go TUI (`[GO]`) và Neovim (`[LUA]`) |
| `--log <path>` | Đường dẫn file log (mặc định `vops.log`, tự động bật `--debug`) |
| `--keep-temp` | Giữ lại thư mục phiên tạm (`spec.vops`, `init.lua`, `result.vops`) sau khi thoát Neovim |
| `--strict-arrows` | Chế độ kỷ luật thép: khóa hẳn phím mũi tên (`<Nop>`) trong Neovim |

Ví dụ chạy với CLI flags:
```bash
./vops --progress ~/my-profile.vops --debug --log /tmp/vops.log --keep-temp --strict-arrows
```

### 3. Mẫu file `./config.vops`

```toml
# Ngôn ngữ mặc định: "vi" hoặc "en" (để trống = dùng ngôn ngữ đã lưu trong progress.vops)
lang = "vi"

# Đường dẫn lưu tiến độ học & lịch sử Game (để trống = ./progress.vops tại thư mục gốc đang chạy)
progress_path = ""

# Thư mục giáo trình JSON (để trống = ./curriculum tại thư mục gốc đang chạy, fallback bản nhúng sẵn)
curriculum_dir = ""

# Thư mục đề Rush/Exam JSON (để trống = ./games tại thư mục gốc đang chạy, fallback bản nhúng sẵn)
games_dir = ""

# Đường dẫn binary Neovim riêng (để trống = tự tìm "nvim" trong PATH)
nvim_path = ""

[debug]
enabled = false
log_path = "vops.log"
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

## Mở rộng giáo trình & bộ đề

Toàn bộ giáo trình nằm trong `curriculum/*.json` và bộ đề Rush/Exam nằm trong `games/*.json` (được nhúng sẵn vào binary qua `go:embed`). Bạn có thể chỉnh sửa hoặc thả file `.json` mới vào `./games/` và chạy ngay không cần build lại:

```bash
./vops --curriculum-dir ./curriculum --games-dir ./games
```
