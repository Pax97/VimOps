package tests

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"vimops"
	"vimops/internal/config"
	"vimops/internal/engine"
	"vimops/internal/logger"
	"vimops/internal/model"
)

func runHeadlessNeovimWithConfig(t *testing.T, spec model.SessionSpec, cfg config.Config, log *logger.Logger, feedLua string) model.SessionResult {
	t.Helper()
	if _, err := exec.LookPath("nvim"); err != nil {
		t.Skip("nvim not installed, skipping integration test")
	}

	prep, err := engine.Prepare(vimops.EmbeddedAssets, spec, cfg, log)
	if err != nil {
		t.Fatalf("engine.Prepare failed: %v", err)
	}

	args := append([]string{"--headless"}, prep.Cmd.Args[1:]...)
	args = append(args, "-c", "lua "+feedLua+"; vim.wait(100, function() return false end)", "-c", "qa!")

	cmd := exec.Command(prep.Cmd.Path, args...)
	cmd.Dir = prep.Cmd.Dir
	cmd.Env = prep.Cmd.Env
	out, err := cmd.CombinedOutput()
	res := prep.CollectResult()
	if err != nil {
		t.Fatalf("nvim headless error: %v\noutput: %s", err, string(out))
	}
	if strings.Contains(string(out), "E5108:") || strings.Contains(string(out), "Error executing lua") {
		t.Fatalf("nvim lua runtime error:\n%s", string(out))
	}
	return res
}

func runHeadlessNeovim(t *testing.T, spec model.SessionSpec, feedLua string) model.SessionResult {
	t.Helper()
	return runHeadlessNeovimWithConfig(t, spec, config.Default(), nil, feedLua)
}

func runStepsLua(steps ...string) string {
	var b strings.Builder
	b.WriteString("local function send(s) vim.api.nvim_feedkeys(vim.api.nvim_replace_termcodes(s, true, false, true), 'tx', false); vim.wait(65, function() return false end) end\n")
	for i, s := range steps {
		b.WriteString("send(")
		b.WriteString(luaQuote(s))
		b.WriteString(")\n")
		if i < len(steps)-1 {
			b.WriteString("send('<CR>')\n")
		}
	}
	return b.String()
}

func luaQuote(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return `"` + s + `"`
}

// TestNeovimSandboxIntegration tests the Neovim Lua runtime completely independently of
// user-editable curriculum/*.json and games/*.json content files using synthetic fixtures.
func TestNeovimSandboxIntegration(t *testing.T) {
	cfg := config.Default()

	t.Run("TutorMultiExerciseAndHelperChords", func(t *testing.T) {
		lesson := model.Lesson{
			ID:       "fixture-tutor-3ex",
			Title:    model.BilingualText{EN: "Fixture Tutor", VI: "Bài học mẫu"},
			Theory:   model.BilingualText{EN: "Tutor theory", VI: "Lý thuyết mẫu"},
			HelpRef:  ":help :substitute",
			Filetype: "text",
			Keys: []model.KeyItem{
				{Keys: ":%s/a/b/g", Desc: model.BilingualText{EN: "Substitute all", VI: "Thay toàn file"}},
			},
			Exercises: []model.Exercise{
				{
					Objective:     model.BilingualText{EN: "Replace foo -> bar", VI: "Đổi foo -> bar"},
					Hint:          model.BilingualText{EN: ":%s/foo/bar/g", VI: ":%s/foo/bar/g"},
					InitialLines:  []string{"foo 1", "foo 2"},
					InitialCursor: model.CursorPos{Row: 1, Col: 0},
					Validation:    model.ValidationSpec{Type: model.ValidateText, RequireNormal: true, ExpectedLines: []string{"bar 1", "bar 2"}},
					ParKeys:       15,
				},
				{
					Objective:     model.BilingualText{EN: "Delete DEBUG lines", VI: "Xóa dòng DEBUG"},
					Hint:          model.BilingualText{EN: ":g/DEBUG/d", VI: ":g/DEBUG/d"},
					InitialLines:  []string{"INFO ok", "DEBUG noise", "WARN check"},
					InitialCursor: model.CursorPos{Row: 1, Col: 0},
					Validation:    model.ValidationSpec{Type: model.ValidateText, RequireNormal: true, ExpectedLines: []string{"INFO ok", "WARN check"}},
					ParKeys:       12,
				},
				{
					Objective:     model.BilingualText{EN: "Save file with :w", VI: "Lưu file bằng :w"},
					Hint:          model.BilingualText{EN: "cwSAVED<Esc>:w<CR>", VI: "cwSAVED<Esc>:w<CR>"},
					InitialLines:  []string{"DRAFT"},
					InitialCursor: model.CursorPos{Row: 1, Col: 0},
					Validation:    model.ValidationSpec{Type: model.ValidateWrite, RequireNormal: true, ExpectedLines: []string{"SAVED"}},
					ParKeys:       15,
				},
			},
		}

		spec := engine.LessonToSpec(lesson, model.LangVI, cfg)
		// Toggle <Space>t Sidebar, <Space>h Hint, <Space>d Diff preview, and verify helper chords do NOT inflate Par!
		// Also assert Theory section renders ABOVE the multi-exercise roadmap in the Sidebar.
		lua := `
vim.o.columns = 120
vim.api.nvim_feedkeys(vim.api.nvim_replace_termcodes("<Space>t<Space>h<Space>d<Space>d", true, false, true), "tx", false)
vim.wait(40, function() return false end)
local sb = ""
for _, b in ipairs(vim.api.nvim_list_bufs()) do
  if vim.api.nvim_buf_is_valid(b) then
    local txt = table.concat(vim.api.nvim_buf_get_lines(b, 0, -1, false), "\n")
    if txt:find("Lý thuyết mẫu", 1, true) then sb = txt; break end
  end
end
local pos_theory = sb:find("Lý thuyết mẫu", 1, true)
local pos_roadmap = sb:find("Lộ trình thực hành", 1, true)
assert(pos_theory and pos_roadmap and pos_theory < pos_roadmap, "expected Theory above Roadmap in Sidebar:\n" .. sb)
` + runStepsLua(
			":%s/foo/bar/g<CR>",
			":g/DEBUG/d<CR>",
			"cwSAVED<Esc>:w<CR>",
		)
		res := runHeadlessNeovim(t, spec, lua)
		if !res.Completed || res.ExercisesCompleted != 3 || res.ExercisesTotal != 3 {
			t.Fatalf("expected all 3 fixture tutor exercises completed, got %+v", res)
		}
		if res.Medal != model.MedalGold {
			t.Errorf("expected gold medal (helper chords should not inflate keys), got %q (keys=%d par=%d)", res.Medal, res.Keystrokes, res.ParKeys)
		}
	})

	t.Run("All10ValidatorsInExamMode", func(t *testing.T) {
		dur := 180
		shuffle := false
		examPack := model.RushPack{
			ID:             "fixture-all-validators-exam",
			Category:       "exam",
			Difficulty:     model.DiffMaster,
			Title:          model.BilingualText{EN: "All Validators Exam", VI: "Kiểm tra đủ 10 bộ chấm"},
			Description:    model.BilingualText{EN: "Synthetic validator coverage", VI: "Kiểm thử đủ 10 kiểu chấm"},
			DurationSec:    &dur,
			Shuffle:        &shuffle,
			StopOnComplete: true,
			Filetype:       "text",
			Tasks: []model.RushTask{
				{
					ID:            "val-01-text-json",
					Difficulty:    model.DiffBeginner,
					Prompt:        model.BilingualText{EN: "Fix port", VI: "Sửa port"},
					Hint:          model.BilingualText{EN: "Ctrl-a", VI: "Ctrl-a"},
					InitialLines:  []string{`{"port": 8080}`},
					InitialCursor: model.CursorPos{Row: 1, Col: 0},
					Validation:    model.ValidationSpec{Type: model.ValidateText, ValidJSON: true, RequireNormal: true, ExpectedLines: []string{`{"port": 8081}`}},
					ParKeys:       5,
				},
				{
					ID:            "val-02-checklist",
					Difficulty:    model.DiffBeginner,
					Prompt:        model.BilingualText{EN: "Enable tls", VI: "Bật tls"},
					Hint:          model.BilingualText{EN: "cwtrue", VI: "cwtrue"},
					InitialLines:  []string{"tls: false"},
					InitialCursor: model.CursorPos{Row: 1, Col: 5},
					Validation: model.ValidationSpec{
						Type:          model.ValidateChecklist,
						RequireNormal: true,
						Checklist:     []model.SessionChecklistRule{{Label: "tls true", MustContain: []string{"tls: true"}, MustNotContain: []string{"false"}}},
					},
					ParKeys: 10,
				},
				{
					ID:            "val-03-cursor",
					Difficulty:    model.DiffBeginner,
					Prompt:        model.BilingualText{EN: "Move to end", VI: "Tới cuối dòng"},
					Hint:          model.BilingualText{EN: "$", VI: "$"},
					InitialLines:  []string{"alpha beta"},
					InitialCursor: model.CursorPos{Row: 1, Col: 0},
					Validation:    model.ValidationSpec{Type: model.ValidateCursor, ExpectedCursor: &model.CursorPos{Row: 1, Col: 9}},
					ParKeys:       2,
				},
				{
					ID:            "val-04-cursor-sequence",
					Difficulty:    model.DiffIntermediate,
					Prompt:        model.BilingualText{EN: "Hit beta then gamma", VI: "Chạm beta rồi gamma"},
					Hint:          model.BilingualText{EN: "w w", VI: "w w"},
					InitialLines:  []string{"alpha beta gamma"},
					InitialCursor: model.CursorPos{Row: 1, Col: 0},
					Validation:    model.ValidationSpec{Type: model.ValidateCursorSequence, TargetPositions: []model.CursorPos{{Row: 1, Col: 6}, {Row: 1, Col: 11}}},
					ParKeys:       3,
				},
				{
					ID:            "val-05-text-and-cursor",
					Difficulty:    model.DiffIntermediate,
					Prompt:        model.BilingualText{EN: "Replace a -> X and stay on X", VI: "Đổi a -> X"},
					Hint:          model.BilingualText{EN: "rX", VI: "rX"},
					InitialLines:  []string{"abc"},
					InitialCursor: model.CursorPos{Row: 1, Col: 0},
					Validation:    model.ValidationSpec{Type: model.ValidateTextAndCursor, RequireNormal: true, ExpectedLines: []string{"Xbc"}, ExpectedCursor: &model.CursorPos{Row: 1, Col: 0}},
					ParKeys:       3,
				},
				{
					ID:            "val-06-write",
					Difficulty:    model.DiffIntermediate,
					Prompt:        model.BilingualText{EN: "Edit & write", VI: "Sửa & lưu"},
					Hint:          model.BilingualText{EN: "cwOK<Esc>:w<CR>", VI: "cwOK<Esc>:w<CR>"},
					InitialLines:  []string{"PENDING"},
					InitialCursor: model.CursorPos{Row: 1, Col: 0},
					Validation:    model.ValidationSpec{Type: model.ValidateWrite, RequireNormal: true, ExpectedLines: []string{"OK"}},
					ParKeys:       12,
				},
				{
					ID:            "val-07-register",
					Difficulty:    model.DiffAdvanced,
					Prompt:        model.BilingualText{EN: "Named + append register", VI: "Thanh ghi nối thêm"},
					Hint:          model.BilingualText{EN: "\"ayy2j\"AyyG\"ap", VI: "\"ayy2j\"AyyG\"ap"},
					InitialLines:  []string{"ONE", "skip", "TWO", "---"},
					InitialCursor: model.CursorPos{Row: 1, Col: 0},
					Validation: model.ValidationSpec{
						Type: model.ValidateRegister, RegisterName: "a", ExpectedRegText: "ONE\nTWO",
						RequireNormal: true, ExpectedLines: []string{"ONE", "skip", "TWO", "---", "ONE", "TWO"},
					},
					ParKeys: 16,
				},
				{
					ID:            "val-08-mark",
					Difficulty:    model.DiffAdvanced,
					Prompt:        model.BilingualText{EN: "Mark anchor & return", VI: "Đặt mark & quay về"},
					Hint:          model.BilingualText{EN: "jmaGcwDONE<Esc>'a", VI: "jmaGcwDONE<Esc>'a"},
					InitialLines:  []string{"hdr", "ANCHOR", "TODO"},
					InitialCursor: model.CursorPos{Row: 1, Col: 0},
					Validation: model.ValidationSpec{
						Type: model.ValidateMark, MarkName: "a", ExpectedMarkRow: 2,
						ExpectedCursor: &model.CursorPos{Row: 2, Col: -1},
						RequireNormal:  true, ExpectedLines: []string{"hdr", "ANCHOR", "DONE"},
					},
					ParKeys: 15,
				},
				{
					ID:            "val-09-splits",
					Difficulty:    model.DiffMaster,
					Prompt:        model.BilingualText{EN: "Vertical split & edit", VI: "Chia dọc & sửa"},
					Hint:          model.BilingualText{EN: "Ctrl-w v cwREADY<Esc>", VI: "Ctrl-w v cwREADY<Esc>"},
					InitialLines:  []string{"WAIT"},
					InitialCursor: model.CursorPos{Row: 1, Col: 0},
					Validation:    model.ValidationSpec{Type: model.ValidateSplits, MinWindows: 2, RequireNormal: true, ExpectedLines: []string{"READY"}},
					ParKeys:       12,
				},
				{
					ID:            "val-10-multibuffer-quickfix",
					Difficulty:    model.DiffMaster,
					Prompt:        model.BilingualText{EN: "Multi-file :vimgrep + :cdo", VI: "Sửa đa file bằng Quickfix"},
					Hint:          model.BilingualText{EN: ":vimgrep /FIXME/ *.txt<CR>:cdo s/FIXME/FIXED/g<CR>", VI: ":vimgrep /FIXME/ *.txt<CR>:cdo s/FIXME/FIXED/g<CR>"},
					InitialLines:  []string{"a: FIXME"},
					InitialCursor: model.CursorPos{Row: 1, Col: 0},
					ExtraBuffers:  []model.ExtraBuffer{{Name: "b.txt", InitialLines: []string{"b: FIXME"}, ExpectedLines: []string{"b: FIXED"}}},
					Validation:    model.ValidationSpec{Type: model.ValidateMultiBuffer, RequireNormal: true, ExpectedLines: []string{"a: FIXED"}},
					ParKeys:       50,
				},
			},
		}

		spec := engine.RushPackToSpec(examPack, examPack.DefaultRunOptions(), model.LangEN, cfg)
		lua := `
local function send(s)
  vim.api.nvim_feedkeys(vim.api.nvim_replace_termcodes(s, true, false, true), 'tx', false)
  vim.wait(65, function() return false end)
end
send('<C-a>'); send('<CR>')
send('cwtrue<Esc>'); send('<CR>')
send('$'); send('<CR>')
send('w'); send('w'); send('<CR>')
send('rX'); send('<CR>')
send('cwOK<Esc>:w<CR>'); send('<CR>')
send('"ayy2j"AyyG"ap'); send('<CR>')
send("jmaGcwDONE<Esc>'a"); send('<CR>')
send('<C-w>vcwREADY<Esc>'); send('<CR>')
send(':vimgrep /FIXME/ *.txt<CR>:cdo s/FIXME/FIXED/g<CR>')
`
		res := runHeadlessNeovim(t, spec, lua)
		if !res.Completed || res.TasksCleared != 10 || res.ExercisesTotal != 10 {
			t.Fatalf("expected all 10 validators exam to complete, got %+v", res)
		}
		if res.Medal != model.MedalGold {
			t.Errorf("expected gold medal on 10/10 exam, got %q", res.Medal)
		}
		if res.MaxCombo < 5 {
			t.Errorf("expected max_combo=5 on 10-streak exam, got %d", res.MaxCombo)
		}
	})

	t.Run("RushComboSkipTopPopupHintsAndDynamicSidebar", func(t *testing.T) {
		dur := 60
		shuffle := false
		rushPack := model.RushPack{
			ID:          "fixture-rush-ux",
			Category:    "k8s",
			Difficulty:  model.DiffIntermediate,
			Title:       model.BilingualText{EN: "Fixture Rush", VI: "Gói Rush Mẫu"},
			Description: model.BilingualText{EN: "Generic desc", VI: "Mô tả gói"},
			DurationSec: &dur,
			Shuffle:     &shuffle,
			Filetype:    "yaml",
			HelpRef:     ":help usr_10.txt",
			Tasks: []model.RushTask{
				{
					ID:              "fx-task-1",
					Title:           model.BilingualText{EN: "Task One Title", VI: "Tiêu đề Câu Một"},
					Difficulty:      model.DiffBeginner,
					RecommendedKeys: []model.KeyItem{{Keys: "KEY_ONE", Desc: model.BilingualText{EN: "Desc 1", VI: "Mô tả phím 1"}}},
					Theory:          model.BilingualText{EN: "Theory One", VI: "Lý thuyết riêng câu 1"},
					HelpRef:         ":help :substitute",
					Prompt:          model.BilingualText{EN: "Change v1 to v2", VI: "Đổi v1 thành v2"},
					TipKeys:         "SECRET_TIP_1",
					Hint:            model.BilingualText{EN: "HintOneText", VI: "GoiYCauMot"},
					HighlightRow:    1,
					InitialLines:    []string{"ver: v1"},
					InitialCursor:   model.CursorPos{Row: 1, Col: 0},
					Validation:      model.ValidationSpec{Type: model.ValidateText, RequireNormal: true, ExpectedLines: []string{"ver: v2"}},
					ParKeys:         12,
				},
				{
					ID:              "fx-task-2",
					Title:           model.BilingualText{EN: "Task Two Title", VI: "Tiêu đề Câu Hai"},
					Difficulty:      model.DiffIntermediate,
					RecommendedKeys: []model.KeyItem{{Keys: "KEY_TWO", Desc: model.BilingualText{EN: "Desc 2", VI: "Mô tả phím 2"}}},
					Theory:          model.BilingualText{EN: "Theory Two", VI: "Lý thuyết riêng câu 2"},
					HelpRef:         ":help :global",
					Prompt:          model.BilingualText{EN: "Delete line 2", VI: "Xóa dòng 2"},
					TipKeys:         "SECRET_TIP_2",
					Hint:            model.BilingualText{EN: "HintTwoText", VI: "GoiYCauHai"},
					HighlightRow:    2,
					InitialLines:    []string{"keep", "drop"},
					InitialCursor:   model.CursorPos{Row: 1, Col: 0},
					Validation:      model.ValidationSpec{Type: model.ValidateText, RequireNormal: true, ExpectedLines: []string{"keep"}},
					ParKeys:         5,
				},
				{
					ID:            "fx-task-3-skip",
					Title:         model.BilingualText{EN: "Task Three", VI: "Tiêu đề Câu Ba"},
					Difficulty:    model.DiffMaster,
					Prompt:        model.BilingualText{EN: "Skip me", VI: "Bỏ qua câu này"},
					Hint:          model.BilingualText{EN: "Skip", VI: "Skip"},
					InitialLines:  []string{"skip_me"},
					InitialCursor: model.CursorPos{Row: 1, Col: 0},
					Validation:    model.ValidationSpec{Type: model.ValidateText, RequireNormal: true, ExpectedLines: []string{"never"}},
					ParKeys:       5,
				},
				{
					ID:            "fx-task-4",
					Title:         model.BilingualText{EN: "Task Four", VI: "Tiêu đề Câu Bốn"},
					Difficulty:    model.DiffMaster,
					Prompt:        model.BilingualText{EN: "Increment 1 to 2", VI: "Tăng 1 lên 2"},
					Hint:          model.BilingualText{EN: "Ctrl-a", VI: "Ctrl-a"},
					InitialLines:  []string{"n: 1"},
					InitialCursor: model.CursorPos{Row: 1, Col: 0},
					Validation:    model.ValidationSpec{Type: model.ValidateText, RequireNormal: true, ExpectedLines: []string{"n: 2"}},
					ParKeys:       3,
				},
			},
		}

		opts := model.RushRunOptions{
			Difficulty:     model.FilterFull,
			DurationSec:    60,
			StopOnComplete: false,
			Shuffle:        false,
			ShowHints:      false, // Start with Hints OFF
		}
		spec := engine.RushPackToSpec(rushPack, opts, model.LangVI, cfg)

		lua := `
vim.o.columns = 120
local function send(s)
  vim.api.nvim_feedkeys(vim.api.nvim_replace_termcodes(s, true, false, true), 'tx', false)
  vim.wait(65, function() return false end)
end
local function buf_matching(needle)
  for _, b in ipairs(vim.api.nvim_list_bufs()) do
    if vim.api.nvim_buf_is_valid(b) then
      local txt = table.concat(vim.api.nvim_buf_get_lines(b, 0, -1, false), "\n")
      if txt:find(needle, 1, true) then return txt end
    end
  end
  return ""
end

-- 1. Verify HUD shows Task 1 Title + #ID, Hints OFF, NO tip_keys on title!
local h0 = buf_matching("Score:")
assert(h0:find("Tiêu đề Câu Một", 1, true), "missing task 1 title on HUD:\n" .. h0)
assert(h0:find("[#fx-task-1]", 1, true), "missing task 1 ID on HUD:\n" .. h0)
assert(h0:find("Gợi ý: TẮT", 1, true), "expected Hints OFF initially:\n" .. h0)
assert(not h0:find("SECRET_TIP_1", 1, true), "title banner must NOT contain tip_keys:\n" .. h0)
assert(not h0:find("GoiYCauMot", 1, true), "hint must be hidden when Hints OFF:\n" .. h0)

-- 2. Toggle Hints ON via <Space>h -> line-5 hint appears, title still clean!
send('<Space>h')
local h1 = buf_matching("Score:")
assert(h1:find("Gợi ý: BẬT", 1, true), "expected Hints ON after <Space>h:\n" .. h1)
assert(h1:find("GoiYCauMot", 1, true), "expected line-5 hint when Hints ON:\n" .. h1)
assert(not h1:find("SECRET_TIP_1", 1, true), "title banner must NEVER contain tip_keys even when Hints ON:\n" .. h1)

-- 3. Open Sidebar via <Space>t -> verify Task 1 per-task keys, theory & help_ref
send('<Space>t')
local sb1 = buf_matching("Bộ phím cho câu hiện tại")
assert(sb1:find("KEY_ONE", 1, true), "expected KEY_ONE in Sidebar:\n" .. sb1)
assert(sb1:find("Lý thuyết riêng câu 1", 1, true), "expected Task 1 theory:\n" .. sb1)
assert(sb1:find(":help :substitute", 1, true), "expected Task 1 help_ref:\n" .. sb1)

-- 4. Solve Task 1 (+150 * 1 = 150, combo -> x2), verify top-docked popup at row=0!
send('f1r2')
local cfg1 = vim.api.nvim_win_get_config(0)
assert(cfg1.relative == 'editor' and cfg1.row == 0, 'expected top-docked popup at row=0, got ' .. vim.inspect(cfg1))
send('<CR>')

-- 5. Verify Sidebar dynamically switched to Task 2 keys, theory & help_ref, and Hints stayed ON!
local sb2 = buf_matching("Bộ phím cho câu hiện tại")
assert(sb2:find("KEY_TWO", 1, true) and not sb2:find("KEY_ONE", 1, true), "Sidebar did not update to Task 2:\n" .. sb2)
assert(sb2:find("Lý thuyết riêng câu 2", 1, true), "expected Task 2 theory:\n" .. sb2)
assert(sb2:find(":help :global", 1, true), "expected Task 2 help_ref:\n" .. sb2)

-- 6. Solve Task 2 (+150 * 2 = 300, combo -> x3), press <Space> to advance
send('jdd')
send('<Space>')

-- 7. Skip Task 3 (<Space>s -> combo resets to x1, skips=1, no popup)
send('<Space>s')

-- 8. Solve Task 4 (+150 * 1 = 150)
send('<C-a>')
`
		res := runHeadlessNeovim(t, spec, lua)
		if res.TasksCleared != 3 {
			t.Fatalf("expected 3 tasks cleared, got %+v", res)
		}
		if res.Skips != 1 {
			t.Errorf("expected 1 skip, got %d", res.Skips)
		}
		if res.MaxCombo < 3 {
			t.Errorf("expected max_combo >= 3, got %d", res.MaxCombo)
		}
		if res.Score != 600 {
			t.Errorf("expected score=600 (150 + 300 + 150), got %d", res.Score)
		}
	})

	t.Run("NeovimConfigOptionsAndDebugLog", func(t *testing.T) {
		tmp := t.TempDir()
		logPath := filepath.Join(tmp, "debug.log")
		customCfg := config.Default()
		customCfg.Debug.Enabled = true
		customCfg.Debug.LogPath = logPath
		customCfg.Neovim.Number = true
		customCfg.Neovim.RelativeNumber = false
		customCfg.Neovim.TabStop = 4
		customCfg.Neovim.ShiftWidth = 4
		customCfg.Neovim.ExpandTab = false
		customCfg.Neovim.AutoIndent = true
		customCfg.Neovim.ExtraCommands = []string{"let g:vops_cfg_ok = 1"}
		customCfg.Practice.StrictNoArrows = true

		log, err := logger.New(true, logPath)
		if err != nil {
			t.Fatalf("logger.New: %v", err)
		}
		defer func() { _ = log.Close() }()

		lesson := model.Lesson{
			ID:       "fixture-cfg-check",
			Title:    model.BilingualText{EN: "Config Check", VI: "Kiểm tra cấu hình"},
			Theory:   model.BilingualText{EN: "Check opts", VI: "Kiểm tra opts"},
			HelpRef:  ":help options",
			Filetype: "text",
			Exercises: []model.Exercise{
				{
					Objective:     model.BilingualText{EN: "Change A to B", VI: "Đổi A thành B"},
					Hint:          model.BilingualText{EN: "rB", VI: "rB"},
					InitialLines:  []string{"A"},
					InitialCursor: model.CursorPos{Row: 1, Col: 0},
					Validation:    model.ValidationSpec{Type: model.ValidateText, RequireNormal: true, ExpectedLines: []string{"B"}},
					ParKeys:       3,
				},
			},
		}
		spec := engine.LessonToSpec(lesson, model.LangEN, customCfg)

		assertAndSolve := `
assert(vim.opt.number:get() == true, "number")
assert(vim.opt.relativenumber:get() == false, "relativenumber")
assert(vim.opt.tabstop:get() == 4, "tabstop")
assert(vim.opt.shiftwidth:get() == 4, "shiftwidth")
assert(vim.opt.expandtab:get() == false, "expandtab")
assert(vim.opt.autoindent:get() == true, "autoindent")
assert(vim.g.vops_cfg_ok == 1, "extra_commands")
` + runStepsLua("rB")
		res := runHeadlessNeovimWithConfig(t, spec, customCfg, log, assertAndSolve)
		if !res.Completed || res.ExercisesCompleted != 1 {
			t.Fatalf("expected fixture exercise to pass with custom config, got %+v", res)
		}

		logBytes, err := os.ReadFile(logPath)
		if err != nil {
			t.Fatalf("read debug log: %v", err)
		}
		logText := string(logBytes)
		if !strings.Contains(logText, "[GO]") || !strings.Contains(logText, "[LUA]") {
			t.Errorf("expected both [GO] and [LUA] entries in debug log, got:\n%s", logText)
		}
		if !strings.Contains(logText, "ts=4 sw=4 et=false ai=true") {
			t.Errorf("expected Neovim options logged in [LUA], got:\n%s", logText)
		}
	})

	t.Run("ConfigSemanticK8sAndVimDualScoring", func(t *testing.T) {
		tmp := t.TempDir()
		vopsBin := filepath.Join(tmp, "vops")
		buildCmd := exec.Command("go", "build", "-o", vopsBin, "./cmd/vops")
		buildCmd.Dir = ".."
		if out, err := buildCmd.CombinedOutput(); err != nil {
			t.Fatalf("build vops helper binary failed: %v\n%s", err, string(out))
		}
		t.Setenv("VOPS_BIN", vopsBin)

		customCfg := config.Default()
		customCfg.Validators.DefaultDebounceMs = 50

		lesson := model.Lesson{
			ID:       "fixture-k8s-semantic",
			Title:    model.BilingualText{EN: "K8s Semantic Fixture", VI: "Bài mẫu K8s ngữ nghĩa"},
			Theory:   model.BilingualText{EN: "Scale Deployment and harden SecurityContext", VI: "Scale Deployment và bảo mật SecurityContext"},
			HelpRef:  ":help CTRL-A",
			Filetype: "yaml",
			Keys: []model.KeyItem{
				{Keys: "3 Ctrl-a", Desc: model.BilingualText{EN: "Increment replicas by 3", VI: "Tăng replicas thêm 3"}},
			},
			Exercises: []model.Exercise{
				{
					Title:         model.BilingualText{EN: "Scale & Secure", VI: "Tăng bản sao & Bảo mật"},
					Objective:     model.BilingualText{EN: "Set replicas to 5 and runAsNonRoot to true", VI: "Đặt replicas=5 và runAsNonRoot=true"},
					Hint:          model.BilingualText{EN: "3 Ctrl-a then cw true", VI: "3 Ctrl-a rồi cw true"},
					Filetype:      "yaml",
					InitialLines:  []string{"apiVersion: apps/v1", "kind: Deployment", "metadata:", "  name: api", "spec:", "  replicas: 2", "  template:", "    spec:", "      securityContext:", "        runAsNonRoot: false"},
					InitialCursor: model.CursorPos{Row: 6, Col: 0},
					Validation: model.ValidationSpec{
						Type:          model.ValidateConfigSemantic,
						Format:        "k8s_yaml",
						RequireNormal: true,
						ExternalCheck: "k8s_dry_run_server",
						ExpectedLines: []string{"apiVersion: apps/v1", "kind: Deployment", "metadata:", "  name: api", "spec:", "  replicas: 5", "  template:", "    spec:", "      securityContext:", "        runAsNonRoot: true"},
						Assertions: []model.SemanticAssertion{
							{
								Label:    model.BilingualText{EN: "replicas == 5", VI: "replicas == 5"},
								DocMatch: &model.DocMatch{Kind: "Deployment", Name: "api"},
								Path:     "spec.replicas",
								Op:       "equals",
								Value:    5,
							},
							{
								Label:    model.BilingualText{EN: "runAsNonRoot == true", VI: "runAsNonRoot == true"},
								DocMatch: &model.DocMatch{Kind: "Deployment", Name: "api"},
								Path:     "spec.template.spec.securityContext.runAsNonRoot",
								Op:       "equals",
								Value:    true,
							},
						},
					},
					ParKeys: 16,
				},
			},
		}

		spec := engine.LessonToSpec(lesson, model.LangVI, customCfg)
		// Press <Space>c twice before editing (4 helper keys must roll back so Par=16 stays Gold!),
		// then edit with Vim (3<C-a> = 2 keys, 4jf:wcwtrue<Esc> = 12 keys -> total 14 <= 16), then press <Space>c again.
		lua := `
vim.o.columns = 120
local function send(s, wait_ms)
  vim.api.nvim_feedkeys(vim.api.nvim_replace_termcodes(s, true, false, true), 'tx', false)
  vim.wait(wait_ms or 120, function() return false end)
end
send('<Space>c', 300)
send('<Space>c', 300)
send('3<C-a>', 100)
send('4jf:wcwtrue<Esc>', 100)
send('<Space>c', 500)
`
		res := runHeadlessNeovimWithConfig(t, spec, customCfg, nil, lua)
		if !res.Completed || res.ExercisesCompleted != 1 {
			t.Fatalf("expected config_semantic exercise to complete, got %+v", res)
		}
		if res.Keystrokes > 16 || res.Medal != model.MedalGold {
			t.Errorf("expected Gold medal and <=16 keys (<Space>c must roll back helper keys), got medal=%q keys=%d par=%d", res.Medal, res.Keystrokes, res.ParKeys)
		}

		// Regression: multi-line YAML block scalar (e.g. CoreDNS Corefile) failing config_semantic
		// must render cleanly in Sidebar + HUD without `'lines' item contains newlines` Lua crash.
		mlLesson := model.Lesson{
			ID:       "fixture-multiline-yaml-diag",
			Title:    model.BilingualText{EN: "Multi-line Diag Fixture", VI: "Bài mẫu YAML nhiều dòng"},
			Theory:   model.BilingualText{EN: "Corefile line 1\nCorefile line 2", VI: "Lý thuyết dòng 1\nLý thuyết dòng 2"},
			Filetype: "yaml",
			Exercises: []model.Exercise{
				{
					Title:         model.BilingualText{EN: "Fix Corefile", VI: "Sửa Corefile"},
					Objective:     model.BilingualText{EN: "Fix cluster.wrong -> cluster.local", VI: "Đổi cluster.wrong -> cluster.local"},
					Hint:          model.BilingualText{EN: ":%s/wrong/local/g", VI: ":%s/wrong/local/g"},
					Filetype:      "yaml",
					InitialLines:  []string{"apiVersion: v1", "kind: ConfigMap", "metadata:", "  name: coredns", "data:", "  Corefile: |", "    .:53 {", "        errors", "        kubernetes cluster.wrong in-addr.arpa", "        cache 30", "    }"},
					InitialCursor: model.CursorPos{Row: 1, Col: 0},
					Validation: model.ValidationSpec{
						Type:          model.ValidateConfigSemantic,
						Format:        "k8s_yaml",
						RequireNormal: true,
						ExpectedLines: []string{"apiVersion: v1", "kind: ConfigMap", "metadata:", "  name: coredns", "data:", "  Corefile: |", "    .:53 {", "        errors", "        kubernetes cluster.local in-addr.arpa", "        cache 30", "    }"},
						Assertions: []model.SemanticAssertion{
							{
								Label: model.BilingualText{EN: "Serves cluster.local", VI: "Phục vụ cluster.local"},
								Path:  "data.Corefile",
								Op:    "contains",
								Value: "kubernetes cluster.local",
							},
						},
					},
					ParKeys: 30,
				},
			},
		}
		mlSpec := engine.LessonToSpec(mlLesson, model.LangVI, customCfg)
		mlLua := `
vim.o.columns = 120
local function send(s, wait_ms)
  vim.api.nvim_feedkeys(vim.api.nvim_replace_termcodes(s, true, false, true), 'tx', false)
  vim.wait(wait_ms or 150, function() return false end)
end
send('<Space>c', 350)
send(':%s/wrong/local/g<CR>', 150)
send('<Space>c', 350)
`
		mlRes := runHeadlessNeovimWithConfig(t, mlSpec, customCfg, nil, mlLua)
		if !mlRes.Completed || mlRes.ExercisesCompleted != 1 {
			t.Fatalf("expected multi-line Corefile config_semantic exercise to complete without Lua crash, got %+v", mlRes)
		}
	})

	t.Run("TutorPartialExitAndResume", func(t *testing.T) {
		tmp := t.TempDir()
		logPath := filepath.Join(tmp, "resume.log")
		customCfg := config.Default()
		customCfg.Debug.Enabled = true
		customCfg.Debug.LogPath = logPath

		log, err := logger.New(true, logPath)
		if err != nil {
			t.Fatalf("logger.New: %v", err)
		}
		defer func() { _ = log.Close() }()

		lesson := model.Lesson{
			ID:       "fixture-tutor-resume",
			Title:    model.BilingualText{EN: "Resume Fixture", VI: "Bài mẫu Resume"},
			Theory:   model.BilingualText{EN: "Resume theory", VI: "Lý thuyết resume"},
			HelpRef:  ":help r",
			Filetype: "text",
			Exercises: []model.Exercise{
				{
					Objective:     model.BilingualText{EN: "Change A to B", VI: "Đổi A sang B"},
					Hint:          model.BilingualText{EN: "rB", VI: "rB"},
					InitialLines:  []string{"A"},
					InitialCursor: model.CursorPos{Row: 1, Col: 0},
					Validation:    model.ValidationSpec{Type: model.ValidateText, RequireNormal: true, ExpectedLines: []string{"B"}},
					ParKeys:       4,
				},
				{
					Objective:     model.BilingualText{EN: "Change C to D", VI: "Đổi C sang D"},
					Hint:          model.BilingualText{EN: "rD", VI: "rD"},
					InitialLines:  []string{"C"},
					InitialCursor: model.CursorPos{Row: 1, Col: 0},
					Validation:    model.ValidationSpec{Type: model.ValidateText, RequireNormal: true, ExpectedLines: []string{"D"}},
					ParKeys:       4,
				},
				{
					Objective:     model.BilingualText{EN: "Change E to F", VI: "Đổi E sang F"},
					Hint:          model.BilingualText{EN: "rF", VI: "rF"},
					InitialLines:  []string{"E"},
					InitialCursor: model.CursorPos{Row: 1, Col: 0},
					Validation:    model.ValidationSpec{Type: model.ValidateText, RequireNormal: true, ExpectedLines: []string{"F"}},
					ParKeys:       4,
				},
			},
		}

		// Run 1: pass Exercise 1/3, press <CR> to enter Exercise 2/3, then :q to abort mid-lesson
		spec1 := engine.LessonToSpecAt(lesson, model.LangVI, customCfg, 1)
		res1 := runHeadlessNeovimWithConfig(t, spec1, customCfg, log, runStepsLua("rB", ":q<CR>"))
		if res1.Completed || !res1.Aborted || res1.StartExercise != 1 || res1.ExercisesCompleted != 1 || res1.ExercisesTotal != 3 {
			t.Fatalf("expected partial 1/3 abort result, got %+v", res1)
		}

		logBytes, err := os.ReadFile(logPath)
		if err != nil {
			t.Fatalf("read resume debug log: %v", err)
		}
		if !strings.Contains(string(logBytes), "exercises=1/3 start=1") {
			t.Errorf("expected Tutor debug log with exercises=1/3 start=1, got:\n%s", string(logBytes))
		}

		// Run 2: resume directly at Exercise 2/3 and complete Ex 2 & Ex 3!
		spec2 := engine.LessonToSpecAt(lesson, model.LangVI, customCfg, 2)
		res2 := runHeadlessNeovimWithConfig(t, spec2, customCfg, log, runStepsLua("rD", "rF"))
		if !res2.Completed || res2.StartExercise != 2 || res2.ExercisesCompleted != 3 || res2.ExercisesTotal != 3 {
			t.Fatalf("expected resumed completion 3/3, got %+v", res2)
		}
		if res2.ParKeys != 8 || res2.Medal != model.MedalGold {
			t.Errorf("expected resumed ParKeys=8 (ex2+ex3) and Gold medal, got par=%d medal=%q keys=%d", res2.ParKeys, res2.Medal, res2.Keystrokes)
		}
	})

	t.Run("TutorBackPreviousAndRedo", func(t *testing.T) {
		lesson := model.Lesson{
			ID:       "fixture-tutor-back",
			Title:    model.BilingualText{EN: "Back Fixture", VI: "Bài mẫu Quay lại"},
			Theory:   model.BilingualText{EN: "Back theory", VI: "Lý thuyết quay lại"},
			HelpRef:  ":help r",
			Filetype: "text",
			Exercises: []model.Exercise{
				{
					Objective:     model.BilingualText{EN: "A -> B", VI: "A -> B"},
					Hint:          model.BilingualText{EN: "rB", VI: "rB"},
					InitialLines:  []string{"A"},
					InitialCursor: model.CursorPos{Row: 1, Col: 0},
					Validation:    model.ValidationSpec{Type: model.ValidateText, RequireNormal: true, ExpectedLines: []string{"B"}},
					ParKeys:       4,
				},
				{
					Objective:     model.BilingualText{EN: "C -> D", VI: "C -> D"},
					Hint:          model.BilingualText{EN: "rD", VI: "rD"},
					InitialLines:  []string{"C"},
					InitialCursor: model.CursorPos{Row: 1, Col: 0},
					Validation:    model.ValidationSpec{Type: model.ValidateText, RequireNormal: true, ExpectedLines: []string{"D"}},
					ParKeys:       4,
				},
				{
					Objective:     model.BilingualText{EN: "E -> F", VI: "E -> F"},
					Hint:          model.BilingualText{EN: "rF", VI: "rF"},
					InitialLines:  []string{"E"},
					InitialCursor: model.CursorPos{Row: 1, Col: 0},
					Validation:    model.ValidationSpec{Type: model.ValidateText, RequireNormal: true, ExpectedLines: []string{"F"}},
					ParKeys:       4,
				},
			},
		}
		spec := engine.LessonToSpec(lesson, model.LangVI, cfg)
		// Solve Ex 1 suboptimally (8 keys), advance to Ex 2, press <Space>p to return to Ex 1,
		// redo Ex 1 cleanly in 2 keys (rB), then finish Ex 2 (rD) and Ex 3 (rF).
		lua := `
local function send(s)
  vim.api.nvim_feedkeys(vim.api.nvim_replace_termcodes(s, true, false, true), 'tx', false)
  vim.wait(70, function() return false end)
end
send('hhhhhhrB'); send('<CR>')
send('<Space>p')
send('rB'); send('<CR>')
send('rD'); send('<CR>')
send('rF')
`
		res := runHeadlessNeovim(t, spec, lua)
		if !res.Completed || res.ExercisesCompleted != 3 || res.ExercisesTotal != 3 {
			t.Fatalf("expected Tutor Back+Redo to complete 3/3, got %+v", res)
		}
		if res.Keystrokes > 12 || res.Medal != model.MedalGold {
			t.Errorf("expected Gold medal & <=12 keys after replacing Ex1 attempt via <Space>p, got keys=%d medal=%q", res.Keystrokes, res.Medal)
		}
	})

	t.Run("ExamCheckpointResumeBackRedoAndPerTaskTimer", func(t *testing.T) {
		dur := 0
		shuffle := false
		examPack := model.RushPack{
			ID:             "fixture-exam-checkpoint",
			Category:       "cka",
			Difficulty:     model.DiffIntermediate,
			Title:          model.BilingualText{EN: "Exam Checkpoint Fixture", VI: "Đề mẫu Checkpoint"},
			Description:    model.BilingualText{EN: "Checkpoint + Back + Redo + Per-Task Timer", VI: "Kiểm thử Checkpoint + Back + Redo + Per-Task Timer"},
			DurationSec:    &dur,
			Shuffle:        &shuffle,
			StopOnComplete: true,
			Filetype:       "text",
			Tasks: []model.RushTask{
				{
					ID:            "cp-t1",
					Title:         model.BilingualText{EN: "Task 1", VI: "Câu 1"},
					Difficulty:    model.DiffBeginner,
					Prompt:        model.BilingualText{EN: "A -> B", VI: "A -> B"},
					Hint:          model.BilingualText{EN: "rB", VI: "rB"},
					InitialLines:  []string{"A"},
					InitialCursor: model.CursorPos{Row: 1, Col: 0},
					Validation:    model.ValidationSpec{Type: model.ValidateText, RequireNormal: true, ExpectedLines: []string{"B"}},
					ParKeys:       4,
				},
				{
					ID:            "cp-t2",
					Title:         model.BilingualText{EN: "Task 2", VI: "Câu 2"},
					Difficulty:    model.DiffBeginner,
					Prompt:        model.BilingualText{EN: "C -> D", VI: "C -> D"},
					Hint:          model.BilingualText{EN: "rD", VI: "rD"},
					InitialLines:  []string{"C"},
					InitialCursor: model.CursorPos{Row: 1, Col: 0},
					Validation:    model.ValidationSpec{Type: model.ValidateText, RequireNormal: true, ExpectedLines: []string{"D"}},
					ParKeys:       4,
				},
				{
					ID:            "cp-t3",
					Title:         model.BilingualText{EN: "Task 3", VI: "Câu 3"},
					Difficulty:    model.DiffBeginner,
					Prompt:        model.BilingualText{EN: "E -> F", VI: "E -> F"},
					Hint:          model.BilingualText{EN: "rF", VI: "rF"},
					InitialLines:  []string{"E"},
					InitialCursor: model.CursorPos{Row: 1, Col: 0},
					Validation:    model.ValidationSpec{Type: model.ValidateText, RequireNormal: true, ExpectedLines: []string{"F"}},
					ParKeys:       4,
				},
			},
		}

		// Run 1: Pass t1, press 'r' in popup to redo t1 (no duplicate score/cleared!),
		// advance to t2, press <Space>p to return to t1, redo t1 again, advance to t2,
		// pass t2, then press 'q' in popup to save Checkpoint at deck_pos=3!
		opts := examPack.DefaultRunOptions()
		spec1 := engine.RushPackToSpec(examPack, opts, model.LangVI, cfg)
		lua1 := `
local function send(s)
  vim.api.nvim_feedkeys(vim.api.nvim_replace_termcodes(s, true, false, true), 'tx', false)
  vim.wait(70, function() return false end)
end
send('rB')          -- pass t1 (+150*1 = 150, cleared=1)
send('r')           -- redo t1 from step popup
send('rB')          -- pass t1 again (redo -> 0 extra score, cleared still 1!)
send('<CR>')        -- advance to t2
send('<Space>p')    -- back to t1
send('rB')          -- pass t1 again (redo)
send('<CR>')        -- advance to t2
send('rD')          -- pass t2 (+150*2 = 300 -> total 450, cleared=2)
send('q')           -- save checkpoint at task 3/3 and quit!
`
		res1 := runHeadlessNeovim(t, spec1, lua1)
		if res1.Completed || res1.TasksCleared != 2 || res1.SessionCleared != 2 || res1.Score != 450 {
			t.Fatalf("expected 2 cleared & score=450 (no redo farming), got %+v", res1)
		}
		if res1.Checkpoint == nil || res1.Checkpoint.DeckPos != 3 || len(res1.Checkpoint.ClearedIDs) != 2 {
			t.Fatalf("expected checkpoint at DeckPos=3 with 2 ClearedIDs, got %+v", res1.Checkpoint)
		}

		// Run 2: Resume directly from res1.Checkpoint -> starts at t3, solves t3 -> 3/3 GOLD!
		spec2 := engine.RushPackToSpecWithResume(examPack, opts, model.LangVI, cfg, res1.Checkpoint)
		res2 := runHeadlessNeovim(t, spec2, runStepsLua("rF"))
		if !res2.Completed || res2.TasksCleared != 3 || res2.SessionCleared != 1 || res2.Checkpoint != nil || res2.Medal != model.MedalGold {
			t.Fatalf("expected resumed exam completion 3/3 Gold with nil checkpoint, got %+v", res2)
		}

		// Run 3: Per-task timer (1s per task) expires on t1 -> auto-skips to t2 -> solve t2 & t3!
		ptOpts := opts
		ptOpts.DurationSec = 1
		ptOpts.PerTaskTimer = true
		spec3 := engine.RushPackToSpec(examPack, ptOpts, model.LangEN, cfg)
		lua3 := `
vim.wait(1350, function() return false end) -- let 1s per-task timer expire on t1 -> auto-skip to t2
local function send(s)
  vim.api.nvim_feedkeys(vim.api.nvim_replace_termcodes(s, true, false, true), 'tx', false)
  vim.wait(70, function() return false end)
end
send('rD'); send('<CR>')
send('rF')
`
		res3 := runHeadlessNeovim(t, spec3, lua3)
		if !res3.Completed || res3.TasksCleared != 2 || res3.Skips != 1 {
			t.Fatalf("expected per-task timer auto-skip on t1 then clear t2+t3, got %+v", res3)
		}
	})
}
