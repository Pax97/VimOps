-- VimOps Neovim Sandbox Runtime (Neovim 0.9+ / 0.10+ / 0.13+)
-- Supports:
--   1. Multi-exercise Tutor lessons (1/3 -> 2/3 -> 3/3) + Theory & Keybinding Sidebar (<Space>t)
--   2. Continuous 60s JSON/YAML/Code Rush Mode (countdown bar, Combo x1..x5, instant transitions, <Space>s Skip)
--   3. Built-in validators: text, checklist (+ valid_json), cursor, cursor_sequence, write, register, mark, splits, multi_buffer

local uv = vim.uv or vim.loop

local spec_path = vim.env.VOPS_SPEC
local result_path = vim.env.VOPS_RESULT
local real_file_path = vim.env.VOPS_REALFILE
local vops_bin = vim.env.VOPS_BIN or ""
local session_dir = vim.env.VOPS_SESSIONDIR or ""
if session_dir ~= "" then
  session_dir = uv.fs_realpath(session_dir) or session_dir
end
local debug_enabled = (vim.env.VOPS_DEBUG == "1")
local debug_log_path = vim.env.VOPS_LOG or ""

local function debug_log(msg)
  if not debug_enabled or debug_log_path == "" then
    return
  end
  local f = io.open(debug_log_path, "a")
  if not f then
    return
  end
  f:write(string.format("[%s] [LUA] %s\n", os.date("%Y-%m-%d %H:%M:%S"), msg))
  f:close()
end

if not spec_path or spec_path == "" then
  vim.api.nvim_err_writeln("VimOps: VOPS_SPEC is not set")
  return
end

local function read_file(path)
  local f = io.open(path, "r")
  if not f then return nil end
  local content = f:read("*a")
  f:close()
  return content
end

local function write_file(path, content)
  local f = io.open(path, "w")
  if not f then return false end
  f:write(content)
  f:close()
  return true
end

local raw_spec = read_file(spec_path)
if not raw_spec then
  vim.api.nvim_err_writeln("VimOps: Failed to read spec file: " .. spec_path)
  return
end

local spec = vim.json.decode(raw_spec)
local lang = spec.lang or "en"
local is_rush = (spec.mode == "game_rush")
local is_exam = is_rush and (spec.stop_on_complete == true)
local is_timed = is_rush and ((spec.duration_sec or 0) > 0)
local is_per_task_timer = is_rush and is_timed and (spec.per_task_timer == true)
local exercises = spec.exercises or {}
if #exercises == 0 then
  vim.api.nvim_err_writeln("VimOps: spec.exercises is empty")
  return
end

-- Localized HUD & Sidebar strings
local L = {}
if lang == "vi" then
  L = {
    mode_tutor = "TUTOR",
    mode_rush = "RUSH",
    mode_exam = "KIỂM TRA",
    goal = "Mục tiêu",
    keys = "Phím",
    total = "Tổng",
    par = "Chuẩn",
    time = "Thời gian",
    recent = "Vừa bấm",
    hint_label = "Gợi ý",
    tip_label = "Phím nhanh",
    exercise_label = "Bài tập",
    controls = "<Space>h Gợi ý  |  <Space>d Đáp án  |  <Space>t Lý thuyết  |  <Space>p Trước  |  <Space>r Lại  |  :q Thoát",
    controls_motion = "<Space>h Gợi ý  |  <Space>t Lý thuyết  |  <Space>p Trước  |  <Space>r Lại  |  :q Thoát",
    controls_config = "<Space>c Kiểm tra  |  <Space>h Gợi ý  |  <Space>d Đáp án  |  <Space>t Lý thuyết  |  <Space>p Trước  |  <Space>r Lại  |  :q",
    controls_rush = "<Space>p Trước  |  <Space>s Bỏ qua  |  <Space>r Lại  |  <Space>h Gợi ý: %s  |  <Space>d Đáp án  |  <Space>t Bộ phím  |  :q Lưu",
    controls_rush_config = "<Space>c Check  |  <Space>p Trước  |  <Space>s Bỏ qua  |  <Space>r Lại  |  <Space>h Gợi ý: %s  |  <Space>d Đáp án  |  <Space>t Mẹo  |  :q Lưu",
    sidebar_checks = "▸ Kiểm tra cấu hình (<Space>c):",
    config_checking = "⏳ Đang kiểm tra cấu hình...",
    config_yaml_err = "⚠ Lỗi cú pháp YAML (dòng %d): %s",
    config_ext_ok = "✓ Kiểm tra ngoài (%s): Đạt",
    config_ext_skip = "ℹ Bỏ qua kiểm tra ngoài: %s",
    config_ext_fail = "✗ Lỗi kiểm tra ngoài (%s): %s",
    config_need_full = "✓ Offline đạt! Nhấn <Space>c hoặc :w để chạy dry-run ngoài",
    config_bin_missing = "⚠ Thiếu VOPS_BIN để kiểm tra config_semantic",
    hint_on = "BẬT",
    hint_off = "TẮT",
    hint_disabled_msg = "Đã tắt gợi ý & chỉ dẫn dòng (<Space>h để bật lại)",
    arrow_warn = "⚠ Hạn chế dùng phím mũi tên! Hãy luyện dùng h / j / k / l.",
    arrow_strict = "⛔ Chế độ Strict: Phím mũi tên đã bị khóa! Hãy dùng h / j / k / l.",
    target_progress = "Điểm",
    step_passed_title = " HOÀN THÀNH BÀI TẬP %d/%d! ",
    step_passed_hint = "<Enter>: Bài %d/%d  |  r: Làm lại  |  p: Câu trước  |  q: Thoát",
    passed_title = " HOÀN THÀNH XUẤT SẮC! ",
    passed_hint = "Nhấn <Enter> hoặc q để tiếp tục  |  Nhấn r để luyện lại từ đầu",
    rush_over_title = " HẾT GIỜ! KẾT QUẢ RUSH ",
    exam_over_title = " HOÀN THÀNH BÀI KIỂM TRA! ",
    rush_over_hint = "Nhấn <Enter> hoặc q để xem tổng kết  |  Nhấn r để chơi lại ngay!",
    rush_score = "Tổng điểm",
    rush_cleared = "Hoàn thành",
    rush_perfect = "Đạt chuẩn Par (Perfect)",
    rush_combo = "Max Combo",
    rush_skips = "Bỏ qua (Skip)",
    rush_flash_perfect = "✓ +%d PERFECT! (Combo x%d 🔥) — Nhiệm vụ tiếp theo!",
    rush_flash_clear = "✓ +%d ĐÚNG! (Combo x%d) — Nhiệm vụ tiếp theo!",
    rush_flash_skip = "⏭ Đã bỏ qua câu (Combo đặt lại x1) — Câu tiếp theo!",
    rush_task_timeout = "⏱ Hết giờ câu hiện tại — chuyển sang câu tiếp theo!",
    rush_step_perfect_title = " ✓ HOÀN THÀNH! +%d PERFECT (Combo x%d 🔥) ",
    rush_step_clear_title = " ✓ HOÀN THÀNH! +%d ĐIỂM (Combo x%d) ",
    rush_step_redo_title = " ✓ ĐÃ LÀM LẠI! (Phím: %d/%d) ",
    rush_step_improved_title = " ★ CẢI THIỆN! +%d PERFECT (Phím: %d/%d) ",
    rush_step_paused = "⏸ TẠM DỪNG",
    rush_step_hint = "[Enter/Space] Tiếp  •  [r] Làm lại câu  •  [p] Câu trước  •  [j/k] Cuộn  •  [q] Lưu & Dừng",
    task_time_label = "Câu",
    prev_at_first = "Đã ở câu đầu tiên (1/%d)",
    prev_returned = "↩ Quay lại câu %d/%d để thử cách làm khác",
    redo_current = "↺ Đang làm lại câu %d/%d — thử cách thao tác mới!",
    rush_fix_tag = " ◄ SỬA TẠI ĐÂY ",
    json_invalid = "⚠ Cú pháp JSON chưa hợp lệ (kiểm tra dấu phẩy / dấu ngoặc)!",
    reset_msg = "Đã đặt lại bài tập hiện tại!",
    expected_title = " Đáp án mong muốn (<Space>d để đóng) ",
    gold = "★ HUY CHƯƠNG VÀNG (GOLD)",
    silver = "◆ HUY CHƯƠNG BẠC (SILVER)",
    bronze = "● HUY CHƯƠNG ĐỒNG (BRONZE)",
    target_tag = " ◄ MỤC TIÊU ",
    sidebar_title = " LÝ THUYẾT & HƯỚNG DẪN (<Space>t ẩn/hiện) ",
    sidebar_rush_title = " BỘ PHÍM 80/20 RUSH (<Space>t ẩn/hiện) ",
    sidebar_exercises = "▸ Lộ trình thực hành:",
    sidebar_keys = "▸ Phím tắt trọng tâm:",
    sidebar_task_keys = "▸ Bộ phím cho câu hiện tại:",
    sidebar_pack_keys = "▸ Bộ phím chung của gói:",
    sidebar_theory = "▸ Lý thuyết:",
    sidebar_ref = "▸ Tài liệu gốc:",
  }
else
  L = {
    mode_tutor = "TUTOR",
    mode_rush = "RUSH",
    mode_exam = "EXAM",
    goal = "Goal",
    keys = "Keys",
    total = "Total",
    par = "Par",
    time = "Time",
    recent = "Recent",
    hint_label = "Hint",
    tip_label = "Fast keys",
    exercise_label = "Exercise",
    controls = "<Space>h Hint  |  <Space>d Expected  |  <Space>t Theory  |  <Space>p Prev  |  <Space>r Reset  |  :q Quit",
    controls_motion = "<Space>h Hint  |  <Space>t Theory  |  <Space>p Prev  |  <Space>r Reset  |  :q Quit",
    controls_config = "<Space>c Check  |  <Space>h Hint  |  <Space>d Expected  |  <Space>t Theory  |  <Space>p Prev  |  <Space>r Reset  |  :q",
    controls_rush = "<Space>p Prev  |  <Space>s Skip  |  <Space>r Reset  |  <Space>h Hints: %s  |  <Space>d Expected  |  <Space>t Keys  |  :q Save",
    controls_rush_config = "<Space>c Check  |  <Space>p Prev  |  <Space>s Skip  |  <Space>r Reset  |  <Space>h Hints: %s  |  <Space>d Expected  |  <Space>t Keys  |  :q Save",
    sidebar_checks = "▸ Config Checks (<Space>c):",
    config_checking = "⏳ Validating config...",
    config_yaml_err = "⚠ YAML syntax error (line %d): %s",
    config_ext_ok = "✓ External check (%s): Passed",
    config_ext_skip = "ℹ External check skipped: %s",
    config_ext_fail = "✗ External check failed (%s): %s",
    config_need_full = "✓ Offline checks passed! Press <Space>c or :w for external dry-run",
    config_bin_missing = "⚠ VOPS_BIN is not set for config_semantic validation",
    hint_on = "ON",
    hint_off = "OFF",
    hint_disabled_msg = "Hints & row markers OFF (<Space>h to turn back ON)",
    arrow_warn = "⚠ Avoid arrow keys! Build home-row muscle memory with h / j / k / l.",
    arrow_strict = "⛔ Strict mode: Arrow keys are disabled! Use h / j / k / l.",
    target_progress = "Target",
    step_passed_title = " EXERCISE %d/%d PASSED! ",
    step_passed_hint = "<Enter>: Exercise %d/%d  |  r: Retry  |  p: Prev  |  q: Quit",
    passed_title = " LESSON COMPLETED! ",
    passed_hint = "Press <Enter> or q to continue  |  Press r to restart lesson",
    rush_over_title = " TIME'S UP! RUSH SUMMARY ",
    exam_over_title = " EXAM COMPLETED! ",
    rush_over_hint = "Press <Enter> or q to continue  |  Press r to play again!",
    rush_score = "Total Score",
    rush_cleared = "Tasks Cleared",
    rush_perfect = "Perfect (<= Par)",
    rush_combo = "Max Combo",
    rush_skips = "Skips",
    rush_flash_perfect = "✓ +%d PERFECT! (Combo x%d 🔥) — Next task!",
    rush_flash_clear = "✓ +%d CLEARED! (Combo x%d) — Next task!",
    rush_flash_skip = "⏭ Task skipped (Combo reset x1) — Next task!",
    rush_task_timeout = "⏱ Task timer expired — advancing to next task!",
    rush_step_perfect_title = " ✓ CLEARED! +%d PERFECT (Combo x%d 🔥) ",
    rush_step_clear_title = " ✓ CLEARED! +%d PTS (Combo x%d) ",
    rush_step_redo_title = " ✓ REDO COMPLETE! (Keys: %d/%d) ",
    rush_step_improved_title = " ★ IMPROVED! +%d PERFECT (Keys: %d/%d) ",
    rush_step_paused = "⏸ PAUSED",
    rush_step_hint = "[Enter/Space] Next  •  [r] Redo task  •  [p] Prev task  •  [j/k] Scroll  •  [q] Save & Stop",
    task_time_label = "Task",
    prev_at_first = "Already at first task (1/%d)",
    prev_returned = "↩ Returned to %d/%d — try another approach",
    redo_current = "↺ Redoing %d/%d — try another approach!",
    rush_fix_tag = " ◄ FIX HERE ",
    json_invalid = "⚠ Invalid JSON syntax (check commas / quotes / braces)!",
    reset_msg = "Current exercise reset!",
    expected_title = " Expected Output (<Space>d to close) ",
    gold = "★ GOLD MEDAL",
    silver = "◆ SILVER MEDAL",
    bronze = "● BRONZE MEDAL",
    target_tag = " ◄ TARGET ",
    sidebar_title = " THEORY & GUIDE (<Space>t toggle) ",
    sidebar_rush_title = " 80/20 RUSH TOOLKIT (<Space>t toggle) ",
    sidebar_exercises = "▸ Practice Roadmap:",
    sidebar_keys = "▸ Keybinding Cheatsheet:",
    sidebar_task_keys = "▸ Keys for current task:",
    sidebar_pack_keys = "▸ Pack general toolkit:",
    sidebar_theory = "▸ Theory:",
    sidebar_ref = "▸ Official Reference:",
  }
end

local nvim_cfg = spec.neovim or {}
local prac_cfg = spec.practice or {}
local val_cfg = spec.validators or {}

local function bool_opt(val, default_val)
  if val == nil then return default_val end
  return val
end

-- Base clean Neovim configuration driven by config.toml
vim.g.mapleader = " "
vim.opt.termguicolors = true
vim.opt.number = bool_opt(nvim_cfg.number, true)
vim.opt.tabstop = nvim_cfg.tabstop or 2
vim.opt.shiftwidth = nvim_cfg.shiftwidth or 2
vim.opt.expandtab = bool_opt(nvim_cfg.expandtab, true)
vim.opt.autoindent = bool_opt(nvim_cfg.autoindent, true)
vim.opt.cursorline = bool_opt(nvim_cfg.cursorline, true)
vim.opt.wrap = bool_opt(nvim_cfg.wrap, false)
vim.opt.signcolumn = "yes"
vim.opt.scrolloff = nvim_cfg.scrolloff or 3
vim.opt.showcmd = true
vim.opt.showmode = false
vim.opt.laststatus = 2
vim.opt.cmdheight = 1
vim.opt.updatetime = 150
vim.opt.timeoutlen = nvim_cfg.timeoutlen or 500
vim.opt.ignorecase = bool_opt(nvim_cfg.ignorecase, false)
vim.opt.smartcase = bool_opt(nvim_cfg.smartcase, false)
vim.opt.hlsearch = true
vim.opt.incsearch = true
vim.opt.swapfile = false
vim.opt.backup = false
vim.opt.writebackup = false
vim.opt.hidden = true
vim.opt.more = false
vim.opt.shortmess:append("atToOFc")

if nvim_cfg.clipboard and nvim_cfg.clipboard ~= "" then
  pcall(function() vim.opt.clipboard = nvim_cfg.clipboard end)
end

local cs = (nvim_cfg.colorscheme and nvim_cfg.colorscheme ~= "") and nvim_cfg.colorscheme or "habamax"
pcall(vim.cmd, "colorscheme " .. cs)

if nvim_cfg.extra_commands and type(nvim_cfg.extra_commands) == "table" then
  for _, cmd_str in ipairs(nvim_cfg.extra_commands) do
    if type(cmd_str) == "string" and cmd_str ~= "" then
      local ok, err = pcall(vim.cmd, cmd_str)
      if not ok then
        debug_log("extra_command failed (" .. cmd_str .. "): " .. tostring(err))
      else
        debug_log("extra_command applied: " .. cmd_str)
      end
    end
  end
end

debug_log(string.format(
  "session start id=%s mode=%s exercises=%d duration=%d number=%s relnum=%s ts=%d sw=%d et=%s ai=%s cs=%s strict=%s",
  tostring(spec.id), tostring(spec.mode), #exercises, spec.duration_sec or 0,
  tostring(vim.opt.number:get()), tostring(vim.opt.relativenumber:get()),
  vim.opt.tabstop:get(), vim.opt.shiftwidth:get(),
  tostring(vim.opt.expandtab:get()), tostring(vim.opt.autoindent:get()),
  cs, tostring(prac_cfg.strict_no_arrows == true)
))

-- Custom highlight groups
vim.api.nvim_set_hl(0, "VimOpsHeader", { fg = "#1e1e2e", bg = "#89b4fa", bold = true })
vim.api.nvim_set_hl(0, "VimOpsModeGame", { fg = "#1e1e2e", bg = "#f9e2af", bold = true })
vim.api.nvim_set_hl(0, "VimOpsGoal", { fg = "#cdd6f4", bold = true })
vim.api.nvim_set_hl(0, "VimOpsStats", { fg = "#a6e3a1", bold = true })
vim.api.nvim_set_hl(0, "VimOpsHint", { fg = "#f9e2af", italic = true })
vim.api.nvim_set_hl(0, "VimOpsWarn", { fg = "#f38ba8", bold = true })
vim.api.nvim_set_hl(0, "VimOpsMuted", { fg = "#7f849c" })
vim.api.nvim_set_hl(0, "VimOpsTarget", { fg = "#11111b", bg = "#f9e2af", bold = true })
vim.api.nvim_set_hl(0, "VimOpsTargetTag", { fg = "#f9e2af", bold = true })
vim.api.nvim_set_hl(0, "VimOpsPass", { fg = "#11111b", bg = "#a6e3a1", bold = true })
vim.api.nvim_set_hl(0, "VimOpsBorder", { fg = "#89b4fa" })
vim.api.nvim_set_hl(0, "VimOpsPassBorder", { fg = "#a6e3a1" })
vim.api.nvim_set_hl(0, "VimOpsDiffOk", { fg = "#a6e3a1" })
vim.api.nvim_set_hl(0, "VimOpsDiffBad", { fg = "#f38ba8" })
vim.api.nvim_set_hl(0, "VimOpsSidebarTitle", { fg = "#1e1e2e", bg = "#cba6f7", bold = true })
vim.api.nvim_set_hl(0, "VimOpsSidebarSection", { fg = "#cba6f7", bold = true })
vim.api.nvim_set_hl(0, "VimOpsKeyBadge", { fg = "#f9e2af", bold = true })

-- Rush deck order management (shuffled deck without back-to-back repeats)
math.randomseed(tonumber(uv.hrtime() % 2147483647))

local function build_deck(prev_last_idx)
  local deck = {}
  for i = 1, #exercises do
    table.insert(deck, i)
  end
  if is_rush and spec.rush_shuffle ~= false and #deck > 1 then
    for i = #deck, 2, -1 do
      local j = math.random(i)
      deck[i], deck[j] = deck[j], deck[i]
    end
    if prev_last_idx and deck[1] == prev_last_idx and #deck > 1 then
      deck[1], deck[#deck] = deck[#deck], deck[1]
    end
  end
  return deck
end

local function task_key(idx)
  local ex = exercises[idx]
  if ex and ex.id and ex.id ~= "" then
    return ex.id
  end
  return tostring(idx)
end

local function build_resumed_deck(resume_deck)
  local id_to_idx = {}
  for i = 1, #exercises do
    id_to_idx[task_key(i)] = i
  end
  local deck = {}
  local seen = {}
  for _, tid in ipairs(resume_deck or {}) do
    local idx = id_to_idx[tid]
    if idx and not seen[idx] then
      seen[idx] = true
      table.insert(deck, idx)
    end
  end
  for i = 1, #exercises do
    if not seen[i] then
      table.insert(deck, i)
    end
  end
  if #deck == 0 then
    return build_deck(nil)
  end
  return deck
end

local duration_ms = (spec.duration_sec or 0) * 1000

local start_ex = 1
if not is_rush and spec.start_exercise then
  local req = tonumber(spec.start_exercise) or 1
  if req >= 1 and req <= #exercises then
    start_ex = math.floor(req)
  end
end

-- State
local state = {
  deck = build_deck(nil),
  deck_pos = 1,
  start_exercise = start_ex,
  ex_idx = 1,
  ex_keys = 0,
  total_keys = 0,
  exercises_completed = is_rush and 0 or (start_ex - 1),
  cleared_exercises = {},
  ex_key_history = {},
  -- Rush / Exam scoring & checkpoint state
  score = 0,
  tasks_cleared = 0,
  session_cleared = 0,
  perfect_clears = 0,
  combo = 1,
  max_combo = 1,
  skips = 0,
  cleared_map = {},
  -- Lifecycle state
  step_passed = false,
  completed = false,
  saved_result = false,
  arrow_warnings = 0,
  recent_keys = {},
  start_hrtime = uv.hrtime(),
  base_elapsed_ms = 0,
  elapsed_ms = 0,
  paused_total_ms = 0,
  pause_start_hrtime = nil,
  task_start_hrtime = uv.hrtime(),
  task_paused_ms = 0,
  show_hint = is_rush and (spec.show_hints == true) or false,
  status_msg = "",
  status_hl = "VimOpsMuted",
  target_index = 1,
  wrote_file = false,
  modal_win = nil,
  modal_buf = nil,
  preview_win = nil,
  preview_buf = nil,
  theory_win = nil,
  theory_buf = nil,
  ignore_keys = false,
  extra_bufs = {},
  prev_real_file = nil,
  -- Semantic config validation (config_semantic) async state
  val_req_id = 0,
  val_timer = nil,
  val_checking = false,
  last_val_report = nil,
  last_val_text = nil,
  last_val_tier = nil,
}

if not is_rush then
  for i = 1, start_ex - 1 do
    state.cleared_exercises[i] = true
  end
  state.ex_idx = start_ex
else
  if spec.resume and type(spec.resume) == "table" and spec.resume.deck and #spec.resume.deck > 0 then
    state.deck = build_resumed_deck(spec.resume.deck)
    local rpos = math.floor(tonumber(spec.resume.deck_pos) or 1)
    if rpos < 1 then rpos = 1 end
    if rpos > #state.deck then rpos = #state.deck end
    state.deck_pos = rpos
    state.score = tonumber(spec.resume.score) or 0
    state.tasks_cleared = tonumber(spec.resume.tasks_cleared) or 0
    state.perfect_clears = tonumber(spec.resume.perfect_clears) or 0
    state.combo = math.max(1, tonumber(spec.resume.combo) or 1)
    state.max_combo = math.max(1, tonumber(spec.resume.max_combo) or 1)
    state.skips = tonumber(spec.resume.skips) or 0
    state.total_keys = tonumber(spec.resume.keystrokes) or 0
    state.base_elapsed_ms = math.max(0, tonumber(spec.resume.elapsed_ms) or 0)
    if spec.resume.cleared_ids and type(spec.resume.cleared_ids) == "table" then
      for _, cid in ipairs(spec.resume.cleared_ids) do
        state.cleared_map[cid] = { perfect = false, keys = 0, score = 0 }
      end
    end
  end
  state.ex_idx = state.deck[state.deck_pos]
end

local function count_cleared_exercises()
  local cnt = 0
  for i = 1, #exercises do
    if state.cleared_exercises[i] then
      cnt = cnt + 1
    end
  end
  return cnt
end

local function effective_total_par()
  if is_rush or state.start_exercise <= 1 then
    return spec.par_keys or 0
  end
  local sum = 0
  for i = state.start_exercise, #exercises do
    sum = sum + (exercises[i].par_keys or 0)
  end
  return sum
end

local function current_ex()
  return exercises[state.ex_idx]
end

local ns_target = vim.api.nvim_create_namespace("vimops_target")
local ns_hud = vim.api.nvim_create_namespace("vimops_hud")
local ns_keys = vim.api.nvim_create_namespace("vimops_keys")
local ns_preview = vim.api.nvim_create_namespace("vimops_preview")
local ns_theory = vim.api.nvim_create_namespace("vimops_theory")
local ns_diag = vim.api.nvim_create_namespace("vimops_diag")

-- Primary practice editor window & buffer
local edit_win = vim.api.nvim_get_current_win()
local edit_buf = vim.api.nvim_get_current_buf()

-- Create HUD buffer in top split
local hud_h = prac_cfg.hud_height or 7
if hud_h < 5 then hud_h = 5 end
if hud_h > 12 then hud_h = 12 end
vim.cmd("topleft " .. tostring(hud_h) .. "split")
local hud_win = vim.api.nvim_get_current_win()
local hud_buf = vim.api.nvim_create_buf(false, true)
vim.api.nvim_win_set_buf(hud_win, hud_buf)

vim.bo[hud_buf].buftype = "nofile"
vim.bo[hud_buf].bufhidden = "wipe"
vim.bo[hud_buf].buflisted = false
vim.bo[hud_buf].swapfile = false
vim.bo[hud_buf].modifiable = false
vim.wo[hud_win].number = false
vim.wo[hud_win].relativenumber = false
vim.wo[hud_win].signcolumn = "no"
vim.wo[hud_win].cursorline = false
vim.wo[hud_win].wrap = true
vim.wo[hud_win].winfixheight = true
vim.wo[hud_win].statusline = " VimOps HUD "

vim.api.nvim_set_current_win(edit_win)

local function is_ui_win(wid)
  return wid == hud_win or wid == state.theory_win or wid == state.modal_win or wid == state.preview_win
end

local function count_practice_windows()
  local count = 0
  for _, wid in ipairs(vim.api.nvim_list_wins()) do
    if not is_ui_win(wid) then
      local cfg = vim.api.nvim_win_get_config(wid)
      if not cfg.relative or cfg.relative == "" then
        count = count + 1
      end
    end
  end
  return count
end

local function sanitize_single_line(s, max_len)
  if s == nil then return "" end
  local out = tostring(s):gsub("\r\n", " "):gsub("[\r\n]", " ")
  if max_len and max_len > 3 and #out > max_len then
    out = out:sub(1, max_len - 3) .. "..."
  end
  return out
end

-- Theory & Keybinding Reference Sidebar
local function render_theory_sidebar()
  if not state.theory_buf or not vim.api.nvim_buf_is_valid(state.theory_buf) then
    return
  end
  local lines = {}
  local hls = {}

  local function push(text, hl, c1, c2)
    local clean = tostring(text or ""):gsub("\r\n", "\n"):gsub("\r", "\n")
    for _, sub in ipairs(vim.split(clean, "\n", { plain = true })) do
      table.insert(lines, sub)
      if hl then
        table.insert(hls, { #lines - 1, hl, c1 or 0, c2 or -1 })
      end
    end
  end

  push(is_rush and L.sidebar_rush_title or L.sidebar_title, "VimOpsSidebarTitle")
  push("")

  local cur = current_ex()
  local has_task_keys = cur and cur.keys and #cur.keys > 0

  -- When the current exercise/task defines tailored keys, show them FIRST at the top!
  if has_task_keys then
    push(L.sidebar_task_keys, "VimOpsSidebarSection")
    for _, ki in ipairs(cur.keys) do
      local kstr = string.format("  %-14s", ki.keys or "")
      local full = kstr .. " " .. (ki.desc or "")
      push(full, "VimOpsKeyBadge", 0, #kstr)
    end
    push("")
  elseif spec.keys and #spec.keys > 0 then
    push(L.sidebar_keys, "VimOpsSidebarSection")
    for _, ki in ipairs(spec.keys) do
      local kstr = string.format("  %-14s", ki.keys or "")
      local full = kstr .. " " .. (ki.desc or "")
      push(full, "VimOpsKeyBadge", 0, #kstr)
    end
    push("")
  end

  -- Live Config Checks panel for config_semantic exercises (zero obstruction of edit_win!)
  if cur and cur.validation and cur.validation.type == "config_semantic" and bool_opt(val_cfg.show_diagnostics_panel, true) then
    push(L.sidebar_checks, "VimOpsSidebarSection")
    local rep = state.last_val_report
    if rep then
      if not rep.syntax_ok then
        push("  ✗ " .. string.format(L.config_yaml_err, rep.error_line or 1, sanitize_single_line(rep.syntax_error, 140)), "VimOpsDiffBad")
      elseif rep.assertions and #rep.assertions > 0 then
        for _, a in ipairs(rep.assertions) do
          local mark = a.passed and "  ✓ " or "  ✗ "
          local hl = a.passed and "VimOpsDiffOk" or "VimOpsDiffBad"
          local txt = mark .. sanitize_single_line(a.label, 120)
          if not a.passed and a.detail and a.detail ~= "" then
            txt = txt .. " (" .. sanitize_single_line(a.detail, 120) .. ")"
          end
          push(txt, hl)
        end
      end
      if rep.external then
        local ext = rep.external
        if ext.passed and not ext.skipped then
          push("  " .. string.format(L.config_ext_ok, sanitize_single_line(ext.tool or ext.mode or "cli", 40)), "VimOpsDiffOk")
        elseif ext.skipped then
          push("  " .. string.format(L.config_ext_skip, sanitize_single_line(ext.message, 120)), "VimOpsMuted")
        else
          push("  " .. string.format(L.config_ext_fail, sanitize_single_line(ext.tool or ext.mode or "cli", 40), sanitize_single_line(ext.message, 140)), "VimOpsDiffBad")
        end
      end
    elseif cur.validation.assertions and #cur.validation.assertions > 0 then
      for _, a in ipairs(cur.validation.assertions) do
        local lbl = ""
        if type(a.label) == "table" then
          lbl = (lang == "vi" and a.label.vi and a.label.vi ~= "") and a.label.vi or (a.label.en or "")
        elseif type(a.label) == "string" then
          lbl = a.label
        end
        push("  ○ " .. lbl, "VimOpsMuted")
      end
    end
    push("")
  end

  -- Theory / per-exercise explanation & reference (always ABOVE the multi-task roadmap!)
  local active_theory = (cur and cur.theory and cur.theory ~= "") and cur.theory or spec.theory
  if active_theory and active_theory ~= "" then
    push(L.sidebar_theory, "VimOpsSidebarSection")
    for _, raw_line in ipairs(vim.split(active_theory, "\n", { plain = true })) do
      push(" " .. raw_line, nil)
    end
    push("")
  end

  local refs = {}
  if spec.vimtutor_ref and spec.vimtutor_ref ~= "" then table.insert(refs, spec.vimtutor_ref) end
  local active_help = (cur and cur.help_ref and cur.help_ref ~= "") and cur.help_ref or spec.help_ref
  if active_help and active_help ~= "" then table.insert(refs, active_help) end
  if #refs > 0 then
    push(L.sidebar_ref, "VimOpsSidebarSection")
    push("  " .. table.concat(refs, "  •  "), "VimOpsHint")
    push("")
  end

  -- Multi-exercise progress roadmap (placed below Theory so long Exams never push Theory off-screen)
  if (not is_rush or is_exam) and #exercises > 1 then
    push(L.sidebar_exercises, "VimOpsSidebarSection")
    if is_exam then
      for pos, eidx in ipairs(state.deck) do
        local ex = exercises[eidx]
        local icon = " ○ "
        local hl = "VimOpsMuted"
        if pos == state.deck_pos and not state.completed then
          icon = " ▶ "
          hl = "VimOpsKeyBadge"
        elseif state.cleared_map[task_key(eidx)] or state.completed then
          icon = " ✓ "
          hl = "VimOpsDiffOk"
        end
        local t = (ex and ex.title and ex.title ~= "") and ex.title or (L.exercise_label .. " " .. pos)
        push(string.format("%s%d/%d. %s (Par %d)", icon, pos, #state.deck, t, (ex and ex.par_keys) or 0), hl)
      end
    else
      for idx, ex in ipairs(exercises) do
        local icon = " ○ "
        local hl = "VimOpsMuted"
        if idx == state.ex_idx and not state.completed then
          icon = " ▶ "
          hl = "VimOpsKeyBadge"
        elseif state.cleared_exercises[idx] or state.completed then
          icon = " ✓ "
          hl = "VimOpsDiffOk"
        end
        local t = (ex.title and ex.title ~= "") and ex.title or (L.exercise_label .. " " .. idx)
        push(string.format("%s%d/%d. %s (Par %d)", icon, idx, #exercises, t, ex.par_keys or 0), hl)
      end
    end
  end

  vim.bo[state.theory_buf].modifiable = true
  vim.api.nvim_buf_set_lines(state.theory_buf, 0, -1, false, lines)
  vim.bo[state.theory_buf].modifiable = false

  vim.api.nvim_buf_clear_namespace(state.theory_buf, ns_theory, 0, -1)
  for _, h in ipairs(hls) do
    vim.api.nvim_buf_add_highlight(state.theory_buf, ns_theory, h[2], h[1], h[3], h[4])
  end
end

local function close_theory_sidebar()
  if state.theory_win and vim.api.nvim_win_is_valid(state.theory_win) then
    pcall(vim.api.nvim_win_close, state.theory_win, true)
  end
  state.theory_win = nil
  state.theory_buf = nil
end

local function open_theory_sidebar()
  if state.theory_win and vim.api.nvim_win_is_valid(state.theory_win) then
    render_theory_sidebar()
    return
  end
  local cur = current_ex()
  local has_any_keys = (spec.keys and #spec.keys > 0) or (cur and cur.keys and #cur.keys > 0)
  local has_any_theory = (spec.theory and spec.theory ~= "") or (cur and cur.theory and cur.theory ~= "")
  if not has_any_theory and not has_any_keys then
    return
  end

  local prev_win = vim.api.nvim_get_current_win()
  local sidebar_w = math.min(48, math.max(30, math.floor(vim.o.columns * 0.34)))

  if vim.api.nvim_win_is_valid(edit_win) then
    vim.api.nvim_set_current_win(edit_win)
  end
  vim.cmd("belowright " .. tostring(sidebar_w) .. "vsplit")
  local win = vim.api.nvim_get_current_win()
  local buf = vim.api.nvim_create_buf(false, true)
  vim.api.nvim_win_set_buf(win, buf)

  vim.bo[buf].buftype = "nofile"
  vim.bo[buf].bufhidden = "wipe"
  vim.bo[buf].buflisted = false
  vim.bo[buf].swapfile = false
  vim.bo[buf].modifiable = false
  vim.wo[win].number = false
  vim.wo[win].relativenumber = false
  vim.wo[win].signcolumn = "no"
  vim.wo[win].cursorline = false
  vim.wo[win].wrap = true
  vim.wo[win].linebreak = true
  vim.wo[win].winfixwidth = true
  vim.wo[win].statusline = " " .. (is_rush and L.sidebar_rush_title or L.sidebar_title) .. " "

  state.theory_win = win
  state.theory_buf = buf
  render_theory_sidebar()

  if vim.api.nvim_win_is_valid(prev_win) then
    vim.api.nvim_set_current_win(prev_win)
  elseif vim.api.nvim_win_is_valid(edit_win) then
    vim.api.nvim_set_current_win(edit_win)
  end
end

local function toggle_theory_sidebar()
  if state.theory_win and vim.api.nvim_win_is_valid(state.theory_win) then
    close_theory_sidebar()
  else
    open_theory_sidebar()
  end
end

local function close_extra_practice_windows()
  for _, wid in ipairs(vim.api.nvim_list_wins()) do
    if wid ~= edit_win and not is_ui_win(wid) then
      local cfg = vim.api.nvim_win_get_config(wid)
      if not cfg.relative or cfg.relative == "" then
        pcall(vim.api.nvim_win_close, wid, true)
      end
    end
  end
  if vim.api.nvim_win_is_valid(edit_win) then
    vim.api.nvim_set_current_win(edit_win)
  end
end

local function cleanup_extra_buffers()
  for _, eb in ipairs(state.extra_bufs) do
    if eb.buf and vim.api.nvim_buf_is_valid(eb.buf) and eb.buf ~= edit_buf then
      pcall(vim.api.nvim_buf_delete, eb.buf, { force = true })
    end
    if eb.path and eb.path ~= "" then
      pcall(os.remove, eb.path)
    end
  end
  if state.prev_real_file and state.prev_real_file ~= "" then
    pcall(os.remove, state.prev_real_file)
    state.prev_real_file = nil
  end
  state.extra_bufs = {}
end

local function stop_val_timer()
  if state.val_timer then
    pcall(function()
      state.val_timer:stop()
      state.val_timer:close()
    end)
    state.val_timer = nil
  end
end

local function clear_semantic_state()
  state.val_req_id = (state.val_req_id or 0) + 1
  stop_val_timer()
  state.val_checking = false
  state.last_val_report = nil
  state.last_val_text = nil
  state.last_val_tier = nil
  if vim.api.nvim_buf_is_valid(edit_buf) then
    vim.api.nvim_buf_clear_namespace(edit_buf, ns_diag, 0, -1)
  end
end

local function setup_current_exercise()
  local ex = current_ex()
  state.ignore_keys = true
  state.step_passed = false
  state.ex_keys = 0
  state.target_index = 1
  state.wrote_file = false
  state.task_start_hrtime = uv.hrtime()
  state.task_paused_ms = 0
  clear_semantic_state()

  close_extra_practice_windows()

  if vim.api.nvim_win_is_valid(edit_win) and vim.api.nvim_buf_is_valid(edit_buf) then
    vim.api.nvim_win_set_buf(edit_win, edit_buf)
    vim.api.nvim_set_current_win(edit_win)
  end

  cleanup_extra_buffers()

  if ex.extra_buffers and #ex.extra_buffers > 0 and session_dir ~= "" then
    for _, eb in ipairs(ex.extra_buffers) do
      local fpath = session_dir .. "/" .. eb.name
      local content = table.concat(eb.initial_lines or { "" }, "\n") .. "\n"
      write_file(fpath, content)
      local bnr = vim.fn.bufadd(fpath)
      vim.fn.bufload(bnr)
      vim.bo[bnr].buflisted = true
      vim.api.nvim_buf_set_lines(bnr, 0, -1, false, eb.initial_lines or { "" })
      vim.bo[bnr].modified = false
      table.insert(state.extra_bufs, { buf = bnr, name = eb.name, path = fpath, expected_lines = eb.expected_lines })
    end
  end

  if ex.use_real_file and real_file_path and real_file_path ~= "" then
    local ext_map = {
      yaml = "yaml", yml = "yaml", json = "json", toml = "toml",
      nginx = "conf", conf = "conf", dosini = "ini", ini = "ini",
      dockerfile = "Dockerfile", terraform = "tf", hcl = "hcl",
      sh = "sh", bash = "sh", zsh = "zsh", sql = "sql",
      go = "go", python = "py", typescript = "ts", javascript = "js",
      xml = "xml", markdown = "md",
    }
    local ext = (ex.filetype and ext_map[ex.filetype]) or "txt"
    local ex_file = string.format("%s/ex%d_practice.%s", session_dir, state.ex_idx, ext)
    if session_dir == "" then ex_file = real_file_path end
    state.prev_real_file = ex_file
    pcall(vim.api.nvim_buf_set_name, edit_buf, ex_file)
    vim.bo[edit_buf].buftype = ""
    vim.bo[edit_buf].buflisted = true
  else
    vim.bo[edit_buf].buftype = "nofile"
    vim.bo[edit_buf].bufhidden = "hide"
  end

  vim.bo[edit_buf].modifiable = true
  local old_ul = vim.bo[edit_buf].undolevels
  vim.bo[edit_buf].undolevels = -1
  vim.api.nvim_buf_set_lines(edit_buf, 0, -1, false, ex.initial_lines or { "" })
  vim.bo[edit_buf].undolevels = old_ul

  if ex.use_real_file and real_file_path and real_file_path ~= "" then
    vim.cmd("silent! write!")
  else
    vim.bo[edit_buf].modified = false
  end

  if ex.filetype and ex.filetype ~= "" and ex.filetype ~= "text" then
    pcall(function() vim.bo[edit_buf].filetype = ex.filetype end)
  else
    pcall(function() vim.bo[edit_buf].filetype = "" end)
  end

  local row = (ex.initial_cursor and ex.initial_cursor.row) or 1
  local col = (ex.initial_cursor and ex.initial_cursor.col) or 0
  local line_count = vim.api.nvim_buf_line_count(edit_buf)
  if row < 1 then row = 1 end
  if row > line_count then row = line_count end
  pcall(vim.api.nvim_win_set_cursor, edit_win, { row, col })

  pcall(vim.cmd, "nohlsearch")
  render_theory_sidebar()
  state.ignore_keys = false
end

local function mode_label()
  local m = vim.api.nvim_get_mode().mode
  if m == "n" then return "NORMAL"
  elseif m == "i" or m == "ic" then return "INSERT"
  elseif m == "v" then return "VISUAL"
  elseif m == "V" then return "V-LINE"
  elseif m == "\22" then return "V-BLOCK"
  elseif m == "c" then return "COMMAND"
  elseif m == "R" then return "REPLACE"
  else return m
  end
end

local function format_time(ms)
  local secs = math.floor(ms / 1000)
  local mins = math.floor(secs / 60)
  local rem = secs % 60
  return string.format("%02d:%02d", mins, rem)
end

local function active_elapsed_ms()
  local now = state.pause_start_hrtime or uv.hrtime()
  return math.max(0, (state.base_elapsed_ms or 0) + ((now - state.start_hrtime) / 1e6) - (state.paused_total_ms or 0))
end

local function task_elapsed_ms()
  local now = state.pause_start_hrtime or uv.hrtime()
  return math.max(0, ((now - state.task_start_hrtime) / 1e6) - (state.task_paused_ms or 0))
end

local function pause_rush_timer()
  if not state.pause_start_hrtime then
    state.pause_start_hrtime = uv.hrtime()
  end
end

local function resume_rush_timer()
  if state.pause_start_hrtime then
    local delta = (uv.hrtime() - state.pause_start_hrtime) / 1e6
    state.paused_total_ms = (state.paused_total_ms or 0) + delta
    state.task_paused_ms = (state.task_paused_ms or 0) + delta
    state.pause_start_hrtime = nil
  end
end

local function rush_remaining_ms()
  if is_per_task_timer then
    return math.max(0, duration_ms - task_elapsed_ms())
  end
  return math.max(0, duration_ms - active_elapsed_ms())
end

local function render_countdown_bar(rem_ms, total_ms, width)
  local ratio = 0
  if total_ms > 0 then
    ratio = math.max(0, math.min(1, rem_ms / total_ms))
  end
  local filled = math.floor(ratio * width + 0.5)
  return "[" .. string.rep("█", filled) .. string.rep("░", width - filled) .. "]"
end

local function compute_medal(keys, par)
  if is_exam then
    local total = math.max(1, #exercises)
    if state.tasks_cleared >= total and state.skips == 0 then
      return "gold"
    elseif state.tasks_cleared >= math.ceil(total * 0.7) then
      return "silver"
    elseif state.tasks_cleared >= 1 then
      return "bronze"
    else
      return ""
    end
  end
  if is_rush then
    if state.score >= 1500 or state.tasks_cleared >= 8 then
      return "gold"
    elseif state.score >= 700 or state.tasks_cleared >= 4 then
      return "silver"
    elseif state.tasks_cleared >= 1 then
      return "bronze"
    else
      return ""
    end
  end
  if not par or par <= 0 then return "gold" end
  local mult = prac_cfg.par_multiplier or 1.0
  if mult <= 0 then mult = 1.0 end
  local eff_par = math.max(1, math.floor(par * mult + 0.5))
  if keys <= eff_par then
    return "gold"
  elseif keys <= math.ceil(eff_par * 1.4) then
    return "silver"
  else
    return "bronze"
  end
end

local function build_game_checkpoint(advance_next)
  if not is_rush or state.completed then
    return nil
  end
  local save_pos = state.deck_pos
  if advance_next and save_pos < #state.deck then
    save_pos = save_pos + 1
  end
  if state.tasks_cleared <= 0 and save_pos <= 1 then
    return nil
  end
  local deck_ids = {}
  for _, eidx in ipairs(state.deck) do
    table.insert(deck_ids, task_key(eidx))
  end
  local cleared_ids = {}
  for _, eidx in ipairs(state.deck) do
    local tid = task_key(eidx)
    if state.cleared_map[tid] then
      table.insert(cleared_ids, tid)
    end
  end
  return {
    deck = deck_ids,
    deck_pos = save_pos,
    cleared_ids = cleared_ids,
    score = state.score,
    tasks_cleared = state.tasks_cleared,
    perfect_clears = state.perfect_clears,
    combo = state.combo,
    max_combo = state.max_combo,
    skips = state.skips,
    keystrokes = state.total_keys,
    elapsed_ms = math.floor(state.elapsed_ms),
  }
end

local function save_result(aborted, advance_checkpoint)
  if not result_path or result_path == "" then return end
  if state.saved_result and not state.completed then return end
  if not state.completed then
    state.elapsed_ms = active_elapsed_ms()
  end
  local total_par = effective_total_par()
  local medal = ""
  if state.completed or (is_rush and state.tasks_cleared > 0) then
    medal = compute_medal(state.total_keys, total_par)
  end
  local cp = build_game_checkpoint(advance_checkpoint == true or (state.step_passed == true))
  local payload = {
    id = spec.id or "",
    mode = spec.mode or "tutor",
    completed = state.completed,
    aborted = aborted and not state.completed,
    start_exercise = state.start_exercise,
    exercises_completed = is_rush and state.tasks_cleared or state.exercises_completed,
    exercises_total = #exercises,
    score = state.score,
    tasks_cleared = state.tasks_cleared,
    session_cleared = state.session_cleared,
    perfect_clears = state.perfect_clears,
    max_combo = state.max_combo,
    skips = state.skips,
    keystrokes = state.total_keys,
    par_keys = total_par,
    elapsed_ms = math.floor(state.elapsed_ms),
    medal = medal,
    arrow_warnings = state.arrow_warnings,
    recent_keys = state.recent_keys,
    checkpoint = cp,
  }
  write_file(result_path, vim.json.encode(payload))
  state.saved_result = true
  if is_rush then
    debug_log(string.format("saved result mode=%s completed=%s score=%d cleared=%d session=%d max_combo=%d keys=%d medal=%s cp_pos=%s",
      tostring(payload.mode), tostring(payload.completed), payload.score, payload.tasks_cleared,
      payload.session_cleared, payload.max_combo, payload.keystrokes, tostring(payload.medal),
      cp and tostring(cp.deck_pos) or "none"))
  else
    debug_log(string.format("saved result mode=%s completed=%s exercises=%d/%d start=%d keys=%d par=%d medal=%s",
      tostring(payload.mode), tostring(payload.completed), payload.exercises_completed, payload.exercises_total,
      payload.start_exercise, payload.keystrokes, payload.par_keys, tostring(payload.medal)))
  end
end

local function render_targets()
  vim.api.nvim_buf_clear_namespace(edit_buf, ns_target, 0, -1)
  local ex = current_ex()
  if not ex then return end

  local v = ex.validation

  -- Always draw exact cursor target markers for cursor / cursor_sequence tasks (even in Rush/Exam!)
  if v and (v.type == "cursor" or v.type == "cursor_sequence") then
    local target = nil
    local tag = L.target_tag
    if v.type == "cursor" and v.expected_cursor then
      target = v.expected_cursor
    elseif v.type == "cursor_sequence" and v.target_positions then
      target = v.target_positions[state.target_index]
      tag = string.format(" ◄ %s %d/%d ", L.target_progress, state.target_index, #v.target_positions)
    end
    if not target then return end
    local row0 = target.row - 1
    local line = vim.api.nvim_buf_get_lines(edit_buf, row0, row0 + 1, false)[1]
    if not line then return end
    local col = math.max(0, target.col)
    local end_col = math.min(col + 1, #line)
    if col < #line then
      vim.api.nvim_buf_set_extmark(edit_buf, ns_target, row0, col, {
        end_col = end_col,
        hl_group = "VimOpsTarget",
        priority = 200,
      })
    end
    vim.api.nvim_buf_set_extmark(edit_buf, ns_target, row0, 0, {
      virt_text = { { tag, "VimOpsTargetTag" } },
      virt_text_pos = "eol",
    })
    return
  end

  -- Row beacon for text/checklist/register/mark/splits Rush & Exam tasks (hidden when Hints are OFF!)
  if is_rush and state.show_hint and ex.highlight_row and ex.highlight_row >= 1 then
    local line_count = vim.api.nvim_buf_line_count(edit_buf)
    if ex.highlight_row <= line_count then
      local tag = L.rush_fix_tag
      if ex.tip_keys and ex.tip_keys ~= "" then
        tag = string.format(" ◄ %s (%s) ", L.tip_label, ex.tip_keys)
      end
      vim.api.nvim_buf_set_extmark(edit_buf, ns_target, ex.highlight_row - 1, 0, {
        virt_text = { { tag, "VimOpsTargetTag" } },
        virt_text_pos = "eol",
      })
    end
  end
end

local function render_hud()
  if not vim.api.nvim_buf_is_valid(hud_buf) then return end
  local ex = current_ex()

  if not state.completed then
    state.elapsed_ms = active_elapsed_ms()
  end

  local line1, line2, line3, line4, line5
  local badge_hl = is_rush and "VimOpsModeGame" or "VimOpsHeader"
  local line3_hl = "VimOpsStats"

  if is_rush then
    local mode_badge = is_exam and L.mode_exam or L.mode_rush
    local progress_tag = is_exam and string.format("  [%d/%d]", state.deck_pos, #exercises) or ""
    local heading = (ex.title and ex.title ~= "" and ex.title ~= ex.objective) and ex.title or (spec.title or "")
    local id_tag = (ex.id and ex.id ~= "") and ("  [#" .. ex.id .. "]") or ""

    line1 = string.format(" [%s]  %s%s%s ", mode_badge, heading, progress_tag, id_tag)
    line2 = string.format(" %s: %s", L.goal, ex.objective or "")

    if vim.api.nvim_win_is_valid(hud_win) then
      local pack_lbl = (spec.title and spec.title ~= "") and ("  •  " .. spec.title) or ""
      local id_lbl = (ex.id and ex.id ~= "") and ("  •  ID: " .. ex.id) or ""
      local sl = (" VimOps HUD" .. pack_lbl .. id_lbl .. " "):gsub("%%", "%%%%")
      vim.wo[hud_win].statusline = sl
    end

    local recent_str = table.concat(state.recent_keys, " ")
    if recent_str == "" then recent_str = "-" end

    local combo_badge = state.combo >= 3 and string.format("x%d 🔥", state.combo) or string.format("x%d", state.combo)
    local stat_parts = {}
    if is_per_task_timer then
      local rem_ms = state.completed and 0 or rush_remaining_ms()
      local rem_sec = math.ceil(rem_ms / 1000)
      local bar = render_countdown_bar(rem_ms, duration_ms, 10)
      if rem_sec <= 10 and not state.completed then
        line3_hl = "VimOpsWarn"
      end
      table.insert(stat_parts, string.format("⏱ %s %2ds %s (%s)", L.task_time_label, rem_sec, bar, format_time(state.elapsed_ms)))
    elseif is_timed then
      local rem_ms = state.completed and 0 or rush_remaining_ms()
      local rem_sec = math.ceil(rem_ms / 1000)
      local bar = render_countdown_bar(rem_ms, duration_ms, 12)
      if rem_sec <= 10 and not state.completed then
        line3_hl = "VimOpsWarn"
      end
      table.insert(stat_parts, string.format("⏱ %2ds %s", rem_sec, bar))
      table.insert(stat_parts, string.format("%s: %s", L.task_time_label, format_time(task_elapsed_ms())))
    else
      table.insert(stat_parts, string.format("⏱ %s (%s: %s)", format_time(state.elapsed_ms), L.task_time_label, format_time(task_elapsed_ms())))
    end
    table.insert(stat_parts, string.format("Score: %d", state.score))
    if is_exam then
      table.insert(stat_parts, string.format("Cleared: %d/%d", state.tasks_cleared, #exercises))
    else
      table.insert(stat_parts, string.format("Cleared: %d", state.tasks_cleared))
    end
    table.insert(stat_parts, string.format("Combo: %s", combo_badge))
    table.insert(stat_parts, string.format("%s: %d/%d", L.keys, state.ex_keys, ex.par_keys or 0))
    if ex.validation and ex.validation.type == "config_semantic" then
      local total_c = (ex.validation.assertions and #ex.validation.assertions) or 0
      local pass_c = (state.last_val_report and state.last_val_report.passed_count) or 0
      table.insert(stat_parts, string.format("Checks: %d/%d", pass_c, total_c))
    end
    if bool_opt(prac_cfg.show_keystrokes, true) then
      table.insert(stat_parts, string.format("%s: %s", L.recent, recent_str))
    end
    line3 = " " .. table.concat(stat_parts, "  |  ")
    local hint_state = state.show_hint and L.hint_on or L.hint_off
    local rush_ctrl_tpl = (ex.validation and ex.validation.type == "config_semantic") and L.controls_rush_config or L.controls_rush
    line4 = " " .. string.format(rush_ctrl_tpl, hint_state)
  else
    local ex_tag = ""
    if #exercises > 1 then
      ex_tag = string.format("  [%s %d/%d]", L.exercise_label, state.ex_idx, #exercises)
    end
    local help_str = (spec.help_ref and spec.help_ref ~= "") and ("  [" .. spec.help_ref .. "]") or ""
    line1 = string.format(" [%s]  %s%s%s ", L.mode_tutor, spec.title or "", ex_tag, help_str)
    line2 = string.format(" %s: %s", L.goal, ex.objective or "")

    local recent_str = table.concat(state.recent_keys, " ")
    if recent_str == "" then recent_str = "-" end

    local progress_str = ""
    if ex.validation and ex.validation.type == "cursor_sequence" and ex.validation.target_positions then
      local done_cnt = math.min(state.target_index - 1, #ex.validation.target_positions)
      if state.step_passed or state.completed then done_cnt = #ex.validation.target_positions end
      progress_str = string.format("  |  %s: %d/%d", L.target_progress, done_cnt, #ex.validation.target_positions)
    elseif ex.validation and ex.validation.type == "config_semantic" then
      local total_c = (ex.validation.assertions and #ex.validation.assertions) or 0
      local pass_c = (state.last_val_report and state.last_val_report.passed_count) or 0
      progress_str = string.format("  |  Checks: %d/%d", pass_c, total_c)
    end

    local key_stat = string.format("%s: %d / %s: %d", L.keys, state.ex_keys, L.par, ex.par_keys or 0)
    if #exercises > 1 then
      key_stat = key_stat .. string.format(" (%s: %d/%d)", L.total, state.total_keys, effective_total_par())
    end

    local stat_parts = { key_stat }
    if bool_opt(prac_cfg.show_timer, true) then
      table.insert(stat_parts, string.format("%s: %s", L.time, format_time(state.elapsed_ms)))
    end
    table.insert(stat_parts, string.format("Mode: %s%s", mode_label(), progress_str))
    if bool_opt(prac_cfg.show_keystrokes, true) then
      table.insert(stat_parts, string.format("%s: %s", L.recent, recent_str))
    end
    line3 = " " .. table.concat(stat_parts, "  |  ")

    local ctrl = L.controls
    if ex.validation and ex.validation.type == "cursor_sequence" then
      ctrl = L.controls_motion
    elseif ex.validation and ex.validation.type == "config_semantic" then
      ctrl = L.controls_config
    end
    line4 = " " .. ctrl
  end

  line5 = ""
  local line5_hl = state.status_hl
  if state.val_checking or (state.status_msg ~= "" and (state.status_hl == "VimOpsWarn" or state.status_hl == "VimOpsPass")) then
    line5 = " " .. state.status_msg
  elseif state.show_hint and ex.hint and ex.hint ~= "" then
    line5 = string.format(" %s: %s", L.hint_label, ex.hint)
    line5_hl = "VimOpsHint"
  elseif state.status_msg ~= "" then
    line5 = " " .. state.status_msg
  end

  local lines = {
    sanitize_single_line(line1),
    sanitize_single_line(line2),
    sanitize_single_line(line3),
    sanitize_single_line(line4),
    sanitize_single_line(line5),
  }

  vim.bo[hud_buf].modifiable = true
  vim.api.nvim_buf_set_lines(hud_buf, 0, -1, false, lines)
  vim.bo[hud_buf].modifiable = false

  vim.api.nvim_buf_clear_namespace(hud_buf, ns_hud, 0, -1)
  vim.api.nvim_buf_add_highlight(hud_buf, ns_hud, badge_hl, 0, 0, -1)
  vim.api.nvim_buf_add_highlight(hud_buf, ns_hud, "VimOpsGoal", 1, 0, -1)
  vim.api.nvim_buf_add_highlight(hud_buf, ns_hud, line3_hl, 2, 0, -1)
  vim.api.nvim_buf_add_highlight(hud_buf, ns_hud, "VimOpsMuted", 3, 0, -1)
  if line5 ~= "" then
    vim.api.nvim_buf_add_highlight(hud_buf, ns_hud, line5_hl, 4, 0, -1)
  end
end

local function close_preview()
  if state.preview_win and vim.api.nvim_win_is_valid(state.preview_win) then
    pcall(vim.api.nvim_win_close, state.preview_win, true)
  end
  state.preview_win = nil
  state.preview_buf = nil
end

local function toggle_preview()
  if state.preview_win and vim.api.nvim_win_is_valid(state.preview_win) then
    close_preview()
    return
  end
  local ex = current_ex()
  local v = ex and ex.validation
  if not v then return end

  local display = {}
  local hls = {}
  local cur_lines = vim.api.nvim_buf_get_lines(edit_buf, 0, -1, false)
  local full_text = table.concat(cur_lines, "\n")

  if v.expected_lines and #v.expected_lines > 0 then
    for i, exp in ipairs(v.expected_lines) do
      local cur = cur_lines[i] or ""
      local ok = (cur == exp) or (cur:gsub("%s+$", "") == exp:gsub("%s+$", ""))
      local prefix = ok and " ✓ " or " ✗ "
      table.insert(display, string.format("%s%2d | %s", prefix, i, exp))
      table.insert(hls, ok and "VimOpsDiffOk" or "VimOpsDiffBad")
    end
  elseif v.type == "checklist" and v.checklist then
    for _, rule in ipairs(v.checklist) do
      local ok = true
      if rule.must_contain then
        for _, needle in ipairs(rule.must_contain) do
          if not full_text:find(needle, 1, true) then ok = false end
        end
      end
      if rule.must_not_contain then
        for _, needle in ipairs(rule.must_not_contain) do
          if full_text:find(needle, 1, true) then ok = false end
        end
      end
      local prefix = ok and " ✓ " or " ✗ "
      table.insert(display, prefix .. (rule.label or ""))
      table.insert(hls, ok and "VimOpsDiffOk" or "VimOpsDiffBad")
    end
  else
    return
  end

  local width = math.min(math.max(54, vim.o.columns - 12), 86)
  local height = math.min(#display + 2, math.max(5, vim.o.lines - 14))
  local buf = vim.api.nvim_create_buf(false, true)
  vim.api.nvim_buf_set_lines(buf, 0, -1, false, display)
  vim.bo[buf].modifiable = false
  vim.bo[buf].bufhidden = "wipe"
  vim.bo[buf].buflisted = false

  for i, hl in ipairs(hls) do
    vim.api.nvim_buf_add_highlight(buf, ns_preview, hl, i - 1, 0, 4)
  end

  local win = vim.api.nvim_open_win(buf, false, {
    relative = "editor",
    width = width,
    height = height,
    row = math.max(8, math.floor((vim.o.lines - height) / 2)),
    col = math.max(2, math.floor((vim.o.columns - width) / 2)),
    style = "minimal",
    border = "rounded",
    title = L.expected_title,
    title_pos = "center",
  })
  vim.wo[win].winhighlight = "FloatBorder:VimOpsBorder"
  state.preview_win = win
  state.preview_buf = buf
end

local function close_modal()
  if state.modal_win and vim.api.nvim_win_is_valid(state.modal_win) then
    pcall(vim.api.nvim_win_close, state.modal_win, true)
  end
  state.modal_win = nil
  state.modal_buf = nil
end

local reset_current_exercise
local restart_all_exercises

local finish_rush_session

local function advance_rush_task()
  close_modal()
  close_preview()
  resume_rush_timer()
  local prev_idx = state.ex_idx
  state.deck_pos = state.deck_pos + 1
  if state.deck_pos > #state.deck then
    if is_exam then
      finish_rush_session()
      return
    end
    state.deck = build_deck(prev_idx)
    state.deck_pos = 1
  end
  state.ex_idx = state.deck[state.deck_pos]
  state.recent_keys = {}
  state.status_msg = ""
  setup_current_exercise()
  render_targets()
  render_hud()
end

local function go_prev_rush_task()
  if state.deck_pos <= 1 then
    state.status_msg = string.format(L.prev_at_first, #state.deck)
    state.status_hl = "VimOpsMuted"
    render_hud()
    return
  end
  close_modal()
  close_preview()
  resume_rush_timer()
  state.deck_pos = state.deck_pos - 1
  state.ex_idx = state.deck[state.deck_pos]
  state.recent_keys = {}
  state.status_msg = string.format(L.prev_returned, state.deck_pos, #state.deck)
  state.status_hl = "VimOpsStats"
  setup_current_exercise()
  render_targets()
  render_hud()
end

local function redo_current_rush_task()
  close_modal()
  close_preview()
  resume_rush_timer()
  state.recent_keys = {}
  state.status_msg = string.format(L.redo_current, state.deck_pos, #state.deck)
  state.status_hl = "VimOpsStats"
  setup_current_exercise()
  render_targets()
  render_hud()
end

local function open_rush_step_modal(gained, earned_combo, is_perfect, par, keys_used, is_redo, is_improved)
  close_preview()
  pcall(vim.cmd, "redraw")

  local title
  if is_redo then
    if is_improved then
      title = string.format(L.rush_step_improved_title, gained, keys_used, par)
    else
      title = string.format(L.rush_step_redo_title, keys_used, par)
    end
  else
    title = is_perfect
      and string.format(L.rush_step_perfect_title, gained, earned_combo)
      or string.format(L.rush_step_clear_title, gained, earned_combo)
  end

  local next_combo_badge = state.combo >= 3 and string.format("x%d 🔥", state.combo) or string.format("x%d", state.combo)
  local cleared_str = is_exam
    and string.format("%d/%d", state.tasks_cleared, #exercises)
    or tostring(state.tasks_cleared)

  local timer_str = L.rush_step_paused
  if is_timed then
    local rem_sec = math.ceil(rush_remaining_ms() / 1000)
    timer_str = string.format("%s (%ds)", L.rush_step_paused, rem_sec)
  end

  local lines = {
    string.format("  %s: %d/%d  •  %s: %s  •  Score: %d  •  %s: %s  •  Combo: %s  •  %s",
      L.keys, keys_used, par, L.task_time_label, format_time(task_elapsed_ms()), state.score, L.rush_cleared, cleared_str, next_combo_badge, timer_str),
    "",
    "  " .. L.rush_step_hint,
  }

  -- Dock strictly inside top HUD zone (row = 0, total 5 rows <= hud_h + statusline)
  -- so 0% of the edited task buffer is covered and user can inspect their finished YAML/code!
  local max_line_w = 0
  for _, ln in ipairs(lines) do
    local lw = vim.fn.strdisplaywidth(ln)
    if lw > max_line_w then max_line_w = lw end
  end
  local width = math.min(math.max(60, max_line_w + 4), math.max(40, vim.o.columns - 4))
  local height = #lines
  local col = math.max(1, math.floor((vim.o.columns - width) / 2))

  local buf = vim.api.nvim_create_buf(false, true)
  vim.api.nvim_buf_set_lines(buf, 0, -1, false, lines)
  vim.bo[buf].modifiable = false
  vim.bo[buf].bufhidden = "wipe"
  vim.bo[buf].buflisted = false

  local win = vim.api.nvim_open_win(buf, true, {
    relative = "editor",
    width = width,
    height = height,
    row = 0,
    col = col,
    style = "minimal",
    border = "rounded",
    title = title,
    title_pos = "center",
  })
  vim.wo[win].winhighlight = "FloatBorder:VimOpsPassBorder"
  vim.api.nvim_buf_add_highlight(buf, ns_hud, "VimOpsStats", 0, 0, -1)
  vim.api.nvim_buf_add_highlight(buf, ns_hud, "VimOpsHint", 2, 0, -1)

  state.modal_win = win
  state.modal_buf = buf

  local function scroll_edit(cmd)
    if vim.api.nvim_win_is_valid(edit_win) then
      vim.api.nvim_win_call(edit_win, function()
        pcall(vim.cmd, "normal! " .. cmd)
      end)
    end
  end

  vim.keymap.set("n", "<CR>", advance_rush_task, { buffer = buf, silent = true })
  vim.keymap.set("n", "<Space>", advance_rush_task, { buffer = buf, silent = true })
  vim.keymap.set("n", "n", advance_rush_task, { buffer = buf, silent = true })
  vim.keymap.set("n", "r", redo_current_rush_task, { buffer = buf, silent = true })
  vim.keymap.set("n", "p", go_prev_rush_task, { buffer = buf, silent = true })
  vim.keymap.set("n", "b", go_prev_rush_task, { buffer = buf, silent = true })
  vim.keymap.set("n", "j", function() scroll_edit("\5") end, { buffer = buf, silent = true })
  vim.keymap.set("n", "<Down>", function() scroll_edit("\5") end, { buffer = buf, silent = true })
  vim.keymap.set("n", "k", function() scroll_edit("\25") end, { buffer = buf, silent = true })
  vim.keymap.set("n", "<Up>", function() scroll_edit("\25") end, { buffer = buf, silent = true })
  vim.keymap.set("n", "<C-d>", function() scroll_edit("\4") end, { buffer = buf, silent = true })
  vim.keymap.set("n", "<C-u>", function() scroll_edit("\21") end, { buffer = buf, silent = true })
  vim.keymap.set("n", "g", function() scroll_edit("gg") end, { buffer = buf, silent = true })
  vim.keymap.set("n", "G", function() scroll_edit("G") end, { buffer = buf, silent = true })
  vim.keymap.set("n", "q", function()
    close_modal()
    resume_rush_timer()
    save_result(false, true)
    vim.cmd("qa!")
  end, { buffer = buf, silent = true })
end

local function go_prev_exercise()
  if state.ex_idx <= 1 then
    state.status_msg = string.format(L.prev_at_first, #exercises)
    state.status_hl = "VimOpsMuted"
    render_hud()
    return
  end
  close_modal()
  close_preview()
  if not state.step_passed then
    state.total_keys = math.max(0, state.total_keys - state.ex_keys)
  end
  state.ex_idx = state.ex_idx - 1
  local prev_keys = state.ex_key_history[state.ex_idx]
  if prev_keys and prev_keys > 0 then
    state.total_keys = math.max(0, state.total_keys - prev_keys)
    state.ex_key_history[state.ex_idx] = nil
  end
  state.show_hint = false
  state.recent_keys = {}
  state.status_msg = string.format(L.prev_returned, state.ex_idx, #exercises)
  state.status_hl = "VimOpsStats"
  setup_current_exercise()
  render_targets()
  render_hud()
end

local function advance_to_next_exercise()
  close_modal()
  close_preview()
  state.ex_idx = state.ex_idx + 1
  state.show_hint = false
  state.status_msg = ""
  setup_current_exercise()
  render_targets()
  render_hud()
end

local function open_step_modal()
  close_preview()
  pcall(vim.cmd, "redraw")
  local ex = current_ex()
  local next_idx = state.ex_idx + 1
  local title = string.format(L.step_passed_title, state.ex_idx, #exercises)
  local hint = string.format(L.step_passed_hint, next_idx, #exercises)
  local medal = compute_medal(state.ex_keys, ex.par_keys)
  local medal_txt = L.bronze
  if medal == "gold" then medal_txt = L.gold
  elseif medal == "silver" then medal_txt = L.silver end

  local lines = {
    "",
    "  " .. medal_txt,
    "",
    string.format("  %s: %d   (%s: %d)", L.keys, state.ex_keys, L.par, ex.par_keys or 0),
    string.format("  %s: %s", L.time, format_time(state.elapsed_ms)),
    "",
    "  " .. hint,
    "",
  }

  local width = 62
  local height = #lines
  local buf = vim.api.nvim_create_buf(false, true)
  vim.api.nvim_buf_set_lines(buf, 0, -1, false, lines)
  vim.bo[buf].modifiable = false
  vim.bo[buf].bufhidden = "wipe"
  vim.bo[buf].buflisted = false

  local win = vim.api.nvim_open_win(buf, true, {
    relative = "editor",
    width = width,
    height = height,
    row = math.max(2, math.floor((vim.o.lines - height) / 2)),
    col = math.max(2, math.floor((vim.o.columns - width) / 2)),
    style = "minimal",
    border = "rounded",
    title = title,
    title_pos = "center",
  })
  vim.wo[win].winhighlight = "FloatBorder:VimOpsPassBorder"
  vim.api.nvim_buf_add_highlight(buf, ns_hud, "VimOpsStats", 1, 0, -1)
  vim.api.nvim_buf_add_highlight(buf, ns_hud, "VimOpsHint", 6, 0, -1)

  state.modal_win = win
  state.modal_buf = buf

  vim.keymap.set("n", "<CR>", advance_to_next_exercise, { buffer = buf, silent = true })
  vim.keymap.set("n", "n", advance_to_next_exercise, { buffer = buf, silent = true })
  vim.keymap.set("n", "<Space>", advance_to_next_exercise, { buffer = buf, silent = true })
  vim.keymap.set("n", "r", function()
    close_modal()
    reset_current_exercise()
  end, { buffer = buf, silent = true })
  vim.keymap.set("n", "p", go_prev_exercise, { buffer = buf, silent = true })
  vim.keymap.set("n", "b", go_prev_exercise, { buffer = buf, silent = true })
  vim.keymap.set("n", "q", function()
    save_result(true)
    vim.cmd("qa!")
  end, { buffer = buf, silent = true })
end

local function open_final_modal()
  close_preview()
  pcall(vim.cmd, "redraw")
  local total_par = effective_total_par()
  local medal = compute_medal(state.total_keys, total_par)
  local medal_txt = L.bronze
  if medal == "gold" then medal_txt = L.gold
  elseif medal == "silver" then medal_txt = L.silver
  elseif medal == "" then medal_txt = "—" end

  local title = is_exam and L.exam_over_title or (is_rush and L.rush_over_title or L.passed_title)
  local lines
  if is_rush then
    lines = {
      "",
      "  " .. medal_txt,
      "",
      string.format("  %-22s %d", L.rush_score .. ":", state.score),
      string.format("  %-22s %d  (%s: %d)", L.rush_cleared .. ":", state.tasks_cleared, L.rush_perfect, state.perfect_clears),
      string.format("  %-22s x%d   |   %s: %d", L.rush_combo .. ":", state.max_combo, L.rush_skips, state.skips),
      "",
      "  " .. L.rush_over_hint,
      "",
    }
  else
    lines = {
      "",
      "  " .. medal_txt,
      "",
      string.format("  %s: %d   (%s: %d)", L.keys, state.total_keys, L.par, total_par),
      string.format("  %s: %s", L.time, format_time(state.elapsed_ms)),
      "",
      "  " .. L.passed_hint,
      "",
    }
  end

  local width = 64
  local height = #lines
  local buf = vim.api.nvim_create_buf(false, true)
  vim.api.nvim_buf_set_lines(buf, 0, -1, false, lines)
  vim.bo[buf].modifiable = false
  vim.bo[buf].bufhidden = "wipe"
  vim.bo[buf].buflisted = false

  local win = vim.api.nvim_open_win(buf, true, {
    relative = "editor",
    width = width,
    height = height,
    row = math.max(2, math.floor((vim.o.lines - height) / 2)),
    col = math.max(2, math.floor((vim.o.columns - width) / 2)),
    style = "minimal",
    border = "rounded",
    title = title,
    title_pos = "center",
  })
  vim.wo[win].winhighlight = "FloatBorder:VimOpsPassBorder"
  vim.api.nvim_buf_add_highlight(buf, ns_hud, "VimOpsStats", 1, 0, -1)
  vim.api.nvim_buf_add_highlight(buf, ns_hud, "VimOpsHint", #lines - 2, 0, -1)

  state.modal_win = win
  state.modal_buf = buf

  local function finish_and_quit()
    save_result(false)
    vim.cmd("qa!")
  end

  vim.keymap.set("n", "<CR>", finish_and_quit, { buffer = buf, silent = true })
  vim.keymap.set("n", "q", finish_and_quit, { buffer = buf, silent = true })
  vim.keymap.set("n", "<Esc>", finish_and_quit, { buffer = buf, silent = true })
  vim.keymap.set("n", "r", function()
    close_modal()
    restart_all_exercises()
  end, { buffer = buf, silent = true })
end

local function lines_match(actual, expected)
  if #actual ~= #expected then return false end
  for i = 1, #expected do
    local a = actual[i] or ""
    local e = expected[i] or ""
    if a ~= e then
      if e:match("%s$") then return false end
      if a:gsub("%s+$", "") ~= e then return false end
    end
  end
  return true
end

local function checklist_match(cur_lines, v)
  local full_text = table.concat(cur_lines, "\n")
  if v.valid_json then
    local ok = pcall(vim.json.decode, full_text)
    if not ok then
      return false, "json_invalid"
    end
  end
  if v.checklist then
    for _, rule in ipairs(v.checklist) do
      if rule.must_contain then
        for _, needle in ipairs(rule.must_contain) do
          if not full_text:find(needle, 1, true) then
            return false, nil
          end
        end
      end
      if rule.must_not_contain then
        for _, needle in ipairs(rule.must_not_contain) do
          if full_text:find(needle, 1, true) then
            return false, nil
          end
        end
      end
      if rule.must_contain_line then
        for _, exp_line in ipairs(rule.must_contain_line) do
          local found = false
          for _, actual_line in ipairs(cur_lines) do
            if actual_line == exp_line or actual_line:gsub("%s+$", "") == exp_line then
              found = true
              break
            end
          end
          if not found then
            return false, nil
          end
        end
      end
    end
  end
  return true, nil
end

finish_rush_session = function()
  if state.completed then return end
  close_modal()
  resume_rush_timer()
  state.completed = true
  state.elapsed_ms = active_elapsed_ms()
  vim.api.nvim_buf_clear_namespace(edit_buf, ns_target, 0, -1)
  save_result(false)
  render_theory_sidebar()
  render_hud()
  pcall(vim.cmd, "stopinsert")
  vim.schedule(function()
    if state.completed then
      open_final_modal()
    end
  end)
end

local function trigger_exercise_pass()
  if state.completed then return end

  -- Rush / Exam Mode: award score + combo (no duplicate farming on redo), pause timer, show top-docked confirmation popup
  if is_rush then
    if state.step_passed then return end
    state.step_passed = true
    pause_rush_timer()
    vim.api.nvim_buf_clear_namespace(edit_buf, ns_target, 0, -1)

    local ex = current_ex()
    local tid = task_key(state.ex_idx)
    local par = ex.par_keys or 0
    local keys_used = state.ex_keys
    local is_perfect = (par > 0 and keys_used <= par)
    local prev_rec = state.cleared_map[tid]
    local is_redo = is_exam and (prev_rec ~= nil)
    local is_improved = false
    local earned_combo = state.combo
    local gained = 0

    if is_redo then
      if is_perfect and not prev_rec.perfect then
        is_improved = true
        gained = 50 * earned_combo
        state.score = state.score + gained
        state.perfect_clears = state.perfect_clears + 1
        prev_rec.perfect = true
        prev_rec.score = (prev_rec.score or 0) + gained
      end
      if prev_rec.keys == 0 or keys_used < prev_rec.keys then
        prev_rec.keys = keys_used
      end
      state.status_msg = is_improved
        and string.format(L.rush_step_improved_title, gained, keys_used, par)
        or string.format(L.rush_step_redo_title, keys_used, par)
    else
      local base_pts = is_perfect and 150 or 100
      gained = base_pts * state.combo
      state.score = state.score + gained
      state.tasks_cleared = state.tasks_cleared + 1
      state.session_cleared = state.session_cleared + 1
      if is_perfect then
        state.perfect_clears = state.perfect_clears + 1
      end
      state.cleared_map[tid] = { perfect = is_perfect, keys = keys_used, score = gained }
      state.combo = math.min(5, state.combo + 1)
      if state.combo > state.max_combo then
        state.max_combo = state.combo
      end
      if is_perfect then
        state.status_msg = string.format(L.rush_flash_perfect, gained, earned_combo)
      else
        state.status_msg = string.format(L.rush_flash_clear, gained, earned_combo)
      end
    end
    state.status_hl = "VimOpsPass"

    debug_log(string.format("rush task cleared id=%s redo=%s keys=%d par=%d perfect=%s +%d score=%d next_combo=x%d",
      tostring(ex.id), tostring(is_redo), keys_used, par, tostring(is_perfect), gained, state.score, state.combo))

    -- If this was the final task of an Exam, go straight to the final Exam summary
    if is_exam and state.deck_pos >= #state.deck then
      finish_rush_session()
      return
    end

    render_theory_sidebar()
    render_hud()
    pcall(vim.cmd, "stopinsert")
    vim.schedule(function()
      if state.step_passed and not state.completed then
        open_rush_step_modal(gained, earned_combo, is_perfect, par, keys_used, is_redo, is_improved)
      end
    end)
    return
  end

  if state.step_passed then return end
  state.step_passed = true
  state.cleared_exercises[state.ex_idx] = true
  state.ex_key_history[state.ex_idx] = state.ex_keys
  state.exercises_completed = count_cleared_exercises()
  vim.api.nvim_buf_clear_namespace(edit_buf, ns_target, 0, -1)

  if state.ex_idx < #exercises then
    debug_log(string.format("exercise %d/%d passed keys=%d", state.ex_idx, #exercises, state.ex_keys))
    state.status_msg = "✓ " .. string.format(L.step_passed_title, state.ex_idx, #exercises)
    state.status_hl = "VimOpsPass"
    render_theory_sidebar()
    render_hud()
    vim.schedule(function()
      if state.step_passed and not state.completed then
        open_step_modal()
      end
    end)
  else
    state.completed = true
    state.elapsed_ms = (uv.hrtime() - state.start_hrtime) / 1e6
    state.status_msg = "✓ " .. L.passed_title
    state.status_hl = "VimOpsPass"
    save_result(false)
    render_theory_sidebar()
    render_hud()
    vim.schedule(function()
      if state.completed then
        open_final_modal()
      end
    end)
  end
end

local function render_semantic_diag_marks(rep)
  if not vim.api.nvim_buf_is_valid(edit_buf) then return end
  vim.api.nvim_buf_clear_namespace(edit_buf, ns_diag, 0, -1)
  if not rep or rep.syntax_ok then return end
  local err_line = rep.error_line or 1
  local line_count = vim.api.nvim_buf_line_count(edit_buf)
  if err_line < 1 then err_line = 1 end
  if err_line > line_count then err_line = line_count end
  local short_err = (rep.syntax_error or "syntax error"):gsub("\n", " ")
  if #short_err > 70 then
    short_err = short_err:sub(1, 67) .. "..."
  end
  vim.api.nvim_buf_set_extmark(edit_buf, ns_diag, err_line - 1, 0, {
    virt_text = { { " ◄ ⚠ " .. short_err .. " ", "VimOpsWarn" } },
    virt_text_pos = "eol",
  })
end

local function requires_explicit_external_pass(v)
  if not v or not v.external_check or v.external_check == "" then
    return false
  end
  if not bool_opt(val_cfg.strict_external, false) then
    return false
  end
  local k8s_cfg = val_cfg.k8s or {}
  local mode = k8s_cfg.mode or "off"
  return mode ~= "" and mode ~= "off"
end

local function apply_semantic_report(rep, text, tier, my_ex_idx)
  if state.completed or state.step_passed or my_ex_idx ~= state.ex_idx then return end
  local ex = current_ex()
  local v = ex and ex.validation
  if not v or v.type ~= "config_semantic" then return end

  state.last_val_report = rep
  state.last_val_text = text
  state.last_val_tier = tier
  state.val_checking = false

  render_semantic_diag_marks(rep)

  local need_full = requires_explicit_external_pass(v)

  if not rep.syntax_ok then
    state.status_msg = string.format(L.config_yaml_err, rep.error_line or 1, sanitize_single_line(rep.syntax_error, 140))
    state.status_hl = "VimOpsWarn"
  elseif rep.external and not rep.external.passed and not rep.external.skipped then
    state.status_msg = string.format(L.config_ext_fail, sanitize_single_line(rep.external.tool or rep.external.mode or "cli", 40), sanitize_single_line(rep.external.message, 140))
    state.status_hl = "VimOpsWarn"
  elseif rep.external and rep.external.skipped and tier == "full" and not rep.passed then
    state.status_msg = string.format(L.config_ext_skip, sanitize_single_line(rep.external.message, 120))
    state.status_hl = "VimOpsWarn"
  elseif rep.passed then
    if need_full and tier ~= "full" then
      state.status_msg = L.config_need_full
      state.status_hl = "VimOpsStats"
    elseif rep.external and rep.external.skipped and tier == "full" then
      state.status_msg = string.format(L.config_ext_skip, sanitize_single_line(rep.external.message, 120))
      state.status_hl = "VimOpsStats"
    else
      state.status_msg = ""
    end
  else
    -- Show first failing assertion cleanly if invoked explicitly with full tier
    if tier == "full" and rep.assertions then
      for _, a in ipairs(rep.assertions) do
        if not a.passed then
          local msg = "✗ " .. sanitize_single_line(a.label, 120)
          if a.detail and a.detail ~= "" then
            msg = msg .. " (" .. sanitize_single_line(a.detail, 120) .. ")"
          end
          state.status_msg = msg
          state.status_hl = "VimOpsWarn"
          break
        end
      end
    elseif state.status_hl == "VimOpsWarn" then
      state.status_msg = ""
    end
  end

  render_theory_sidebar()
  render_hud()

  local cur_mode = vim.api.nvim_get_mode().mode
  if rep.passed and (not v.require_normal or cur_mode == "n") then
    if not need_full or tier == "full" then
      trigger_exercise_pass()
    end
  end
end

local function schedule_semantic_validation(tier, force)
  if state.completed or state.step_passed or state.ignore_keys then return end
  local ex = current_ex()
  local v = ex and ex.validation
  if not v or v.type ~= "config_semantic" then return end

  if not vops_bin or vops_bin == "" then
    state.status_msg = L.config_bin_missing
    state.status_hl = "VimOpsWarn"
    render_hud()
    return
  end

  local cur_lines = vim.api.nvim_buf_get_lines(edit_buf, 0, -1, false)
  local text = table.concat(cur_lines, "\n")

  if not force and tier == "offline" and text == state.last_val_text and state.last_val_report then
    local need_full = requires_explicit_external_pass(v)
    local cur_mode = vim.api.nvim_get_mode().mode
    if state.last_val_report.passed and (not v.require_normal or cur_mode == "n") and (not need_full or state.last_val_tier == "full") then
      trigger_exercise_pass()
    end
    return
  end

  state.val_req_id = (state.val_req_id or 0) + 1
  local my_req = state.val_req_id
  local my_ex_idx = state.ex_idx
  stop_val_timer()

  local function launch_job()
    if my_req ~= state.val_req_id or my_ex_idx ~= state.ex_idx or state.completed or state.step_passed then
      return
    end
    if tier == "full" then
      state.val_checking = true
      state.status_msg = L.config_checking
      state.status_hl = "VimOpsHint"
      render_hud()
    end

    local stdout_chunks = {}
    local stderr_chunks = {}
    local cmd = { vops_bin, "validate", "--spec", spec_path, "--exercise", tostring(my_ex_idx), "--tier", tier }
    local job_id = vim.fn.jobstart(cmd, {
      stdout_buffered = true,
      stderr_buffered = true,
      on_stdout = function(_, data)
        if data then
          for _, chunk in ipairs(data) do
            if chunk ~= "" then table.insert(stdout_chunks, chunk) end
          end
        end
      end,
      on_stderr = function(_, data)
        if data then
          for _, chunk in ipairs(data) do
            if chunk ~= "" then table.insert(stderr_chunks, chunk) end
          end
        end
      end,
      on_exit = function(_, exit_code)
        vim.schedule(function()
          if my_req ~= state.val_req_id or my_ex_idx ~= state.ex_idx or state.completed or state.step_passed then
            return
          end
          local raw_out = table.concat(stdout_chunks, "\n")
          local ok_dec, rep = pcall(vim.json.decode, raw_out)
          if ok_dec and type(rep) == "table" then
            apply_semantic_report(rep, text, tier, my_ex_idx)
          else
            state.val_checking = false
            local err_txt = table.concat(stderr_chunks, " ")
            debug_log("vops validate failed exit=" .. tostring(exit_code) .. " stderr=" .. err_txt)
            if tier == "full" then
              state.status_msg = "⚠ validator error: " .. (err_txt ~= "" and err_txt or ("exit " .. tostring(exit_code)))
              state.status_hl = "VimOpsWarn"
              render_hud()
            end
          end
        end)
      end,
    })

    if job_id and job_id > 0 then
      vim.fn.chansend(job_id, text)
      vim.fn.chanclose(job_id, "stdin")
    else
      state.val_checking = false
      debug_log("jobstart failed for vops validate bin=" .. tostring(vops_bin))
    end
  end

  local delay = 0
  if tier == "offline" and not force then
    delay = tonumber(val_cfg.default_debounce_ms) or 150
    if delay < 20 then delay = 20 end
  end

  if delay == 0 then
    launch_job()
  else
    local t = uv.new_timer()
    if t then
      state.val_timer = t
      t:start(delay, 0, vim.schedule_wrap(function()
        stop_val_timer()
        launch_job()
      end))
    else
      launch_job()
    end
  end
end

local function check_validation()
  if state.completed or state.step_passed or state.ignore_keys then return end
  local ex = current_ex()
  local v = ex and ex.validation
  if not v then return end

  local cur_mode = vim.api.nvim_get_mode().mode
  if v.require_normal and cur_mode ~= "n" then return end

  local ok_pos, cur_pos = pcall(vim.api.nvim_win_get_cursor, edit_win)
  if not ok_pos then
    cur_pos = vim.api.nvim_win_get_cursor(0)
  end
  local cur_lines = vim.api.nvim_buf_get_lines(edit_buf, 0, -1, false)

  if v.type == "text" then
    if v.expected_lines and lines_match(cur_lines, v.expected_lines) then
      if v.valid_json then
        local ok_json = pcall(vim.json.decode, table.concat(cur_lines, "\n"))
        if not ok_json then
          state.status_msg = L.json_invalid
          state.status_hl = "VimOpsWarn"
          return
        end
      end
      trigger_exercise_pass()
    end
  elseif v.type == "checklist" then
    local ok, reason = checklist_match(cur_lines, v)
    if ok then
      trigger_exercise_pass()
    elseif reason == "json_invalid" and cur_mode == "n" then
      state.status_msg = L.json_invalid
      state.status_hl = "VimOpsWarn"
    end
  elseif v.type == "write" then
    if state.wrote_file and v.expected_lines and lines_match(cur_lines, v.expected_lines) then
      trigger_exercise_pass()
    end
  elseif v.type == "cursor" then
    local t = v.expected_cursor
    if t and cur_pos[1] == t.row and cur_pos[2] == t.col then
      trigger_exercise_pass()
    end
  elseif v.type == "text_and_cursor" then
    local t = v.expected_cursor
    if v.expected_lines and lines_match(cur_lines, v.expected_lines) and t and cur_pos[1] == t.row and cur_pos[2] == t.col then
      trigger_exercise_pass()
    end
  elseif v.type == "register" then
    local reg_val = vim.fn.getreg(v.register_name or "a") or ""
    local reg_clean = reg_val:gsub("^%s+", ""):gsub("%s+$", "")
    local exp_clean = (v.expected_reg_text or ""):gsub("^%s+", ""):gsub("%s+$", "")
    local reg_ok = (exp_clean == "" or reg_clean == exp_clean)
    local text_ok = (not v.expected_lines or #v.expected_lines == 0 or lines_match(cur_lines, v.expected_lines))
    if reg_ok and text_ok then
      trigger_exercise_pass()
    end
  elseif v.type == "mark" then
    local m = vim.api.nvim_buf_get_mark(edit_buf, v.mark_name or "a")
    local mark_ok = (m and m[1] > 0)
    if mark_ok and v.expected_mark_row and v.expected_mark_row > 0 then
      mark_ok = (m[1] == v.expected_mark_row)
    end
    local text_ok = (not v.expected_lines or #v.expected_lines == 0 or lines_match(cur_lines, v.expected_lines))
    local cur_ok = true
    if v.expected_cursor then
      cur_ok = (cur_pos[1] == v.expected_cursor.row and (v.expected_cursor.col < 0 or cur_pos[2] == v.expected_cursor.col))
    end
    if mark_ok and text_ok and cur_ok then
      trigger_exercise_pass()
    end
  elseif v.type == "splits" then
    local min_w = v.min_windows or 2
    local text_ok = (not v.expected_lines or #v.expected_lines == 0 or lines_match(cur_lines, v.expected_lines))
    if count_practice_windows() >= min_w and text_ok then
      trigger_exercise_pass()
    end
  elseif v.type == "multi_buffer" then
    local ok = true
    if v.expected_lines and #v.expected_lines > 0 then
      ok = lines_match(cur_lines, v.expected_lines)
    end
    if ok then
      for _, eb in ipairs(state.extra_bufs) do
        if eb.expected_lines and #eb.expected_lines > 0 and vim.api.nvim_buf_is_valid(eb.buf) then
          local eb_lines = vim.api.nvim_buf_get_lines(eb.buf, 0, -1, false)
          if not lines_match(eb_lines, eb.expected_lines) then
            ok = false
            break
          end
        end
      end
    end
    if ok then
      trigger_exercise_pass()
    end
  elseif v.type == "config_semantic" then
    schedule_semantic_validation("offline", false)
  elseif v.type == "cursor_sequence" then
    local list = v.target_positions or {}
    local t = list[state.target_index]
    if t and cur_pos[1] == t.row and cur_pos[2] == t.col then
      if state.target_index >= #list then
        trigger_exercise_pass()
      else
        state.target_index = state.target_index + 1
        render_targets()
        render_hud()
      end
    end
  end
end

reset_current_exercise = function()
  close_preview()
  state.total_keys = math.max(0, state.total_keys - state.ex_keys)
  state.ex_key_history[state.ex_idx] = nil
  state.recent_keys = {}
  state.status_msg = L.reset_msg
  state.status_hl = "VimOpsStats"
  setup_current_exercise()
  render_targets()
  render_hud()
end

restart_all_exercises = function()
  close_preview()
  state.deck = build_deck(nil)
  state.deck_pos = 1
  state.start_exercise = 1
  state.ex_idx = state.deck[1]
  state.ex_keys = 0
  state.total_keys = 0
  state.exercises_completed = 0
  state.cleared_exercises = {}
  state.ex_key_history = {}
  state.score = 0
  state.tasks_cleared = 0
  state.session_cleared = 0
  state.perfect_clears = 0
  state.combo = 1
  state.max_combo = 1
  state.skips = 0
  state.cleared_map = {}
  state.step_passed = false
  state.completed = false
  state.saved_result = false
  state.arrow_warnings = 0
  state.recent_keys = {}
  state.start_hrtime = uv.hrtime()
  state.base_elapsed_ms = 0
  state.elapsed_ms = 0
  state.paused_total_ms = 0
  state.pause_start_hrtime = nil
  state.task_start_hrtime = uv.hrtime()
  state.task_paused_ms = 0
  state.show_hint = is_rush and (spec.show_hints == true) or false
  state.status_msg = L.reset_msg
  state.status_hl = "VimOpsStats"
  setup_current_exercise()
  render_targets()
  render_hud()
end

-- Keystroke tracker via vim.on_key
local function format_key(k)
  local translated = vim.fn.keytrans(k)
  if translated == " " then return "<Space>" end
  return translated
end

local arrow_set = { ["<Up>"] = true, ["<Down>"] = true, ["<Left>"] = true, ["<Right>"] = true }

local function rollback_helper_keys(n)
  state.ex_keys = math.max(0, state.ex_keys - n)
  state.total_keys = math.max(0, state.total_keys - n)
  for _ = 1, n do
    if #state.recent_keys > 0 then
      table.remove(state.recent_keys)
    end
  end
end

vim.on_key(function(key, typed)
  if state.completed or state.step_passed or state.ignore_keys then return end
  if not typed or typed == "" then return end

  local name = format_key(typed)
  if name:match("Mouse") or name:match("Scroll") or name:match("Drag") or name:match("Release") then
    return
  end

  state.ex_keys = state.ex_keys + 1
  state.total_keys = state.total_keys + 1
  table.insert(state.recent_keys, name)
  if #state.recent_keys > 7 then
    table.remove(state.recent_keys, 1)
  end

  if (spec.discourage_arrows or prac_cfg.strict_no_arrows) and arrow_set[name] then
    state.arrow_warnings = state.arrow_warnings + 1
    state.status_msg = prac_cfg.strict_no_arrows and L.arrow_strict or L.arrow_warn
    state.status_hl = "VimOpsWarn"
  end

  if debug_enabled then
    debug_log("ex=" .. tostring(state.ex_idx) .. " key=" .. name .. " ex_keys=" .. tostring(state.ex_keys))
  end

  vim.schedule(function()
    if vim.api.nvim_buf_is_valid(edit_buf) then
      check_validation()
      render_hud()
    end
  end)
end, ns_keys)

-- Strict no-arrows coaching mode
if prac_cfg.strict_no_arrows then
  for _, arrow in ipairs({ "<Up>", "<Down>", "<Left>", "<Right>" }) do
    vim.keymap.set({ "n", "v", "i" }, arrow, "<Nop>", { silent = true })
  end
end

-- Idiomatic Neovim <Space> (<Leader>) helper hotkeys (Normal mode only; never counted toward Par)
vim.keymap.set("n", "<Space>", "<Nop>", { silent = true })

vim.keymap.set("n", "<leader>h", function()
  if state.completed or state.step_passed then return end
  rollback_helper_keys(2)
  state.show_hint = not state.show_hint
  if is_rush then
    if not state.show_hint then
      state.status_msg = L.hint_disabled_msg
      state.status_hl = "VimOpsMuted"
    else
      state.status_msg = ""
    end
    render_targets()
  end
  render_hud()
end, { silent = true })

vim.keymap.set("n", "<leader>d", function()
  rollback_helper_keys(2)
  toggle_preview()
  render_hud()
end, { silent = true })

vim.keymap.set("n", "<leader>t", function()
  rollback_helper_keys(2)
  toggle_theory_sidebar()
  render_hud()
end, { silent = true })

vim.keymap.set("n", "<leader>c", function()
  if state.completed or state.step_passed then return end
  rollback_helper_keys(2)
  local ex = current_ex()
  if ex and ex.validation and ex.validation.type == "config_semantic" then
    if bool_opt(val_cfg.show_diagnostics_panel, true) and vim.o.columns >= 88 then
      open_theory_sidebar()
    end
    schedule_semantic_validation("full", true)
  end
  render_hud()
end, { silent = true })

vim.keymap.set("n", "<leader>r", function()
  if state.completed or state.step_passed then return end
  rollback_helper_keys(2)
  reset_current_exercise()
end, { silent = true })

vim.keymap.set("n", "<leader>p", function()
  if state.completed or state.step_passed then return end
  rollback_helper_keys(2)
  if is_rush then
    go_prev_rush_task()
  else
    go_prev_exercise()
  end
end, { silent = true })

if is_rush then
  vim.keymap.set("n", "<leader>s", function()
    if state.completed or state.step_passed then return end
    rollback_helper_keys(2)
    state.skips = state.skips + 1
    state.combo = 1
    state.status_msg = L.rush_flash_skip
    state.status_hl = "VimOpsWarn"
    debug_log("rush skip task id=" .. tostring(current_ex().id) .. " skips=" .. tostring(state.skips))
    advance_rush_task()
  end, { silent = true })
end

-- Autocmds for live validation & clean exit
local group = vim.api.nvim_create_augroup("VimOpsGroup", { clear = true })

vim.api.nvim_create_autocmd({ "TextChanged", "TextChangedI", "CursorMoved", "CursorMovedI", "ModeChanged", "WinNew", "WinEnter", "BufEnter" }, {
  group = group,
  callback = function()
    if vim.api.nvim_buf_is_valid(edit_buf) then
      check_validation()
      render_hud()
    end
  end,
})

vim.api.nvim_create_autocmd("CmdlineLeave", {
  group = group,
  callback = function()
    vim.schedule(function()
      if vim.api.nvim_buf_is_valid(edit_buf) then
        check_validation()
        render_hud()
      end
    end)
  end,
})

vim.api.nvim_create_autocmd("BufWritePost", {
  group = group,
  buffer = edit_buf,
  callback = function()
    state.wrote_file = true
    local ex = current_ex()
    if ex and ex.validation and ex.validation.type == "config_semantic" then
      schedule_semantic_validation("full", true)
    else
      check_validation()
    end
    render_hud()
  end,
})

vim.api.nvim_create_autocmd("QuitPre", {
  group = group,
  callback = function()
    local cur_win = vim.api.nvim_get_current_win()
    if is_ui_win(cur_win) then return end

    local ex = current_ex()
    local cur_b = vim.api.nvim_win_get_buf(cur_win)
    if ex and ex.use_real_file and cur_b == edit_buf and vim.bo[edit_buf].modified and not state.completed and not state.step_passed and ex.validation.type == "write" then
      return
    end

    if count_practice_windows() <= 1 then
      if ex and ex.validation and ex.validation.type == "config_semantic" and vim.api.nvim_buf_is_valid(edit_buf) then
        vim.bo[edit_buf].modified = false
      end
      save_result(true)
      if vim.api.nvim_win_is_valid(hud_win) then
        pcall(vim.api.nvim_win_close, hud_win, true)
      end
      close_theory_sidebar()
      close_preview()
      close_modal()
    end
  end,
})

vim.api.nvim_create_autocmd("VimLeavePre", {
  group = group,
  callback = function()
    stop_val_timer()
    if not state.saved_result then
      save_result(true)
    end
  end,
})

-- Periodic timer for live clock, total countdown, and per-task countdown expiration
local timer = uv.new_timer()
if timer then
  timer:start(200, 200, vim.schedule_wrap(function()
    if state.completed or state.pause_start_hrtime or not vim.api.nvim_buf_is_valid(hud_buf) then
      return
    end
    if is_timed and rush_remaining_ms() <= 0 then
      if is_per_task_timer then
        state.skips = state.skips + 1
        state.combo = 1
        state.status_msg = L.rush_task_timeout
        state.status_hl = "VimOpsWarn"
        debug_log("per-task timer expired id=" .. tostring(current_ex().id) .. " skips=" .. tostring(state.skips))
        advance_rush_task()
      else
        finish_rush_session()
      end
      return
    end
    render_hud()
  end))
end

-- Auto-open Sidebar when terminal has room (>= 88 cols)
if vim.o.columns >= 88 then
  open_theory_sidebar()
end

-- Start Exercise / Rush Task 1!
setup_current_exercise()
render_targets()
render_hud()
