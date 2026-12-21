package ui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	vimops "vimops"
	"vimops/internal/config"
	"vimops/internal/engine"
	"vimops/internal/model"
	"vimops/internal/storage"
)

func makeSyntheticApp(t *testing.T, lang model.Lang) (*App, *storage.Store) {
	t.Helper()
	store, err := storage.NewStore(filepath.Join(t.TempDir(), "progress.vops"))
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	prog := model.NewUserProgress(lang)
	tiers := []model.Tier{
		{
			ID:         "tier-1",
			Number:     1,
			Category:   "vim",
			Level:      model.BilingualText{EN: "Basic", VI: "Cơ bản"},
			Title:      model.BilingualText{EN: "Tier 1: Survival", VI: "Chặng 1: Sinh tồn"},
			HelpManual: ":help usr_01",
			Lessons: []model.Lesson{
				{
					ID:          "l1",
					TierID:      "tier-1",
					Order:       1,
					Title:       model.BilingualText{EN: "1.1 Move", VI: "1.1 Di chuyển"},
					Summary:     model.BilingualText{EN: "Basic motions", VI: "Di chuyển cơ bản"},
					Theory:      model.BilingualText{EN: "Use hjkl.", VI: "Dùng hjkl."},
					HelpRef:     ":help hjkl",
					VimTutorRef: "Lesson 1.1",
					Keys:        []model.KeyItem{{Keys: "hjkl", Desc: model.BilingualText{EN: "Move", VI: "Di chuyển"}}},
					Exercises: []model.Exercise{
						{Objective: model.BilingualText{EN: "Move right", VI: "Sang phải"}, Hint: model.BilingualText{EN: "l", VI: "l"}, InitialLines: []string{"abc"}, ParKeys: 2},
					},
				},
				{
					ID:      "l2",
					TierID:  "tier-1",
					Order:   2,
					Title:   model.BilingualText{EN: "1.2 Edit", VI: "1.2 Chỉnh sửa"},
					Summary: model.BilingualText{EN: "Insert text", VI: "Chèn văn bản"},
					Theory:  model.BilingualText{EN: "Use i.", VI: "Dùng i."},
					HelpRef: ":help insert",
					Exercises: []model.Exercise{
						{Objective: model.BilingualText{EN: "Insert", VI: "Chèn"}, Hint: model.BilingualText{EN: "i", VI: "i"}, InitialLines: []string{"x"}, ParKeys: 3},
					},
				},
			},
		},
		{
			ID:         "tier-cks",
			Number:     9,
			Category:   "cks",
			Level:      model.BilingualText{EN: "CKS", VI: "CKS"},
			Title:      model.BilingualText{EN: "Tier 9: CKS Security", VI: "Chặng 9: Bảo mật CKS"},
			HelpManual: "CKS",
			Lessons: []model.Lesson{
				{
					ID:      "l-cks-1",
					TierID:  "tier-cks",
					Order:   1,
					Title:   model.BilingualText{EN: "9.1 RBAC", VI: "9.1 RBAC"},
					Summary: model.BilingualText{EN: "Least privilege", VI: "Quyền tối thiểu"},
					Theory:  model.BilingualText{EN: "Use Role.", VI: "Dùng Role."},
					HelpRef: ":help yaml",
					Exercises: []model.Exercise{
						{Objective: model.BilingualText{EN: "Fix Role", VI: "Sửa Role"}, Hint: model.BilingualText{EN: "cw", VI: "cw"}, InitialLines: []string{"kind: Role"}, ParKeys: 4},
					},
				},
			},
		},
	}

	d45 := 45
	packs := []model.RushPack{
		{
			ID:          "pack-1",
			Order:       1,
			Category:    "k8s",
			Difficulty:  model.DiffBeginner,
			Title:       model.BilingualText{EN: "K8s Pack 1", VI: "Gói K8s 1"},
			Description: model.BilingualText{EN: "K8s drills", VI: "Luyện K8s"},
			DurationSec: &d45,
			Filetype:    "yaml",
			RecommendedKeys: []model.KeyItem{
				{Keys: "cw", Desc: model.BilingualText{EN: "Change word", VI: "Sửa từ"}},
			},
			Tasks: []model.RushTask{
				{ID: "t1", Difficulty: model.DiffBeginner, Prompt: model.BilingualText{EN: "P1", VI: "P1"}, Hint: model.BilingualText{EN: "H1", VI: "H1"}, InitialLines: []string{"a: 1"}, ParKeys: 4},
				{ID: "t2", Difficulty: model.DiffIntermediate, Prompt: model.BilingualText{EN: "P2", VI: "P2"}, Hint: model.BilingualText{EN: "H2", VI: "H2"}, InitialLines: []string{"b: 2"}, ParKeys: 4},
				{ID: "t3", Difficulty: model.DiffAdvanced, Prompt: model.BilingualText{EN: "P3", VI: "P3"}, Hint: model.BilingualText{EN: "H3", VI: "H3"}, InitialLines: []string{"c: 3"}, ParKeys: 4},
				{ID: "t4", Difficulty: model.DiffMaster, Prompt: model.BilingualText{EN: "P4", VI: "P4"}, Hint: model.BilingualText{EN: "H4", VI: "H4"}, InitialLines: []string{"d: 4"}, ParKeys: 4},
			},
		},
		{
			ID:             "pack-2",
			Order:          2,
			Category:       "",
			Difficulty:     model.DiffMaster,
			Title:          model.BilingualText{EN: "Master Exam", VI: "Kiểm tra Master"},
			Description:    model.BilingualText{EN: "Exam", VI: "Thi"},
			StopOnComplete: true,
			Filetype:       "yaml",
			Tasks: []model.RushTask{
				{ID: "m1", Difficulty: model.DiffMaster, Prompt: model.BilingualText{EN: "PM", VI: "PM"}, Hint: model.BilingualText{EN: "HM", VI: "HM"}, InitialLines: []string{"x: 1"}, ParKeys: 5},
			},
		},
	}

	cfg := config.Default()
	cfg.NvimPath = "vops-nonexistent-nvim-for-unit-test"
	app := NewApp(vimops.EmbeddedAssets, cfg, nil, store, prog, tiers, packs, engine.EnvStatus{Ready: false})
	app.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	return app, store
}

func sendKey(a *App, s string) tea.Cmd {
	var msg tea.KeyMsg
	switch s {
	case "enter":
		msg = tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		msg = tea.KeyMsg{Type: tea.KeyEsc}
	case "tab":
		msg = tea.KeyMsg{Type: tea.KeyTab}
	case "shift+tab":
		msg = tea.KeyMsg{Type: tea.KeyShiftTab}
	case "up":
		msg = tea.KeyMsg{Type: tea.KeyUp}
	case "down":
		msg = tea.KeyMsg{Type: tea.KeyDown}
	case "left":
		msg = tea.KeyMsg{Type: tea.KeyLeft}
	case "right":
		msg = tea.KeyMsg{Type: tea.KeyRight}
	case "ctrl+c":
		msg = tea.KeyMsg{Type: tea.KeyCtrlC}
	default:
		msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
	}
	_, cmd := a.Update(msg)
	return cmd
}

func TestAppNavigationFlowsAndStateTransitions(t *testing.T) {
	app, _ := makeSyntheticApp(t, model.LangVI)

	if app.Init() != nil {
		t.Errorf("Init() should return nil")
	}

	// Home navigation: j/k/up/down, 4 toggles language, 1/2/3 enter screens, 5/q/ctrl+c quit
	sendKey(app, "j")
	sendKey(app, "k")
	sendKey(app, "4")
	if app.progress.Lang != model.LangEN {
		t.Errorf("key 4 should toggle lang to EN, got %q", app.progress.Lang)
	}
	sendKey(app, "L")
	if app.progress.Lang != model.LangVI {
		t.Errorf("key L should toggle lang back to VI, got %q", app.progress.Lang)
	}

	// Enter Home menu items via cursor + enter
	for idx, wantScreen := range []screen{screenTutorList, screenGameMenu, screenStats} {
		app.screen = screenHome
		app.homeCursor = idx
		sendKey(app, "enter")
		if app.screen != wantScreen {
			t.Errorf("homeCursor=%d enter -> screen %d, want %d", idx, app.screen, wantScreen)
		}
	}
	app.screen = screenHome
	app.homeCursor = 3
	sendKey(app, "enter") // toggle lang
	app.homeCursor = 4
	if cmd := sendKey(app, "enter"); cmd == nil {
		t.Errorf("homeCursor=4 enter should quit")
	}
	if cmd := sendKey(app, "q"); cmd == nil {
		t.Errorf("home q should quit")
	}
	if cmd := sendKey(app, "5"); cmd == nil {
		t.Errorf("home 5 should quit")
	}
	if cmd := sendKey(app, "ctrl+c"); cmd == nil {
		t.Errorf("ctrl+c should quit")
	}

	// Tutor list + Theory scrolling + launch error path (nonexistent nvim sets lastErr cleanly)
	app.screen = screenTutorList
	sendKey(app, "j")
	sendKey(app, "k")
	sendKey(app, "G")
	sendKey(app, "g")
	sendKey(app, "p") // triggers launchLesson -> launchSpec error
	if app.lastErr == "" {
		t.Errorf("expected lastErr when launching nonexistent nvim")
	}
	_ = app.View() // renders warning card on TutorList

	sendKey(app, "enter") // -> screenTutorTheory
	if app.screen != screenTutorTheory {
		t.Fatalf("expected screenTutorTheory")
	}
	sendKey(app, "j")
	sendKey(app, "k")
	sendKey(app, "g")
	sendKey(app, "enter") // triggers launchLesson error on Theory screen
	_ = app.View()
	sendKey(app, "b") // back to TutorList
	sendKey(app, "b") // back to Home

	// Game menu + RushSetup all 5 option rows + custom 45s duration preset + reset 'r' + launch error
	sendKey(app, "2")
	sendKey(app, "j")
	sendKey(app, "k")
	sendKey(app, "enter") // -> screenRushSetup (pack-1 has custom duration 45s!)
	if app.screen != screenRushSetup {
		t.Fatalf("expected screenRushSetup")
	}
	if app.rushOpts.DurationSec != 45 {
		t.Errorf("expected pack default duration 45s, got %d", app.rushOpts.DurationSec)
	}
	for row := 0; row < 5; row++ {
		sendKey(app, "right")
		sendKey(app, "left")
		sendKey(app, "right")
		sendKey(app, "down")
	}
	sendKey(app, "up")
	sendKey(app, "r") // reset to defaults
	if app.rushOpts.DurationSec != 45 || app.rushOpts.Difficulty != model.FilterFull {
		t.Errorf("key r in RushSetup should reset to defaults, got %+v", app.rushOpts)
	}
	sendKey(app, "enter") // triggers launchRushPack -> nonexistent nvim -> lastErr
	if app.lastErr == "" {
		t.Errorf("expected lastErr on nonexistent nvim in RushSetup")
	}
	_ = app.View()
	sendKey(app, "b") // back to GameMenu

	// Empty lists guard paths
	emptyApp, _ := makeSyntheticApp(t, model.LangEN)
	emptyApp.lessons = nil
	emptyApp.rushPacks = nil
	emptyApp.screen = screenTutorList
	sendKey(emptyApp, "b")
	if emptyApp.screen != screenHome {
		t.Errorf("empty TutorList b should return Home")
	}
	emptyApp.screen = screenGameMenu
	sendKey(emptyApp, "b")
	if emptyApp.screen != screenHome {
		t.Errorf("empty GameMenu b should return Home")
	}
	emptyApp.screen = screenRushSetup
	emptyApp.activePack = nil
	_ = emptyApp.View()
	sendKey(emptyApp, "j")
	if emptyApp.screen != screenGameMenu {
		t.Errorf("RushSetup with nil activePack should return GameMenu")
	}
}

func TestResultScreenNvimDoneAndStatsInteractions(t *testing.T) {
	app, _ := makeSyntheticApp(t, model.LangVI)

	// 1. Simulate Tutor session with process error via nvimDoneMsg
	l1 := app.lessons[0]
	app.activeLesson = &l1
	app.activePack = nil
	resFile := filepath.Join(t.TempDir(), "result.json")
	if err := os.WriteFile(resFile, []byte(`{"id":"l1","mode":"tutor","completed":false,"aborted":false}`), 0o600); err != nil {
		t.Fatalf("write result.json: %v", err)
	}
	app.activeSession = &engine.PreparedSession{
		Spec:       model.SessionSpec{ID: l1.ID, Mode: model.ModeTutor, ParKeys: 2},
		TempDir:    t.TempDir(),
		ResultPath: resFile,
	}
	app.Update(nvimDoneMsg{err: errors.New("exit 1")})
	if app.screen != screenResult || app.lastErr == "" {
		t.Fatalf("expected screenResult with lastErr, got screen=%d err=%q", app.screen, app.lastErr)
	}
	// Render Tutor aborted result + arrow warning
	app.lastResult = model.SessionResult{ID: l1.ID, Completed: false, Aborted: true, Keystrokes: 5, ElapsedMs: 1200, ArrowWarnings: 2}
	vAbort := app.View()
	if !strings.Contains(vAbort, "2") {
		t.Errorf("expected arrow warning in Tutor aborted view")
	}
	// Render Tutor passed result (Gold)
	app.lastResult = model.SessionResult{ID: l1.ID, Completed: true, Keystrokes: 2, ParKeys: 2, ElapsedMs: 65000, Medal: model.MedalGold}
	app.lastXP = 130
	app.lastErr = ""
	vPass := app.View()
	if !strings.Contains(vPass, "GOLD") || !strings.Contains(vPass, "+130 XP") {
		t.Errorf("expected GOLD & +130 XP in Tutor passed view:\n%s", vPass)
	}
	// Keys on Tutor Result: r (retry), n (next lesson -> screenTutorTheory), b (back -> screenTutorList)
	sendKey(app, "r")
	sendKey(app, "n")
	if app.screen != screenTutorTheory || app.activeLesson.ID != "l2" {
		t.Errorf("expected n on Result to advance to l2 theory, got screen=%d lesson=%+v", app.screen, app.activeLesson)
	}
	app.screen = screenResult
	sendKey(app, "b")
	if app.screen != screenTutorList {
		t.Errorf("expected b on Tutor Result -> screenTutorList, got %d", app.screen)
	}

	// 2. Simulate Rush session via nvimDoneMsg (completed & aborted views + retry + next pack + back reset)
	p1 := app.rushPacks[0]
	app.activeLesson = nil
	app.openRushSetup(p1)
	app.rushOpts.Difficulty = model.FilterBeginner
	app.rushOpts.StopOnComplete = true
	app.activeSession = &engine.PreparedSession{
		Spec:       model.SessionSpec{ID: p1.ID, Mode: model.ModeRush},
		TempDir:    t.TempDir(),
		ResultPath: filepath.Join(t.TempDir(), "missing.json"),
	}
	app.Update(nvimDoneMsg{err: nil})
	if app.screen != screenResult {
		t.Fatalf("expected screenResult after Rush nvimDoneMsg")
	}
	// Rush aborted view
	app.lastResult = model.SessionResult{ID: p1.ID, Completed: false, TasksCleared: 0}
	_ = app.View()
	// Rush completed view (with next pack label)
	app.lastResult = model.SessionResult{
		ID: p1.ID, Completed: true, Score: 1800, TasksCleared: 8, PerfectClears: 6, MaxCombo: 5, Skips: 1, Medal: model.MedalGold,
	}
	app.lastXP = 220
	vRush := app.View()
	if !strings.Contains(vRush, "1800") || !strings.Contains(vRush, "+220 XP") {
		t.Errorf("expected Rush result metrics:\n%s", vRush)
	}
	sendKey(app, "r") // retry rush
	sendKey(app, "n") // next pack -> opens screenRushSetup for pack-2
	if app.screen != screenRushSetup || app.activePack.ID != "pack-2" {
		t.Errorf("expected n on Rush Result to open pack-2 setup, got screen=%d pack=%+v", app.screen, app.activePack)
	}
	app.screen = screenResult
	sendKey(app, "b") // back to GameMenu and reset rushOpts
	if app.screen != screenGameMenu || app.activePack != nil {
		t.Errorf("expected b on Rush Result -> screenGameMenu & reset activePack")
	}

	// 3. Stats screen: all tabs (1/2/3, tab/shift+tab/left/right), scrolling (j/k/g), history filter 'f' cycle
	app.progress.Lessons["l1"] = model.LessonProgress{Completed: true, BestMedal: model.MedalGold}
	app.progress.Lessons["l2"] = model.LessonProgress{Completed: true, BestMedal: model.MedalBronze}
	app.progress.Games["pack-1"] = model.GameRecord{Completed: true, BestScore: 1500, BestCleared: 8, BestCombo: 5, BestMedal: model.MedalSilver}
	app.progress.Games["pack-2"] = model.GameRecord{Completed: true, BestScore: 900, BestCleared: 4, BestCombo: 3, BestMedal: model.MedalBronze}
	app.progress.GameHistory = []model.GameRunRecord{
		{PlayedAt: time.Now(), PackID: "pack-1", PackTitle: "Gói K8s 1", Difficulty: model.FilterBeginner, DurationSec: 60, Score: 1500, TasksCleared: 8, MaxCombo: 5, Medal: model.MedalGold},
		{PlayedAt: time.Time{}, PackID: "pack-2", PackTitle: "Thi Master", Difficulty: model.FilterAdvanced, DurationSec: 0, Score: 800, TasksCleared: 4, MaxCombo: 3, Medal: model.MedalSilver},
		{PlayedAt: time.Now(), PackID: "pack-1", PackTitle: "Gói K8s 1", Difficulty: model.FilterIntermediate, DurationSec: 30, Score: 400, TasksCleared: 2, MaxCombo: 2, Medal: model.MedalBronze},
		{PlayedAt: time.Now(), PackID: "pack-2", PackTitle: "Thi Master", Difficulty: model.FilterMaster, DurationSec: 90, Score: 200, TasksCleared: 1, MaxCombo: 1, Medal: model.MedalNone},
	}

	app.screen = screenStats
	for _, k := range []string{"1", "2", "3", "shift+tab", "tab", "left", "right", "j", "k", "g"} {
		sendKey(app, k)
		_ = app.View()
	}
	sendKey(app, "3")
	for i := 0; i < 6; i++ {
		sendKey(app, "f")
		_ = app.View()
	}
	sendKey(app, "enter")
	if app.screen != screenHome {
		t.Errorf("expected enter on Stats -> screenHome")
	}
}

func TestTutorPartialProgressResumeAndHistoryUI(t *testing.T) {
	app, _ := makeSyntheticApp(t, model.LangVI)
	// Give lesson l1 3 exercises so partial 1/3 -> resume at 2/3 is exercised cleanly
	ex := app.tiers[0].Lessons[0].Exercises[0]
	app.tiers[0].Lessons[0].Exercises = []model.Exercise{ex, ex, ex}
	app.lessons[0] = app.tiers[0].Lessons[0]
	l1 := app.lessons[0]

	// 1. Unplayed lesson starts at Exercise 1
	if got := app.lessonResumeExercise(l1); got != 1 {
		t.Fatalf("unplayed lessonResumeExercise = %d, want 1", got)
	}

	// 2. Partial progress (1/3) renders [1/3] in TutorList, resume prompt in TutorTheory, and paused view in Result
	app.progress.Lessons[l1.ID] = model.LessonProgress{
		Completed:          false,
		ExercisesCompleted: 1,
		ExercisesTotal:     3,
		Attempts:           1,
	}
	if got := app.lessonResumeExercise(l1); got != 2 {
		t.Fatalf("partial 1/3 lessonResumeExercise = %d, want 2", got)
	}

	app.screen = screenTutorList
	vList := app.View()
	if !strings.Contains(vList, "[1/3]") {
		t.Errorf("expected [1/3] badge in TutorList:\n%s", vList)
	}

	app.activeLesson = &l1
	app.screen = screenTutorTheory
	vTheory := app.View()
	if !strings.Contains(vTheory, "1/3") || !strings.Contains(vTheory, "2/3") {
		t.Errorf("expected partial progress & resume prompt in TutorTheory:\n%s", vTheory)
	}
	// Press 'r' on Theory to restart from Exercise 1 (attempts launchSpec)
	sendKey(app, "r")

	app.lastResult = model.SessionResult{
		ID:                 l1.ID,
		Completed:          false,
		Aborted:            true,
		StartExercise:      1,
		ExercisesCompleted: 1,
		ExercisesTotal:     3,
		Keystrokes:         18,
		ElapsedMs:          9500,
	}
	app.lastXP = 15
	app.screen = screenResult
	vPaused := app.View()
	if !strings.Contains(vPaused, "1/3") || !strings.Contains(vPaused, "+15 XP") || !strings.Contains(vPaused, "2/3") {
		t.Errorf("expected paused progress, XP, and resume prompt in Result view:\n%s", vPaused)
	}

	// 3. Stats Tab 3 with both Tutor LessonHistory & GameHistory + cycling 'm' scope in VI & EN
	app.progress.LessonHistory = []model.LessonRunRecord{
		{PlayedAt: time.Now(), LessonID: l1.ID, LessonTitle: "Bài 1", Category: "cka", Completed: true, ExercisesCompleted: 3, ExercisesTotal: 3, Keystrokes: 30, Medal: model.MedalGold},
		{PlayedAt: time.Time{}, LessonID: l1.ID, LessonTitle: "Bài 1", Category: "", Completed: false, ExercisesCompleted: 1, ExercisesTotal: 3, Keystrokes: 18},
		{PlayedAt: time.Now(), LessonID: "l2", LessonTitle: "Bài 2", Category: "vim", Completed: true, ExercisesCompleted: 0, ExercisesTotal: 0, Keystrokes: 10},
		{PlayedAt: time.Now(), LessonID: "l2", LessonTitle: "Bài 2", Category: "vim", Completed: false, ExercisesCompleted: 0, ExercisesTotal: 0, Keystrokes: 5},
	}
	app.screen = screenStats
	app.statsTab = 2
	for _, lang := range []model.Lang{model.LangVI, model.LangEN} {
		app.progress.Lang = lang
		for i := 0; i < 4; i++ {
			vHist := app.View()
			if i == 0 && !strings.Contains(vHist, "CKA") {
				t.Errorf("expected CKA Tutor history row in All scope (%s):\n%s", lang, vHist)
			}
			sendKey(app, "m")
		}
	}
	// Empty Tutor history branch
	app.progress.LessonHistory = []model.LessonRunRecord{}
	app.historyScope = "tutor"
	if vEmpty := app.View(); !strings.Contains(vEmpty, "Tutor") {
		t.Errorf("expected empty Tutor history notice:\n%s", vEmpty)
	}
}

func TestExamCheckpointLobbyPerTaskModeAndResumeUI(t *testing.T) {
	app, _ := makeSyntheticApp(t, model.LangVI)
	p1 := app.rushPacks[0]
	cp := &model.GameCheckpoint{
		Difficulty:     model.FilterFull,
		DurationSec:    90,
		StopOnComplete: true,
		PerTaskTimer:   true,
		Shuffle:        false,
		ShowHints:      false,
		Deck:           []string{"t1", "t2", "t3"},
		DeckPos:        2,
		ClearedIDs:     []string{"t1"},
		Score:          150,
		TasksCleared:   1,
		MaxCombo:       2,
	}
	app.progress.Games[p1.ID] = model.GameRecord{
		Completed:  false,
		Checkpoint: cp,
	}

	// 1. GameMenu renders checkpoint badge both when not yet completed and when previously completed
	app.screen = screenGameMenu
	vMenu := app.View()
	if !strings.Contains(vMenu, "1/3") {
		t.Errorf("expected checkpoint badge 1/3 in GameMenu:\n%s", vMenu)
	}
	rec := app.progress.Games[p1.ID]
	rec.Completed = true
	rec.BestScore = 500
	rec.BestMedal = model.MedalSilver
	app.progress.Games[p1.ID] = rec
	if vMenu2 := app.View(); !strings.Contains(vMenu2, "500p") {
		t.Errorf("expected checkpoint + best score in GameMenu:\n%s", vMenu2)
	}

	// 2. openRushSetup pre-populates checkpoint options & shows matching checkpoint resume prompt
	app.openRushSetup(p1)
	if !app.rushOpts.PerTaskTimer || app.rushOpts.DurationSec != 90 || !app.checkpointMatchesOpts(cp) {
		t.Fatalf("openRushSetup did not restore checkpoint opts: %+v", app.rushOpts)
	}
	for _, lang := range []model.Lang{model.LangVI, model.LangEN} {
		app.progress.Lang = lang
		vSetup := app.View()
		if !strings.Contains(vSetup, "2/3") {
			t.Errorf("expected Checkpoint Task 2/3 in RushSetup (%s):\n%s", lang, vSetup)
		}
	}
	// Narrow width fallback for 3-mode chips
	app.width = 76
	app.height = 24
	_ = app.View()
	app.width = 100
	app.height = 32

	// 3. Cycle Mode 3-way (Per-Task -> Endless -> Exam Total -> Per-Task) + mismatching checkpoint banner + 'c'/'n'/'enter'
	app.setupCursor = 2
	sendKey(app, "right") // Per-Task (2) -> Endless Rush (0)
	if app.rushOpts.StopOnComplete || app.rushOpts.PerTaskTimer || app.checkpointMatchesOpts(cp) {
		t.Errorf("expected Endless Rush after right from Per-Task: %+v", app.rushOpts)
	}
	if vDiff := app.View(); !strings.Contains(vDiff, "[c]") {
		t.Errorf("expected [c] Resume hint when opts differ from checkpoint:\n%s", vDiff)
	}
	sendKey(app, "right") // Endless (0) -> Exam Total (1)
	if !app.rushOpts.StopOnComplete || app.rushOpts.PerTaskTimer {
		t.Errorf("expected Exam Total: %+v", app.rushOpts)
	}
	sendKey(app, "right") // Exam Total (1) -> Exam Per-Task (2)
	if !app.rushOpts.StopOnComplete || !app.rushOpts.PerTaskTimer {
		t.Errorf("expected Exam Per-Task: %+v", app.rushOpts)
	}
	// 'c' resumes saved checkpoint, 'n' starts fresh, 'enter' resumes matching checkpoint
	sendKey(app, "c")
	sendKey(app, "n")
	sendKey(app, "enter")
	// 'n' with empty difficulty shows SetupEmptyWarn
	app.rushOpts.Difficulty = model.FilterMaster
	sendKey(app, "n")
	if app.lastErr == "" {
		t.Errorf("expected empty filter warning on 'n'")
	}

	// 4. Result screen shows paused checkpoint banner, per-task duration tag, and [r] Resume action
	app.rushOpts.Difficulty = model.FilterFull
	app.rushOpts.PerTaskTimer = true
	app.rushOpts.DurationSec = 90
	app.lastResult = model.SessionResult{
		ID:           p1.ID,
		Completed:    false,
		TasksCleared: 1,
		Score:        150,
		MaxCombo:     2,
		Checkpoint:   cp,
	}
	app.screen = screenResult
	vRes := app.View()
	if !strings.Contains(vRes, "2/3") || !strings.Contains(vRes, "90s/t") {
		t.Errorf("expected paused checkpoint 2/3 & 90s/t in Result view:\n%s", vRes)
	}
	sendKey(app, "r") // resumes from checkpoint
	if app.checkpointMatchesOpts(nil) {
		t.Errorf("checkpointMatchesOpts(nil) must be false")
	}
}

func TestUIFormattingAndStyleHelpers(t *testing.T) {
	app, _ := makeSyntheticApp(t, model.LangVI)
	sVI := getStrings(model.LangVI)

	// formatDifficulty all tiers + unknown
	for _, d := range []model.GameDifficulty{model.DiffBeginner, model.DiffIntermediate, model.DiffAdvanced, model.DiffMaster, "custom"} {
		if app.formatDifficulty(d, sVI) == "" {
			t.Errorf("formatDifficulty(%q) returned empty", d)
		}
	}

	// getRank across all 4 XP tiers in VI & EN
	for _, lang := range []model.Lang{model.LangVI, model.LangEN} {
		for _, xp := range []int{0, 500, 1100, 2000} {
			if got := getRank(xp, lang); got == "" {
				t.Errorf("getRank(%d, %s) empty", xp, lang)
			}
		}
	}

	// medalCounts across gold/silver/bronze in lessons & games
	app.progress.Lessons["a"] = model.LessonProgress{BestMedal: model.MedalGold}
	app.progress.Lessons["b"] = model.LessonProgress{BestMedal: model.MedalSilver}
	app.progress.Lessons["c"] = model.LessonProgress{BestMedal: model.MedalBronze}
	app.progress.Games["x"] = model.GameRecord{BestMedal: model.MedalGold}
	app.progress.Games["y"] = model.GameRecord{BestMedal: model.MedalSilver}
	app.progress.Games["z"] = model.GameRecord{BestMedal: model.MedalBronze}
	g, si, br := app.medalCounts()
	if g != 2 || si != 2 || br != 2 {
		t.Errorf("medalCounts() = (%d,%d,%d), want (2,2,2)", g, si, br)
	}

	// styles.go helpers edge cases
	if truncateText("abc", 0) != "" || truncateText("abc", 1) != "…" || truncateText("abc", 5) != "abc" {
		t.Errorf("truncateText edge cases failed")
	}
	if padRight("abc", 2) != "abc" || padRight("ab", 4) != "ab  " {
		t.Errorf("padRight edge cases failed")
	}
	if st, en := computeWindow(10, 9, 0); st < 0 || en > 10 {
		t.Errorf("computeWindow edge case failed: %d..%d", st, en)
	}
	if _, off, maxOff := sliceLines("a\nb\nc\nd\ne", -5, 2); off != 0 || maxOff < 0 {
		t.Errorf("sliceLines negative offset failed")
	}
	if _, off, _ := sliceLines("a\nb\nc\nd\ne", 99, 3); off != 2 {
		t.Errorf("sliceLines clamp offset = %d, want 2", off)
	}
	for _, m := range []model.Medal{model.MedalGold, model.MedalSilver, model.MedalBronze, model.MedalNone} {
		if renderMedalBadge(m) == "" || renderCompactMedal(m) == "" {
			t.Errorf("empty medal render for %q", m)
		}
	}
	if !strings.Contains(renderProgressBar(10, 0, 4), "10/1") {
		t.Errorf("renderProgressBar zero total edge case failed")
	}
	if formatDurationMs(0) != "0.0s" || formatDurationMs(2500) != "2.5s" || !strings.HasPrefix(formatDurationMs(75000), "1m") {
		t.Errorf("formatDurationMs failed: %s / %s / %s", formatDurationMs(0), formatDurationMs(2500), formatDurationMs(75000))
	}
	if wrapText("   \n  hello world this is a long indented sentence for wrapping", 10) == "" {
		t.Errorf("wrapText failed")
	}
	for _, f := range []model.DifficultyFilter{model.FilterFull, model.FilterBeginner, model.FilterIntermediate, model.FilterAdvanced, model.FilterMaster} {
		if shortDiffCode(f) == "" {
			t.Errorf("shortDiffCode(%q) empty", f)
		}
	}
	if app.findTierForLesson("nonexistent") != nil {
		t.Errorf("expected nil tier for nonexistent ID")
	}
	if app.contentWidth() < 60 {
		t.Errorf("contentWidth below min")
	}
	app.width = 40
	if app.contentWidth() != 60 {
		t.Errorf("narrow contentWidth = %d, want 60", app.contentWidth())
	}
}

func TestCategoryFilteringAndDefaultCategory(t *testing.T) {
	app, _ := makeSyntheticApp(t, model.LangVI)

	// 1. Tutor category cycling: "" -> "vim" -> "cks" -> ""
	sendKey(app, "1")
	if app.screen != screenTutorList {
		t.Fatalf("expected screenTutorList")
	}
	if got := app.tutorCategories(); len(got) != 3 || got[0] != "" || got[1] != "vim" || got[2] != "cks" {
		t.Fatalf("unexpected tutorCategories: %+v", got)
	}
	viewAll := app.View()
	if !strings.Contains(viewAll, "CKS") {
		t.Errorf("expected CKS category pill in TutorList:\n%s", viewAll)
	}
	sendKey(app, "tab") // -> vim
	if app.tutorCategory != "vim" {
		t.Errorf("expected tutorCategory=vim, got %q", app.tutorCategory)
	}
	_, visVim := app.filteredTutorData()
	if len(visVim) != 2 {
		t.Errorf("expected 2 vim lessons, got %d", len(visVim))
	}
	sendKey(app, "tab") // -> cks
	if app.tutorCategory != "cks" {
		t.Errorf("expected tutorCategory=cks, got %q", app.tutorCategory)
	}
	_, visCKS := app.filteredTutorData()
	if len(visCKS) != 1 || visCKS[0].ID != "l-cks-1" {
		t.Errorf("expected 1 cks lesson, got %+v", visCKS)
	}
	sendKey(app, "shift+tab") // -> vim
	if app.tutorCategory != "vim" {
		t.Errorf("expected shift+tab back to vim, got %q", app.tutorCategory)
	}
	sendKey(app, "[") // -> ""
	if app.tutorCategory != "" {
		t.Errorf("expected '[' back to all, got %q", app.tutorCategory)
	}

	// 2. Game menu category cycling: "" -> "k8s" -> "general" -> ""
	sendKey(app, "esc")
	sendKey(app, "2")
	if app.screen != screenGameMenu {
		t.Fatalf("expected screenGameMenu")
	}
	sendKey(app, "tab")
	if app.gameCategory != "k8s" || len(app.filteredRushPacks()) != 1 {
		t.Errorf("expected k8s game filter with 1 pack, got cat=%q len=%d", app.gameCategory, len(app.filteredRushPacks()))
	}
	sendKey(app, "]")
	if app.gameCategory != "general" || len(app.filteredRushPacks()) != 1 {
		t.Errorf("expected general game filter with 1 pack, got cat=%q len=%d", app.gameCategory, len(app.filteredRushPacks()))
	}
	sendKey(app, "shift+tab")
	if app.gameCategory != "k8s" {
		t.Errorf("expected shift+tab back to k8s, got %q", app.gameCategory)
	}

	// 3. DefaultCategory initialization from config.vops
	cfg := config.Default()
	cfg.DefaultCategory = "cks"
	appDef := NewApp(vimops.EmbeddedAssets, cfg, nil, nil, model.NewUserProgress(model.LangEN), app.tiers, app.rushPacks, engine.EnvStatus{Ready: true})
	if appDef.tutorCategory != "cks" {
		t.Errorf("expected default tutorCategory=cks, got %q", appDef.tutorCategory)
	}
	// Nonexistent category in games should safely fall back to "" (All)
	if appDef.gameCategory != "" {
		t.Errorf("expected fallback gameCategory=\"\" when default not present in packs, got %q", appDef.gameCategory)
	}

	// 4. Sliding window renderCategoryBar keeps active category visible across 10+ tracks on narrow width
	manyCats := []string{"", "vim", "ckad", "cka", "cks", "nginx", "docker", "terraform", "linux", "sql", "go"}
	bar := renderCategoryBar(getStrings(model.LangEN), manyCats, "terraform", 38)
	if !strings.Contains(bar, "TERRAFORM") {
		t.Errorf("expected active category TERRAFORM to stay visible in sliding bar, got %q", bar)
	}
	if cycleCategory(nil, "", 1) != "" {
		t.Errorf("expected empty cycleCategory on nil slice")
	}
}
