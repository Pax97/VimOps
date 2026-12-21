package engine

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"vimops/internal/config"
	"vimops/internal/logger"
	"vimops/internal/model"
)

func TestCheckEnvironment(t *testing.T) {
	missing := CheckEnvironment("vops-definitely-nonexistent-nvim-bin-xyz")
	if missing.Ready || missing.Err == nil {
		t.Errorf("expected Ready=false for missing binary, got %+v", missing)
	}

	// Default PATH lookup: shouldn't panic regardless of whether nvim is installed
	st := CheckEnvironment("")
	if st.Ready && (st.NvimPath == "" || st.NvimVersion == "") {
		t.Errorf("ready env should populate path and version: %+v", st)
	}

	// Failing --version command returns Ready=false with NvimPath populated
	badScript := filepath.Join(t.TempDir(), "fake-bad-nvim")
	if err := os.WriteFile(badScript, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatalf("write fake script: %v", err)
	}
	failSt := CheckEnvironment(badScript)
	if failSt.Ready || failSt.Err == nil || failSt.NvimPath == "" {
		t.Errorf("expected Ready=false with NvimPath when --version fails, got %+v", failSt)
	}
}

func TestPrepareAndCollectResult(t *testing.T) {
	// Use a guaranteed-present POSIX binary ("sh") as stand-in executable so Prepare unit tests
	// don't even require nvim installed on CI runners.
	cfg := config.Default()
	cfg.NvimPath = "sh"
	cfg.Debug.Enabled = true
	cfg.Debug.LogPath = filepath.Join(t.TempDir(), "eng.log")

	log, err := logger.New(true, cfg.Debug.LogPath)
	if err != nil {
		t.Fatalf("logger.New: %v", err)
	}
	defer func() { _ = log.Close() }()

	assets := fstest.MapFS{
		"internal/engine/lua/init.lua": &fstest.MapFile{Data: []byte("-- test lua\n")},
	}
	spec := model.SessionSpec{
		ID:      "unit-spec",
		Mode:    model.ModeTutor,
		ParKeys: 10,
	}

	// 1. Missing binary error
	badBinCfg := cfg
	badBinCfg.NvimPath = "vops-missing-bin-999"
	if _, err := Prepare(assets, spec, badBinCfg, log); err == nil {
		t.Errorf("expected error for missing nvim binary")
	}

	// 2. Missing embedded init.lua error
	if _, err := Prepare(fstest.MapFS{}, spec, cfg, log); err == nil {
		t.Errorf("expected error when init.lua missing in assets")
	}

	// 3. Normal prepare + valid result.json + automatic cleanup (KeepTemp=false)
	prep, err := Prepare(assets, spec, cfg, log)
	if err != nil {
		t.Fatalf("Prepare failed: %v", err)
	}
	envJoined := strings.Join(prep.Cmd.Env, "\n")
	if !strings.Contains(envJoined, "VOPS_DEBUG=1") || !strings.Contains(envJoined, "VOPS_LOG=") {
		t.Errorf("expected debug env vars on cmd, got:\n%s", envJoined)
	}
	expectedRes := model.SessionResult{
		ID: "unit-spec", Mode: "tutor", Completed: true, Keystrokes: 8, ParKeys: 10, Medal: model.MedalGold,
	}
	resBytes, _ := json.Marshal(expectedRes)
	if err := os.WriteFile(prep.ResultPath, resBytes, 0o600); err != nil {
		t.Fatalf("write result.json: %v", err)
	}
	got := prep.CollectResult()
	if !got.Completed || got.Medal != model.MedalGold || got.Keystrokes != 8 {
		t.Errorf("unexpected CollectResult: %+v", got)
	}
	if _, err := os.Stat(prep.TempDir); !os.IsNotExist(err) {
		t.Errorf("expected TempDir %s cleaned up when KeepTemp=false", prep.TempDir)
	}

	// 4. Missing result.json -> aborted fallback + KeepTemp=true preserves dir
	keepCfg := cfg
	keepCfg.Debug.KeepTemp = true
	prepKeep, err := Prepare(assets, spec, keepCfg, log)
	if err != nil {
		t.Fatalf("Prepare keep_temp failed: %v", err)
	}
	defer func() { _ = os.RemoveAll(prepKeep.TempDir) }()

	fallback := prepKeep.CollectResult()
	if !fallback.Aborted || fallback.ID != "unit-spec" || fallback.ParKeys != 10 {
		t.Errorf("expected aborted fallback on missing result.json, got %+v", fallback)
	}
	if _, err := os.Stat(prepKeep.TempDir); err != nil {
		t.Errorf("expected TempDir preserved when KeepTemp=true: %v", err)
	}

	// 5. Corrupt result.json -> aborted fallback
	prepBadJSON, err := Prepare(assets, spec, cfg, log)
	if err != nil {
		t.Fatalf("Prepare bad json failed: %v", err)
	}
	if err := os.WriteFile(prepBadJSON.ResultPath, []byte("{corrupt"), 0o600); err != nil {
		t.Fatalf("write corrupt result: %v", err)
	}
	badRes := prepBadJSON.CollectResult()
	if !badRes.Aborted {
		t.Errorf("expected aborted fallback on corrupt result.json, got %+v", badRes)
	}

	// 6. VOPS_BIN propagation & SSH tunnel fallback / strict failure for config_semantic sessions
	t.Setenv("VOPS_BIN", "/custom/bin/vops")
	semSpec := model.SessionSpec{
		ID:   "sem-spec",
		Mode: model.ModeTutor,
		Exercises: []model.SessionExercise{
			{
				Validation: model.ValidationSpec{Type: model.ValidateConfigSemantic, Format: "k8s_yaml"},
			},
		},
	}
	tunCfg := cfg
	tunCfg.Validators.Enabled = true
	tunCfg.Validators.K8s.Mode = "ssh_tunnel"
	tunCfg.Validators.K8s.SSH.Host = "" // causes StartSSHTunnel error
	tunCfg.Validators.StrictExternal = false

	prepFallback, err := Prepare(assets, semSpec, tunCfg, log)
	if err != nil {
		t.Fatalf("expected offline fallback when ssh_tunnel fails and strict_external=false, got: %v", err)
	}
	if !strings.Contains(strings.Join(prepFallback.Cmd.Env, "\n"), "VOPS_BIN=/custom/bin/vops") {
		t.Errorf("expected VOPS_BIN override in env")
	}
	_ = prepFallback.CollectResult()

	tunCfg.Validators.StrictExternal = true
	if _, err := Prepare(assets, semSpec, tunCfg, log); err == nil {
		t.Errorf("expected error when ssh_tunnel fails and strict_external=true")
	}
}

func TestLessonToSpecAndRushPackToSpec(t *testing.T) {
	cfg := config.Default()
	lesson := model.Lesson{
		ID:          "l1",
		Title:       model.BilingualText{EN: "Lesson 1", VI: "Bài 1"},
		Theory:      model.BilingualText{EN: "Theory EN", VI: "Lý thuyết VI"},
		HelpRef:     ":help usr_01",
		VimTutorRef: "Lesson 1.1",
		Filetype:    "go",
		Keys:        []model.KeyItem{{Keys: "w", Desc: model.BilingualText{EN: "Next word", VI: "Từ kế"}}},
		Exercises: []model.Exercise{
			{
				Objective:    model.BilingualText{EN: "Ex 1", VI: "BT 1"},
				Hint:         model.BilingualText{EN: "Hint 1", VI: "Gợi ý 1"},
				InitialLines: []string{"a"},
				Validation:   model.ValidationSpec{Type: model.ValidateText},
				ParKeys:      4,
			},
			{
				Title:        model.BilingualText{EN: "Write Ex", VI: "Lưu file"},
				Objective:    model.BilingualText{EN: "Ex 2", VI: "BT 2"},
				Hint:         model.BilingualText{EN: "Hint 2", VI: "Gợi ý 2"},
				Filetype:     "yaml",
				InitialLines: []string{"b"},
				Validation:   model.ValidationSpec{Type: model.ValidateWrite},
				ParKeys:      6,
			},
		},
	}

	specVI := LessonToSpec(lesson, model.LangVI, cfg)
	if specVI.ParKeys != 10 || len(specVI.Exercises) != 2 {
		t.Fatalf("unexpected LessonToSpec VI: %+v", specVI)
	}
	if specVI.Exercises[0].Title != "Thực hành 1/2" || specVI.Exercises[0].Filetype != "go" || specVI.Exercises[0].UseRealFile {
		t.Errorf("unexpected ex 0 VI: %+v", specVI.Exercises[0])
	}
	if specVI.Exercises[1].Title != "Lưu file" || specVI.Exercises[1].Filetype != "yaml" || !specVI.Exercises[1].UseRealFile {
		t.Errorf("unexpected ex 1 VI: %+v", specVI.Exercises[1])
	}

	specEN := LessonToSpec(lesson, model.LangEN, cfg)
	if specEN.Exercises[0].Title != "Exercise 1/2" {
		t.Errorf("unexpected ex 0 EN default title: %q", specEN.Exercises[0].Title)
	}

	pack := model.RushPack{
		ID:              "k8s-pack",
		Difficulty:      model.DiffIntermediate,
		Title:           model.BilingualText{EN: "K8s Rush", VI: "K8s Phản xạ"},
		Description:     model.BilingualText{EN: "Desc EN", VI: "Mô tả VI"},
		Filetype:        "yaml",
		RecommendedKeys: []model.KeyItem{{Keys: "dd", Desc: model.BilingualText{EN: "Del", VI: "Xóa"}}},
		Tasks: []model.RushTask{
			{
				ID:              "t-beg",
				Title:           model.BilingualText{EN: "Beg Title", VI: "Tiêu đề CB"},
				Difficulty:      model.DiffBeginner,
				RecommendedKeys: []model.KeyItem{{Keys: "cw", Desc: model.BilingualText{EN: "Change", VI: "Sửa"}}},
				Theory:          model.BilingualText{EN: "Beg theory", VI: "Lý thuyết CB"},
				HelpRef:         ":help cw",
				Prompt:          model.BilingualText{EN: "Do beg", VI: "Làm CB"},
				Hint:            model.BilingualText{EN: "H", VI: "H"},
				InitialLines:    []string{"x"},
				Validation:      model.ValidationSpec{Type: model.ValidateText},
				ParKeys:         5,
			},
			{
				ID:           "t-int",
				Difficulty:   model.DiffIntermediate,
				Prompt:       model.BilingualText{EN: "Do int", VI: "Làm TC"},
				Hint:         model.BilingualText{EN: "H", VI: "H"},
				Filetype:     "json",
				InitialLines: []string{"y"},
				ExtraBuffers: []model.ExtraBuffer{{Name: "b.json", InitialLines: []string{"{}"}}},
				Validation:   model.ValidationSpec{Type: model.ValidateMultiBuffer},
				ParKeys:      8,
			},
			{
				ID:           "t-adv",
				Difficulty:   model.DiffAdvanced,
				Prompt:       model.BilingualText{EN: "Do adv", VI: "Làm NC"},
				Hint:         model.BilingualText{EN: "H", VI: "H"},
				InitialLines: []string{"z"},
				Validation:   model.ValidationSpec{Type: model.ValidateText},
				ParKeys:      9,
			},
			{
				ID:           "t-mst",
				Difficulty:   model.DiffMaster,
				Prompt:       model.BilingualText{EN: "Do mst", VI: "Làm MST"},
				Hint:         model.BilingualText{EN: "H", VI: "H"},
				InitialLines: []string{"w"},
				Validation:   model.ValidationSpec{Type: model.ValidateText},
				ParKeys:      10,
			},
		},
	}

	// Test every filter + both languages + negative duration clamp
	cases := []struct {
		filter   model.DifficultyFilter
		lang     model.Lang
		wantCnt  int
		wantSub  string
		durInput int
		wantDur  int
	}{
		{"", model.LangVI, 4, "K8s Phản xạ", -5, 0},
		{model.FilterFull, model.LangEN, 4, "K8s Rush", 60, 60},
		{model.FilterBeginner, model.LangVI, 1, "[Cơ bản]", 30, 30},
		{model.FilterBeginner, model.LangEN, 1, "[Beginner]", 30, 30},
		{model.FilterIntermediate, model.LangVI, 1, "[Trung cấp]", 60, 60},
		{model.FilterIntermediate, model.LangEN, 1, "[Intermediate]", 60, 60},
		{model.FilterAdvanced, model.LangVI, 1, "[Nâng cao]", 90, 90},
		{model.FilterAdvanced, model.LangEN, 1, "[Advanced]", 90, 90},
		{model.FilterMaster, model.LangEN, 1, "[Master]", 120, 120},
	}
	for _, tc := range cases {
		opts := model.RushRunOptions{
			Difficulty:     tc.filter,
			DurationSec:    tc.durInput,
			StopOnComplete: true,
			Shuffle:        false,
			ShowHints:      true,
		}
		sp := RushPackToSpec(pack, opts, tc.lang, cfg)
		if len(sp.Exercises) != tc.wantCnt {
			t.Errorf("filter=%q lang=%q got %d exercises, want %d", tc.filter, tc.lang, len(sp.Exercises), tc.wantCnt)
		}
		if !strings.Contains(sp.Title, tc.wantSub) {
			t.Errorf("filter=%q lang=%q title=%q missing %q", tc.filter, tc.lang, sp.Title, tc.wantSub)
		}
		if sp.DurationSec != tc.wantDur || !sp.ShowHints {
			t.Errorf("filter=%q dur=%d want=%d showHints=%v", tc.filter, sp.DurationSec, tc.wantDur, sp.ShowHints)
		}
	}

	// Verify task-level fields propagated cleanly
	begSpec := RushPackToSpec(pack, model.RushRunOptions{Difficulty: model.FilterBeginner, DurationSec: 60}, model.LangVI, cfg)
	ex0 := begSpec.Exercises[0]
	if ex0.Title != "Tiêu đề CB" || ex0.Theory != "Lý thuyết CB" || ex0.HelpRef != ":help cw" || len(ex0.Keys) != 1 {
		t.Errorf("unexpected task-level propagation: %+v", ex0)
	}
	intSpec := RushPackToSpec(pack, model.RushRunOptions{Difficulty: model.FilterIntermediate, DurationSec: 60}, model.LangEN, cfg)
	if intSpec.Exercises[0].Title != "Do int" || !intSpec.Exercises[0].UseRealFile || intSpec.Exercises[0].Filetype != "json" {
		t.Errorf("unexpected fallback title/realfile/filetype: %+v", intSpec.Exercises[0])
	}

	// Direct check of default branch in formatFilterLabel
	if formatFilterLabel(model.FilterFull, model.LangVI) != "Tất cả" || formatFilterLabel(model.FilterFull, model.LangEN) != "Full" {
		t.Errorf("unexpected formatFilterLabel default")
	}

	// Per-exercise recommended_keys, theory, help_ref, highlight_row, config_semantic UseRealFile, and resolveVopsBinary fallback
	semLesson := model.Lesson{
		ID:       "sem-l1",
		Title:    model.BilingualText{EN: "K8s Lesson", VI: "Bài K8s"},
		Filetype: "yaml",
		Exercises: []model.Exercise{
			{
				Objective:       model.BilingualText{EN: "Fix replicas", VI: "Sửa replicas"},
				Hint:            model.BilingualText{EN: "Ctrl-a", VI: "Ctrl-a"},
				TipKeys:         "3 Ctrl-a",
				RecommendedKeys: []model.KeyItem{{Keys: "3 Ctrl-a", Desc: model.BilingualText{EN: "Add 3", VI: "Tăng 3"}}},
				Theory:          model.BilingualText{EN: "Ex theory EN", VI: "Lý thuyết BT VI"},
				HelpRef:         ":help CTRL-A",
				HighlightRow:    2,
				InitialLines:    []string{"spec:", "  replicas: 1"},
				Validation:      model.ValidationSpec{Type: model.ValidateConfigSemantic, Format: "k8s_yaml"},
				ParKeys:         4,
			},
		},
	}
	semSpec := LessonToSpec(semLesson, model.LangVI, cfg)
	if !sessionNeedsSemanticValidator(semSpec) || sessionNeedsSemanticValidator(specVI) {
		t.Errorf("unexpected sessionNeedsSemanticValidator results")
	}
	semEx := semSpec.Exercises[0]
	if !semEx.UseRealFile || semEx.HighlightRow != 2 || semEx.Theory != "Lý thuyết BT VI" || semEx.HelpRef != ":help CTRL-A" || len(semEx.Keys) != 1 || semEx.Keys[0].Keys != "3 Ctrl-a" {
		t.Errorf("unexpected per-exercise propagation on LessonToSpec: %+v", semEx)
	}

	t.Setenv("VOPS_BIN", "")
	if bin := resolveVopsBinary(); bin == "" {
		t.Errorf("resolveVopsBinary() returned empty string")
	}

	// LessonToSpecAt start_exercise clamping & propagation
	resumeSpec := LessonToSpecAt(lesson, model.LangVI, cfg, 2)
	if resumeSpec.StartExercise != 2 {
		t.Errorf("LessonToSpecAt(2).StartExercise = %d, want 2", resumeSpec.StartExercise)
	}
	if clampedLow := LessonToSpecAt(lesson, model.LangVI, cfg, 0); clampedLow.StartExercise != 1 {
		t.Errorf("LessonToSpecAt(0).StartExercise = %d, want 1", clampedLow.StartExercise)
	}
	if clampedHigh := LessonToSpecAt(lesson, model.LangVI, cfg, 99); clampedHigh.StartExercise != 1 {
		t.Errorf("LessonToSpecAt(99).StartExercise = %d, want 1", clampedHigh.StartExercise)
	}

	// RushPackToSpecWithResume propagates PerTaskTimer and Resume checkpoint
	cp := &model.GameCheckpoint{Deck: []string{"t-beg", "t-int"}, DeckPos: 2, TasksCleared: 1, Score: 150}
	resumedRush := RushPackToSpecWithResume(pack, model.RushRunOptions{
		Difficulty:     model.FilterFull,
		DurationSec:    90,
		StopOnComplete: true,
		PerTaskTimer:   true,
	}, model.LangVI, cfg, cp)
	if !resumedRush.PerTaskTimer || resumedRush.Resume == nil || resumedRush.Resume.DeckPos != 2 {
		t.Errorf("RushPackToSpecWithResume mismatch: perTask=%v resume=%+v", resumedRush.PerTaskTimer, resumedRush.Resume)
	}
}
