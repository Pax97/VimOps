package storage

import (
	"os"
	"path/filepath"
	"testing"

	"vimops/internal/model"
)

func TestGameHistoryPersistenceAndAnalytics(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "progress.vops")
	store, err := NewStore(path)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	// Verify backward compatibility with legacy progress.json lacking game_history
	legacyJSON := `{"lang":"vi","total_xp":100,"lessons":{},"games":{}}`
	if err := os.WriteFile(path, []byte(legacyJSON), 0o644); err != nil {
		t.Fatalf("write legacy progress: %v", err)
	}
	prog, err := store.Load(model.LangVI)
	if err != nil {
		t.Fatalf("Load legacy: %v", err)
	}
	if prog.GameHistory == nil || len(prog.GameHistory) != 0 {
		t.Fatalf("expected empty non-nil GameHistory on legacy file, got %#v", prog.GameHistory)
	}

	// Record 3 runs across different difficulties and durations
	RecordGameResult(prog, model.SessionResult{
		ID: "json-config-rush", Completed: true, Score: 600, TasksCleared: 4, PerfectClears: 3, MaxCombo: 3, ElapsedMs: 30000, Medal: model.MedalBronze,
	}, "60s JSON Config Rush", model.RushRunOptions{Difficulty: model.FilterBeginner, DurationSec: 30, Shuffle: true})

	RecordGameResult(prog, model.SessionResult{
		ID: "json-config-rush", Completed: true, Score: 1200, TasksCleared: 6, PerfectClears: 4, MaxCombo: 4, ElapsedMs: 60000, Medal: model.MedalSilver,
	}, "60s JSON Config Rush", model.RushRunOptions{Difficulty: model.FilterBeginner, DurationSec: 60, Shuffle: true})

	RecordGameResult(prog, model.SessionResult{
		ID: "master-certification-exam", Completed: true, Score: 2400, TasksCleared: 8, PerfectClears: 8, MaxCombo: 5, ElapsedMs: 120000, Medal: model.MedalGold,
	}, "Master Certification Exam", model.RushRunOptions{Difficulty: model.FilterFull, DurationSec: 0, StopOnComplete: true, Shuffle: false})

	// Aborted run with 0 score and 0 clears should NOT pollute history
	RecordGameResult(prog, model.SessionResult{
		ID: "yaml-devops-rush", Aborted: true, Score: 0, TasksCleared: 0,
	}, "60s YAML", model.RushRunOptions{Difficulty: model.FilterMaster, DurationSec: 60})

	if err := store.Save(prog); err != nil {
		t.Fatalf("Save: %v", err)
	}

	loaded, err := store.Load(model.LangEN)
	if err != nil {
		t.Fatalf("Load saved: %v", err)
	}
	if len(loaded.GameHistory) != 3 {
		t.Fatalf("expected 3 history records persisted in progress.json, got %d", len(loaded.GameHistory))
	}
	// Newest first
	if loaded.GameHistory[0].PackID != "master-certification-exam" || loaded.GameHistory[0].DurationSec != 0 {
		t.Errorf("expected newest record first, got %+v", loaded.GameHistory[0])
	}

	// Verify AggregateByDifficulty
	diffStats := AggregateByDifficulty(loaded.GameHistory)
	if len(diffStats) != 5 {
		t.Fatalf("expected 5 difficulty buckets, got %d", len(diffStats))
	}
	// Index 0 = full, 1 = beginner, 2 = intermediate, 3 = advanced, 4 = master
	if diffStats[0].Runs != 1 || diffStats[0].BestScore != 2400 {
		t.Errorf("unexpected full bucket: %+v", diffStats[0])
	}
	if diffStats[1].Runs != 2 || diffStats[1].BestScore != 1200 || diffStats[1].AvgScore != 900 || diffStats[1].TotalCleared != 10 || diffStats[1].MaxCombo != 4 {
		t.Errorf("unexpected beginner bucket: %+v", diffStats[1])
	}
	if diffStats[2].Runs != 0 || diffStats[3].Runs != 0 || diffStats[4].Runs != 0 {
		t.Errorf("expected 0 runs for intermediate/advanced/master, got %+v %+v %+v", diffStats[2], diffStats[3], diffStats[4])
	}

	// Verify AggregateByDuration (30s, 60s, ∞ in order)
	durStats := AggregateByDuration(loaded.GameHistory)
	if len(durStats) != 3 {
		t.Fatalf("expected 3 duration buckets, got %d", len(durStats))
	}
	if durStats[0].DurationSec != 30 || durStats[1].DurationSec != 60 || durStats[2].DurationSec != 0 {
		t.Errorf("unexpected duration ordering: %+v", durStats)
	}
	if durStats[0].TasksPerMin < 7.9 || durStats[0].TasksPerMin > 8.1 {
		t.Errorf("expected ~8.0 tasks/min for 4 tasks in 30s, got %.2f", durStats[0].TasksPerMin)
	}
}

func TestGameHistoryCap(t *testing.T) {
	prog := model.NewUserProgress(model.LangEN)
	for i := 0; i < MaxGameHistory+25; i++ {
		RecordGameResult(prog, model.SessionResult{
			ID: "json-config-rush", Completed: true, Score: i + 1, TasksCleared: 1, ElapsedMs: 10000,
		}, "JSON Rush", model.RushRunOptions{Difficulty: model.FilterFull, DurationSec: 60})
	}
	if len(prog.GameHistory) != MaxGameHistory {
		t.Fatalf("expected history capped at %d, got %d", MaxGameHistory, len(prog.GameHistory))
	}
	if prog.GameHistory[0].Score != MaxGameHistory+25 {
		t.Errorf("expected most recent score %d at index 0, got %d", MaxGameHistory+25, prog.GameHistory[0].Score)
	}
}

func TestStoreDefaultsCorruptAndLessonRecording(t *testing.T) {
	// NewStore("") delegates to NewDefaultStore() using cwd
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	tmpWD := t.TempDir()
	if err := os.Chdir(tmpWD); err != nil {
		t.Fatalf("Chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origWD) }()

	defStore, err := NewStore("")
	if err != nil {
		t.Fatalf("NewStore(\"\") failed: %v", err)
	}
	if filepath.Base(defStore.Path()) != "progress.vops" {
		t.Errorf("unexpected default store path: %q", defStore.Path())
	}

	// Non-existent file -> fresh progress
	fresh, err := defStore.Load(model.LangEN)
	if err != nil || fresh.Lang != model.LangEN {
		t.Fatalf("Load nonexistent failed: prog=%+v err=%v", fresh, err)
	}

	// Corrupt JSON -> fresh progress fallback
	if err := os.WriteFile(defStore.Path(), []byte("{not-json"), 0o644); err != nil {
		t.Fatalf("write corrupt: %v", err)
	}
	recovered, err := defStore.Load(model.LangVI)
	if err != nil || recovered.Lang != model.LangVI {
		t.Fatalf("Load corrupt fallback failed: prog=%+v err=%v", recovered, err)
	}

	// Null maps / empty lang in JSON -> initialized safely
	if err := os.WriteFile(defStore.Path(), []byte(`{"lang":"","lessons":null,"games":null}`), 0o644); err != nil {
		t.Fatalf("write null maps: %v", err)
	}
	nullMaps, err := defStore.Load(model.LangEN)
	if err != nil || nullMaps.Lang != model.LangEN || nullMaps.Lessons == nil || nullMaps.Games == nil || nullMaps.GameHistory == nil {
		t.Fatalf("Load null maps failed: %+v err=%v", nullMaps, err)
	}

	// RecordLessonResult: aborted -> 0 XP, first clear -> 100 (+30 gold), repeat clear -> 20 (+30 gold) & bests updated
	xp0 := RecordLessonResult(nullMaps, model.SessionResult{ID: "l1", Completed: false, Aborted: true, Keystrokes: 5})
	if xp0 != 0 || nullMaps.Lessons["l1"].Attempts != 1 || nullMaps.Lessons["l1"].Completed {
		t.Errorf("aborted lesson result unexpected: xp=%d rec=%+v", xp0, nullMaps.Lessons["l1"])
	}

	xp1 := RecordLessonResult(nullMaps, model.SessionResult{ID: "l1", Completed: true, Keystrokes: 20, ElapsedMs: 5000, Medal: model.MedalSilver})
	if xp1 != 100 || !nullMaps.Lessons["l1"].Completed || nullMaps.Lessons["l1"].BestKeys != 20 || nullMaps.Lessons["l1"].BestMedal != model.MedalSilver {
		t.Errorf("first clear silver unexpected: xp=%d rec=%+v", xp1, nullMaps.Lessons["l1"])
	}

	xp2 := RecordLessonResult(nullMaps, model.SessionResult{ID: "l1", Completed: true, Keystrokes: 12, ElapsedMs: 3000, Medal: model.MedalGold})
	if xp2 != 50 || nullMaps.Lessons["l1"].BestKeys != 12 || nullMaps.Lessons["l1"].BestTimeMs != 3000 || nullMaps.Lessons["l1"].BestMedal != model.MedalGold {
		t.Errorf("repeat clear gold unexpected: xp=%d rec=%+v", xp2, nullMaps.Lessons["l1"])
	}

	// RecordGameResult edge cases: empty difficulty & empty packTitle, minimum XP floor, duration fallback & unknown difficulty bucket
	xpMin := RecordGameResult(nullMaps, model.SessionResult{
		ID: "p-edge", Completed: true, Score: 50, TasksCleared: 0, ElapsedMs: 0, Medal: model.MedalNone,
	}, "", model.RushRunOptions{Difficulty: "", DurationSec: -5})
	if xpMin != 15 {
		t.Errorf("expected min XP floor 15, got %d", xpMin)
	}
	if nullMaps.GameHistory[0].PackTitle != "p-edge" || nullMaps.GameHistory[0].Difficulty != model.FilterFull {
		t.Errorf("unexpected fallback history entry: %+v", nullMaps.GameHistory[0])
	}

	// Unknown difficulty in history maps into FilterFull, negative duration maps to 0 (∞), ElapsedMs=0 falls back to DurationSec
	customHist := []model.GameRunRecord{
		{Difficulty: "unknown-tier", DurationSec: -10, Score: 100, TasksCleared: 2, ElapsedMs: 0},
		{Difficulty: model.FilterMaster, DurationSec: 60, Score: 300, TasksCleared: 6, ElapsedMs: 0},
	}
	dStats := AggregateByDifficulty(customHist)
	if dStats[0].Runs != 1 {
		t.Errorf("expected unknown difficulty routed to FilterFull, got %+v", dStats[0])
	}
	durStats := AggregateByDuration(customHist)
	if len(durStats) != 2 || durStats[0].DurationSec != 60 || durStats[1].DurationSec != 0 {
		t.Errorf("unexpected AggregateByDuration with negative duration: %+v", durStats)
	}
	if durStats[0].TasksPerMin < 5.9 || durStats[0].TasksPerMin > 6.1 {
		t.Errorf("expected 6.0 tasks/min fallback from DurationSec=60, got %.2f", durStats[0].TasksPerMin)
	}

	// Save & Load roundtrip
	if err := defStore.Save(nullMaps); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// Error paths: Load on a directory (non-NotExist error) and Save under a regular-file parent (MkdirAll error)
	dirStore, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewStore dir: %v", err)
	}
	if _, err := dirStore.Load(model.LangEN); err == nil {
		t.Errorf("expected Load error when target path is a directory")
	}

	blocker := filepath.Join(t.TempDir(), "file-not-dir")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatalf("write blocker: %v", err)
	}
	badParentStore, err := NewStore(filepath.Join(blocker, "progress.vops"))
	if err != nil {
		t.Fatalf("NewStore bad parent: %v", err)
	}
	if err := badParentStore.Save(nullMaps); err == nil {
		t.Errorf("expected Save error when parent path is a regular file")
	}
}

func TestLessonPartialProgressResumeAndHistory(t *testing.T) {
	tmp := t.TempDir()
	store, err := NewStore(filepath.Join(tmp, "progress.vops"))
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	// Legacy progress file without lesson_history initializes empty slice safely
	legacy := `{"lang":"vi","total_xp":0,"lessons":{},"games":{}}`
	if err := os.WriteFile(store.Path(), []byte(legacy), 0o644); err != nil {
		t.Fatalf("write legacy: %v", err)
	}
	prog, err := store.Load(model.LangVI)
	if err != nil || prog.LessonHistory == nil || len(prog.LessonHistory) != 0 {
		t.Fatalf("Load legacy lesson_history failed: %+v err=%v", prog, err)
	}

	// 1. Fresh run: pass Exercise 1/3 then :q -> saves 1/3, +15 XP, 1 history entry
	xp1 := RecordLessonSession(prog, model.SessionResult{
		ID:                 "cka-t1-01",
		Completed:          false,
		Aborted:            true,
		StartExercise:      1,
		ExercisesCompleted: 1,
		ExercisesTotal:     3,
		Keystrokes:         31,
		ParKeys:            126,
		ElapsedMs:          23000,
	}, "1.1 Scheduling", "cka")
	if xp1 != 15 || prog.TotalXP != 15 {
		t.Errorf("partial 1/3 xp = %d (total %d), want 15", xp1, prog.TotalXP)
	}
	rec := prog.Lessons["cka-t1-01"]
	if rec.Completed || rec.ExercisesCompleted != 1 || rec.ExercisesTotal != 3 || rec.Attempts != 1 {
		t.Errorf("unexpected partial LessonProgress: %+v", rec)
	}
	if len(prog.LessonHistory) != 1 || prog.LessonHistory[0].Category != "cka" || prog.LessonHistory[0].ExercisesCompleted != 1 {
		t.Errorf("unexpected LessonHistory after 1/3: %+v", prog.LessonHistory)
	}

	// 2. Resumed at Exercise 2/3 and immediately :q (0 new exercises cleared) -> 0 XP, no duplicate history entry
	xpNoop := RecordLessonSession(prog, model.SessionResult{
		ID:                 "cka-t1-01",
		Completed:          false,
		Aborted:            true,
		StartExercise:      2,
		ExercisesCompleted: 1,
		ExercisesTotal:     3,
		Keystrokes:         3,
		ParKeys:            92,
		ElapsedMs:          1500,
	}, "1.1 Scheduling", "cka")
	if xpNoop != 0 || len(prog.LessonHistory) != 1 {
		t.Errorf("resumed no-op abort should add 0 XP and no history, got xp=%d hist=%d", xpNoop, len(prog.LessonHistory))
	}

	// 3. Resumed at Exercise 2/3, cleared Ex 2/3 then :q -> +15 XP, exercises_completed=2, 2 history entries
	xp2 := RecordLessonSession(prog, model.SessionResult{
		ID:                 "cka-t1-01",
		Completed:          false,
		Aborted:            true,
		StartExercise:      2,
		ExercisesCompleted: 2,
		ExercisesTotal:     3,
		Keystrokes:         40,
		ParKeys:            92,
		ElapsedMs:          19000,
	}, "1.1 Scheduling", "cka")
	if xp2 != 15 || prog.Lessons["cka-t1-01"].ExercisesCompleted != 2 || len(prog.LessonHistory) != 2 {
		t.Errorf("resumed 2/3 failed: xp=%d rec=%+v hist=%d", xp2, prog.Lessons["cka-t1-01"], len(prog.LessonHistory))
	}

	// 4. Resumed at Exercise 3/3 and finished (Completed=true, Gold) -> +130 XP, Completed=true, 3/3, 3 history entries
	xp3 := RecordLessonSession(prog, model.SessionResult{
		ID:                 "cka-t1-01",
		Completed:          true,
		StartExercise:      3,
		ExercisesCompleted: 2, // exercises_total=3 should normalize completed count to 3
		ExercisesTotal:     3,
		Keystrokes:         30,
		ParKeys:            50,
		ElapsedMs:          15000,
		Medal:              model.MedalGold,
	}, "", "cka")
	if xp3 != 130 || !prog.Lessons["cka-t1-01"].Completed || prog.Lessons["cka-t1-01"].ExercisesCompleted != 3 {
		t.Errorf("resumed completion failed: xp=%d rec=%+v", xp3, prog.Lessons["cka-t1-01"])
	}
	if len(prog.LessonHistory) != 3 || prog.LessonHistory[0].LessonTitle != "cka-t1-01" || prog.LessonHistory[0].ExercisesCompleted != 3 {
		t.Errorf("unexpected newest LessonHistory entry: %+v", prog.LessonHistory[0])
	}

	// 5. Partial overflow clamp (> total) + disk Save/Load roundtrip
	RecordLessonSession(prog, model.SessionResult{
		ID:                 "clamp-lesson",
		Completed:          false,
		ExercisesCompleted: 5,
		ExercisesTotal:     2,
	}, "Clamp", "vim")
	if prog.Lessons["clamp-lesson"].ExercisesCompleted != 2 {
		t.Errorf("expected clamped exercises_completed=2, got %d", prog.Lessons["clamp-lesson"].ExercisesCompleted)
	}

	if err := store.Save(prog); err != nil {
		t.Fatalf("Save: %v", err)
	}
	reloaded, err := store.Load(model.LangEN)
	if err != nil {
		t.Fatalf("Load reloaded: %v", err)
	}
	if len(reloaded.LessonHistory) != 4 || reloaded.Lessons["cka-t1-01"].ExercisesCompleted != 3 {
		t.Errorf("roundtrip mismatch: hist=%d rec=%+v", len(reloaded.LessonHistory), reloaded.Lessons["cka-t1-01"])
	}

	// 6. Cap at MaxLessonHistory
	capProg := model.NewUserProgress(model.LangEN)
	for i := 0; i < MaxLessonHistory+15; i++ {
		RecordLessonSession(capProg, model.SessionResult{
			ID: "l-cap", Completed: true, ExercisesCompleted: 1, ExercisesTotal: 1, Keystrokes: i + 1,
		}, "Cap Lesson", "vim")
	}
	if len(capProg.LessonHistory) != MaxLessonHistory || capProg.LessonHistory[0].Keystrokes != MaxLessonHistory+15 {
		t.Errorf("LessonHistory cap failed: len=%d newestKeys=%d", len(capProg.LessonHistory), capProg.LessonHistory[0].Keystrokes)
	}
}

func TestGameCheckpointSaveResumeNoOpAndClear(t *testing.T) {
	tmp := t.TempDir()
	store, err := NewStore(filepath.Join(tmp, "progress.vops"))
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	prog := model.NewUserProgress(model.LangVI)
	opts := model.RushRunOptions{
		Difficulty:     model.FilterFull,
		DurationSec:    90,
		StopOnComplete: true,
		PerTaskTimer:   true,
		Shuffle:        true,
		ShowHints:      false,
	}

	// 1. Mid-exam exit saves checkpoint & logs 1 history record
	xp1 := RecordGameResult(prog, model.SessionResult{
		ID:             "cka-exam",
		Completed:      false,
		Aborted:        true,
		Score:          150,
		TasksCleared:   1,
		SessionCleared: 1,
		PerfectClears:  1,
		MaxCombo:       2,
		ElapsedMs:      20000,
		Medal:          model.MedalBronze,
		Checkpoint: &model.GameCheckpoint{
			Deck:          []string{"t1", "t2", "t3"},
			DeckPos:       2,
			ClearedIDs:    []string{"t1"},
			Score:         150,
			TasksCleared:  1,
			PerfectClears: 1,
			Combo:         2,
			MaxCombo:      2,
			ElapsedMs:     20000,
		},
	}, "CKA Exam", opts)
	if xp1 != 25 || len(prog.GameHistory) != 1 || prog.Games["cka-exam"].Checkpoint == nil || !prog.Games["cka-exam"].Checkpoint.PerTaskTimer {
		t.Fatalf("checkpoint save failed: xp=%d hist=%d cp=%+v", xp1, len(prog.GameHistory), prog.Games["cka-exam"].Checkpoint)
	}

	// Persist roundtrip
	if err := store.Save(prog); err != nil {
		t.Fatalf("Save: %v", err)
	}
	loaded, err := store.Load(model.LangVI)
	if err != nil || loaded.Games["cka-exam"].Checkpoint == nil || loaded.Games["cka-exam"].Checkpoint.DeckPos != 2 {
		t.Fatalf("checkpoint roundtrip failed: err=%v rec=%+v", err, loaded.Games["cka-exam"])
	}

	// 2. Resume and quit immediately with 0 new tasks cleared -> 0 XP, no duplicate history, checkpoint preserved
	xpNoOp := RecordGameResult(loaded, model.SessionResult{
		ID:             "cka-exam",
		Completed:      false,
		Aborted:        true,
		Score:          150,
		TasksCleared:   1,
		SessionCleared: 0,
		PerfectClears:  1,
		MaxCombo:       2,
		Checkpoint: &model.GameCheckpoint{
			Deck:          []string{"t1", "t2", "t3"},
			DeckPos:       2,
			ClearedIDs:    []string{"t1"},
			Score:         150,
			TasksCleared:  1,
			PerfectClears: 1,
		},
	}, "CKA Exam", opts)
	if xpNoOp != 0 || len(loaded.GameHistory) != 1 || loaded.Games["cka-exam"].Checkpoint == nil {
		t.Errorf("resumed no-op should yield 0 XP & no duplicate history: xp=%d hist=%d", xpNoOp, len(loaded.GameHistory))
	}

	// 3. Resume and clear 1 more task -> delta XP only (1 task + 1 perfect = 25 XP), checkpoint advances to DeckPos=3
	xp2 := RecordGameResult(loaded, model.SessionResult{
		ID:             "cka-exam",
		Completed:      false,
		Aborted:        true,
		Score:          450,
		TasksCleared:   2,
		SessionCleared: 1,
		PerfectClears:  2,
		MaxCombo:       3,
		Medal:          model.MedalSilver,
		Checkpoint: &model.GameCheckpoint{
			Deck:          []string{"t1", "t2", "t3"},
			DeckPos:       3,
			ClearedIDs:    []string{"t1", "t2"},
			Score:         450,
			TasksCleared:  2,
			PerfectClears: 2,
		},
	}, "CKA Exam", model.RushRunOptions{StopOnComplete: true})
	if xp2 != 25 || len(loaded.GameHistory) != 2 || loaded.Games["cka-exam"].Checkpoint.DeckPos != 3 || loaded.Games["cka-exam"].Checkpoint.Difficulty != model.FilterFull {
		t.Errorf("resumed partial failed: xp=%d hist=%d cp=%+v", xp2, len(loaded.GameHistory), loaded.Games["cka-exam"].Checkpoint)
	}

	// 4. Resume and finish final task (Completed=true, Gold) -> checkpoint cleared to nil
	xp3 := RecordGameResult(loaded, model.SessionResult{
		ID:             "cka-exam",
		Completed:      true,
		Score:          900,
		TasksCleared:   3,
		SessionCleared: 1,
		PerfectClears:  3,
		MaxCombo:       4,
		Medal:          model.MedalGold,
	}, "CKA Exam", opts)
	if xp3 != 65 || loaded.Games["cka-exam"].Checkpoint != nil || loaded.Games["cka-exam"].BestMedal != model.MedalGold {
		t.Errorf("final resumed completion failed: xp=%d cp=%+v medal=%q", xp3, loaded.Games["cka-exam"].Checkpoint, loaded.Games["cka-exam"].BestMedal)
	}
}
