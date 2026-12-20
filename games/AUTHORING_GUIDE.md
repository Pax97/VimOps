# Hướng dẫn tạo Game Rush & Bài Kiểm Tra (Games & Exams Authoring Guide)

Thư mục `games/` hỗ trợ tạo **cả Game luyện phản xạ liên tục (60s Rush) lẫn Bài kiểm tra đánh giá trình độ (Timed / Untimed Exam)** cho **100% kỹ năng Vim từ Cơ bản đến Master** (di chuyển, text objects, JSON/YAML, Marks, Registers, Visual Block, Macros, Regex, Splits, Multi-Buffer `:bufdo`, Quickfix `:cdo`...) mà **không cần sửa code Go hay Lua**.

---

## 1. Cách VimOps nạp đề từ `games/<category>/*.json`

Thứ tự ưu tiên (hỗ trợ nạp đệ quy theo thư mục con như `games/vim/`, `games/ckad/`, `games/cka/`, `games/cks/`, `games/nginx/` — tự nhận diện tên thư mục con làm `category` nếu JSON bỏ trống):
1. Cờ CLI: `./vops --games-dir /duong/dan/games`
2. Trường `games_dir` trong `config.vops`
3. Thư mục `./games` ngay tại thư mục gốc đang chạy (thả file `.json` mới vào `games/<category>/` là chơi/thi được **ngay lập tức**, không cần build lại!)
4. Fallback về bộ đề nhúng sẵn trong binary (`go:embed curriculum games ...`)

---

## 2. Ba chế độ chơi & kiểm tra trong cùng 1 định dạng JSON

Chỉ cần kết hợp 3 trường cấp Pack (`duration_sec`, `shuffle`, `stop_on_complete`):

| Chế độ | `duration_sec` | `shuffle` | `stop_on_complete` | Hành vi |
| :--- | :---: | :---: | :---: | :--- |
| **Endless Rush (Arcade)** | `60` (hoặc `90`) | `true` *(mặc định)* | `false` *(mặc định)* | Xáo trộn vòng lặp liên tục đến khi hết giờ, tối đa hóa Score & Combo `x5 🔥` |
| **Timed Exam (Thi tính giờ)** | `180` / `300` | `false` *(mặc định khi `stop_on_complete: true`)* | `true` | Làm lần lượt `1/N → N/N`, tự kết thúc ngay khi xong câu cuối hoặc hết giờ |
| **Untimed Exam (Kiểm tra tự do)** | `0` | `false` | `true` | Không giới hạn thời gian (đếm giờ xuôi), tự kết thúc khi hoàn thành đủ `N/N` |

---

### 3. Cấu trúc đầy đủ một file Pack (`games/<category>/<ten_goi>.json`)

### Các trường cấp Pack (Root Object)

| Trường | Kiểu | Bắt buộc | Mô tả |
| :--- | :--- | :---: | :--- |
| `id` | `string` | Có | Mã định danh duy nhất (dùng lưu kỷ lục vào `progress.vops`) |
| `order` | `int` | Có | Thứ tự hiển thị trong menu (`0, 1, 2...`) |
| `category` | `string` | Có | Nhãn nhóm hiển thị (`"motion"`, `"json"`, `"yaml"`, `"code"`, `"exam"`, `"docker"`, `"sql"`...) |
| `difficulty` | `string` | Có | `"beginner"`, `"intermediate"`, `"advanced"` hoặc `"master"` |
| `title` | `{en, vi}` | Có | Tên gói song ngữ |
| `description` | `{en, vi}` | Có | Mô tả ngắn |
| `duration_sec` | `int` | Không | Thời lượng (giây). Bỏ qua = `60`; đặt `0` = không giới hạn thời gian |
| `shuffle` | `bool` | Không | Xáo trộn thứ tự câu. Mặc định `true` cho Rush, `false` cho Exam |
| `stop_on_complete` | `bool` | Không | `true` = kết thúc sau khi qua hết 1 lượt `N` câu (chế độ Kiểm tra) |
| `filetype` | `string` | Có | Syntax highlighting mặc định (`"json"`, `"yaml"`, `"go"`, `"typescript"`, `"python"`, `"dockerfile"`, `"sql"`...) |
| `help_ref` | `string` | Không | Tài liệu `:help` liên quan |
| `discourage_arrows` | `bool` | Không | `true` để cảnh báo khi bấm phím mũi tên |
| `recommended_keys` | `KeyItem[]` | Không | Danh sách phím trọng tâm hiển thị trên Sidebar phải (`<Space>t`) |
| `tasks` | `RushTask[]` | Có | Danh sách câu hỏi/nhiệm vụ |

### Các trường của mỗi câu (`RushTask`)

| Trường | Kiểu | Bắt buộc | Mô tả |
| :--- | :--- | :---: | :--- |
| `id` | `string` | Có | Mã duy nhất của câu trong pack (hiển thị kèm `[#<id>]` trên HUD và statusline để dễ tra cứu lại file JSON) |
| `title` | `{en, vi}` | Không | Tiêu đề ngắn gọn của câu hiển thị ở dòng 1 HUD (và trên lộ trình Exam); nếu bỏ qua sẽ dùng tiêu đề gói |
| `difficulty` | `string` | Không | Cấp độ riêng của câu (`"beginner"`, `"intermediate"`, `"advanced"`, `"master"`). Dùng để lọc cấp độ ngay trong Phòng chờ (Pre-Game Lobby); nếu bỏ qua sẽ kế thừa `difficulty` của gói |
| `tags` | `string[]` | Không | Nhãn kỹ năng tùy chọn của câu (vd: `["json", "text-object"]`, `["yaml", "visual-block"]`) |
| `prompt` | `{en, vi}` | Có | Đề bài ngắn gọn (1 dòng) hiển thị trên HUD |
| `tip_keys` | `string` | Không | Gợi ý tổ hợp phím nhanh (vd: `"ci\""`, `"f: w C"`, `"Ctrl-w v"`) |
| `recommended_keys` | `KeyItem[]` | Không | Bộ phím riêng của câu này hiển thị động trên Sidebar phải (`<Space>t`); nếu bỏ qua sẽ dùng bộ phím chung của gói |
| `theory` | `{en, vi}` | Không | Lý thuyết ngắn riêng của câu này hiển thị động trên Sidebar phải; nếu bỏ qua sẽ dùng `description` của gói |
| `help_ref` | `string` | Không | Tài liệu `:help` gốc riêng của câu này (vd: `":help :global"`, `":help v_CTRL-V"`); nếu bỏ qua sẽ dùng `help_ref` của gói |
| `hint` | `{en, vi}` | Có | Gợi ý chi tiết khi bấm `<Space>h` |
| `filetype` | `string` | Không | Ghi đè syntax highlighting riêng cho câu này |
| `highlight_row` | `int` | Không | Dòng (tính từ **1**) gắn cờ sáng `◄ Phím nhanh (...)` (bỏ qua với `cursor`/`cursor_sequence`) |
| `initial_lines` | `string[]` | Có | Nội dung buffer ban đầu |
| `initial_cursor` | `{row, col}` | Có | Vị trí con trỏ xuất phát (`row` từ **1**, `col` từ **0**) |
| `extra_buffers` | `ExtraBuffer[]` | Không | Nạp sẵn các file/buffer phụ cho bài `:r file`, `:bufdo`, `:vimgrep` + `:cdo` |
| `validation` | `ValidationSpec` | Có | Quy tắc chấm tự động (hỗ trợ **đủ cả 11 kiểu** bên dưới, gồm cả `config_semantic` cho YAML/K8s) |
| `par_keys` | `int` | Có | Số phím chuẩn để đạt thưởng **PERFECT (`+150 × Combo`)** |

---

## 4. Toàn bộ 11 kiểu Chấm điểm (`validation.type`) — Cơ bản → Master & DevOps Config

### 1. `"text"` — So khớp nội dung văn bản (hỗ trợ `valid_json`)
Dùng cho: Insert/Delete/Change, Text Objects, Visual Block, Macros, `:norm`, Regex `:%s`, `:global`, `:sort`, JSON/YAML/Code.
```json
"validation": {
  "type": "text",
  "valid_json": true,
  "require_normal": true,
  "expected_lines": ["{", "  \"port\": 8081", "}"]
}
```

### 2. `"checklist"` — Kiểm tra theo điều kiện linh hoạt (hỗ trợ `valid_json`)
Dùng khi bài có nhiều cách viết đúng (không ép chính xác từng dòng):
```json
"validation": {
  "type": "checklist",
  "valid_json": true,
  "require_normal": true,
  "checklist": [
    {
      "label": "Updated port to 9090",
      "must_contain": ["\"port\": 9090"],
      "must_not_contain": ["8080"]
    },
    {
      "label": "Exact header line",
      "must_contain_line": ["\"env\": \"prod\""]
    }
  ]
}
```

### 3. `"cursor"` & 4. `"cursor_sequence"` — Kiểm tra di chuyển con trỏ
Dùng cho: `hjkl`, `w/e/b`, `W/E/B`, `0/^/$`, `f/F/t/T/;/,`, `gg/G/{n}G/%`, `{ }`, `/`/`*`.
*(Tự động tô sáng ô mục tiêu vàng + nhãn `◄ ĐIỂM 1/3`.)*
```json
"validation": {
  "type": "cursor_sequence",
  "target_positions": [
    { "row": 1, "col": 11 },
    { "row": 5, "col": 0 }
  ]
}
```

### 5. `"text_and_cursor"` — Vừa đúng nội dung vừa đúng vị trí con trỏ
```json
"validation": {
  "type": "text_and_cursor",
  "require_normal": true,
  "expected_lines": ["hello world"],
  "expected_cursor": { "row": 1, "col": 6 }
}
```

### 6. `"write"` — Kiểm tra lưu file thật (`:w`)
Tự động mở file thật trong thư mục phiên tạm và chỉ chấm đạt sau khi người chơi chạy `:w`:
```json
"validation": {
  "type": "write",
  "require_normal": true,
  "expected_lines": ["saved = true"]
}
```

### 7. `"register"` — Kiểm tra nội dung Thanh ghi (`"a`, `"A`, `"0`...)
```json
"validation": {
  "type": "register",
  "register_name": "a",
  "expected_reg_text": "ONE\nTWO",
  "require_normal": true,
  "expected_lines": ["ONE", "skip", "TWO", "---", "ONE", "TWO"]
}
```

### 8. `"mark"` — Kiểm tra Đặt dấu & Quay về Mark (`ma`, `'a`, `` `a ``)
*(Đặt `col: -1` trong `expected_cursor` nếu chỉ cần kiểm tra đúng dòng; đặt `col >= 0` nếu yêu cầu đúng cả cột với `` `a ``.)*
```json
"validation": {
  "type": "mark",
  "mark_name": "a",
  "expected_mark_row": 2,
  "expected_cursor": { "row": 2, "col": -1 },
  "require_normal": true,
  "expected_lines": ["header", "ANCHOR", "DONE"]
}
```

### 9. `"splits"` — Kiểm tra Chia cửa sổ (`Ctrl-w v`, `Ctrl-w s`, `Ctrl-w =`)
*(Không tính cửa sổ HUD và Sidebar — chỉ đếm cửa sổ thực hành thật của người chơi, tự dọn sạch khi sang câu mới!)*
```json
"validation": {
  "type": "splits",
  "min_windows": 2,
  "require_normal": true,
  "expected_lines": ["SPLIT_STATE = READY"]
}
```

### 10. `"multi_buffer"` — Kiểm tra Đa file (`:bn`, `:bufdo`) & Quickfix (`:vimgrep` + `:cdo` / `:cfdo`)
Kết hợp với trường `extra_buffers` trên `RushTask`:
```json
"extra_buffers": [
  {
    "name": "service_b.txt",
    "initial_lines": ["svc_b: FIXME"],
    "expected_lines": ["svc_b: FIXED"]
  }
],
"validation": {
  "type": "multi_buffer",
  "require_normal": true,
  "expected_lines": ["svc_a: FIXED"]
}
```

### 11. `"config_semantic"` — Kiểm tra Ngữ nghĩa Config 2 Tầng (YAML / Kubernetes CKA·CKAD·CKS & Mở rộng)
Dùng cho bài viết/sửa manifest Kubernetes (hỗ trợ **multi-document `---`**), không ép thứ tự dòng hay comment — người dùng viết đúng cấu trúc & ngữ nghĩa đều đạt, đồng thời **vẫn chấm điểm thao tác Vim (`par_keys`)**!
- **Tầng 1 (Offline Built-in):** Parse YAML thực (`gopkg.in/yaml.v3`), báo chính xác dòng lỗi cú pháp và chấm danh sách `assertions`.
- **Tầng 2 (External CLI / SSH Dry-run — kích hoạt bằng `<Space>c` hoặc `:w`):** Chỉ cho phép tên trong allowlist (`"k8s_dry_run_client"`, `"k8s_dry_run_server"`, `"kubeconform"`), cấu hình kết nối local/SSH tại `[validators.k8s]` trong `config.vops`.
- **Toán tử `op` hỗ trợ:** `exists`, `not_exists`, `equals`, `not_equals`, `contains`, `not_contains`, `regex`, `gte`, `lte`, `len_gte`, `len_eq`.
- **Biểu thức `path` hỗ trợ:** dot keys (`spec.replicas`), ngoặc cho key có dấu `.`/`/` (`metadata.labels['pod-security.kubernetes.io/enforce']`), chỉ mục mảng (`rules[0].verbs`), wildcard (`spec.containers[*].image`), và lọc phần tử (`spec.containers[name=app].securityContext.runAsNonRoot`).
- **Luôn kèm `expected_lines`:** dùng cho nút xem đáp án tham khảo (`<Space>d`) và để `go test -run TestRushPacksIntegrity` tự chứng minh đáp án mẫu pass 100% các `assertions`.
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

---

## 5. Công thức Tính điểm, Combo & Huy chương

- **Điểm mỗi câu:** `+100 × Combo` (hoặc **`+150 × Combo` PERFECT!** nếu số phím `<= par_keys`).
- **Combo:** tăng liên tiếp `x1 → x2 → x3 → x4 → x5 🔥`; bấm `<Space>s` (Skip) đặt lại về `x1`.
- **Huy chương:**
  - *Chế độ Endless Rush (`stop_on_complete: false`):* **★ GOLD** (`Score >= 1500` hoặc `Cleared >= 8`), **◆ SILVER** (`Score >= 700` hoặc `Cleared >= 4`), **● BRONZE** (`Cleared >= 1`).
  - *Chế độ Exam (`stop_on_complete: true`):* **★ GOLD** (đạt `100%` câu và `0` skip), **◆ SILVER** (đạt `>= 70%` số câu), **● BRONZE** (`>= 1` câu).

---

## 6. Kiểm tra tự động đề mới tạo

Sau khi tạo hoặc chỉnh sửa file trong `games/*.json`, chạy lệnh sau để xác minh toàn bộ cú pháp, tọa độ con trỏ, `highlight_row` và `valid_json`:

```bash
go test -v -run TestRushPacksIntegrity ./...
```

Tham khảo trực tiếp các file mẫu có sẵn trong thư mục này:
- `games/vim/yaml_devops_rush.json` — mẫu Endless Rush 60s cho Kubernetes YAML (4 cấp độ)
- `games/ckad/ckad_mock_exam.json`, `games/cka/cka_mock_exam.json`, `games/cks/cks_security_exam.json` — mẫu Đề thi thử 300s (`stop_on_complete: true`) sử dụng bộ chấm ngữ nghĩa `config_semantic` kết hợp chấm điểm thao tác Vim!
