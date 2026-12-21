package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"vimops/internal/model"
)

// MaxGameHistory bounds the number of recent Rush/Exam runs retained in progress.vops.
const MaxGameHistory = 200

// MaxLessonHistory bounds the number of recent Tutor learning runs retained in progress.vops.
const MaxLessonHistory = 200

// Store manages reading and saving UserProgress locally.
type Store struct {
	path string
}

// NewStore creates a Store at customPath, or falls back to NewDefaultStore if empty.
func NewStore(customPath string) (*Store, error) {
	if customPath != "" {
		return &Store{path: customPath}, nil
	}
	return NewDefaultStore()
}

// NewDefaultStore resolves ./progress.vops in the current working directory (project root).
func NewDefaultStore() (*Store, error) {
	if cwd, err := os.Getwd(); err == nil && cwd != "" {
		return &Store{path: filepath.Join(cwd, "progress.vops")}, nil
	}
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		home, herr := os.UserHomeDir()
		if herr != nil {
			return nil, herr
		}
		cfgDir = filepath.Join(home, ".config")
	}
	dir := filepath.Join(cfgDir, "vops")
	return &Store{path: filepath.Join(dir, "progress.vops")}, nil
}

// Path returns the backing file path.
func (s *Store) Path() string {
	return s.path
}

// Load reads progress from disk, returning fresh state if file does not exist yet.
func (s *Store) Load(defaultLang model.Lang) (*model.UserProgress, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return model.NewUserProgress(defaultLang), nil
		}
		return nil, err
	}
	p := model.NewUserProgress(defaultLang)
	if err := json.Unmarshal(data, p); err != nil {
		return model.NewUserProgress(defaultLang), nil
	}
	if p.Lessons == nil {
		p.Lessons = make(map[string]model.LessonProgress)
	}
	if p.Games == nil {
		p.Games = make(map[string]model.GameRecord)
	}
	if p.LessonHistory == nil {
		p.LessonHistory = []model.LessonRunRecord{}
	}
	if p.GameHistory == nil {
		p.GameHistory = []model.GameRunRecord{}
	}
	if p.Lang == "" {
		p.Lang = defaultLang
	}
	return p, nil
}

// Save writes progress atomically to disk.
func (s *Store) Save(p *model.UserProgress) error {
	p.UpdatedAt = time.Now()
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// RecordLessonResult updates progress, partial completion, XP, and history for a Tutor lesson.
func RecordLessonResult(p *model.UserProgress, res model.SessionResult) int {
	return RecordLessonSession(p, res, "", "")
}

// RecordLessonSession records a completed or partially-progressed Tutor session into progress.vops.
func RecordLessonSession(p *model.UserProgress, res model.SessionResult, lessonTitle, category string) int {
	now := time.Now()
	rec := p.Lessons[res.ID]
	rec.Attempts++
	rec.LastPlayed = now
	xpGained := 0

	if res.ExercisesTotal > 0 {
		rec.ExercisesTotal = res.ExercisesTotal
	}
	prevCleared := rec.ExercisesCompleted

	if res.Completed {
		firstClear := !rec.Completed
		rec.Completed = true
		if rec.ExercisesTotal > 0 {
			rec.ExercisesCompleted = rec.ExercisesTotal
		} else if res.ExercisesCompleted > rec.ExercisesCompleted {
			rec.ExercisesCompleted = res.ExercisesCompleted
		}
		if rec.BestKeys == 0 || res.Keystrokes < rec.BestKeys {
			rec.BestKeys = res.Keystrokes
		}
		if rec.BestTimeMs == 0 || res.ElapsedMs < rec.BestTimeMs {
			rec.BestTimeMs = res.ElapsedMs
		}
		if model.MedalRank(res.Medal) > model.MedalRank(rec.BestMedal) {
			rec.BestMedal = res.Medal
		}
		if firstClear {
			xpGained = 100
		} else {
			xpGained = 20
		}
		if res.Medal == model.MedalGold {
			xpGained += 30
		}
		p.TotalXP += xpGained
	} else if !rec.Completed && res.ExercisesCompleted > rec.ExercisesCompleted {
		rec.ExercisesCompleted = res.ExercisesCompleted
		if rec.ExercisesTotal > 0 && rec.ExercisesCompleted > rec.ExercisesTotal {
			rec.ExercisesCompleted = rec.ExercisesTotal
		}
		newlyCleared := rec.ExercisesCompleted - prevCleared
		if newlyCleared > 0 {
			xpGained = newlyCleared * 15
			p.TotalXP += xpGained
		}
	}

	startEx := res.StartExercise
	if startEx < 1 {
		startEx = 1
	}
	madeProgress := res.Completed || (res.ExercisesCompleted > 0 && res.ExercisesCompleted >= startEx)
	if madeProgress {
		title := lessonTitle
		if title == "" {
			title = res.ID
		}
		exDone := res.ExercisesCompleted
		exTotal := res.ExercisesTotal
		if res.Completed && exTotal > 0 && exDone < exTotal {
			exDone = exTotal
		}
		entry := model.LessonRunRecord{
			PlayedAt:           now,
			LessonID:           res.ID,
			LessonTitle:        title,
			Category:           category,
			Completed:          res.Completed,
			ExercisesCompleted: exDone,
			ExercisesTotal:     exTotal,
			Keystrokes:         res.Keystrokes,
			ParKeys:            res.ParKeys,
			ElapsedMs:          res.ElapsedMs,
			Medal:              res.Medal,
		}
		p.LessonHistory = append([]model.LessonRunRecord{entry}, p.LessonHistory...)
		if len(p.LessonHistory) > MaxLessonHistory {
			p.LessonHistory = p.LessonHistory[:MaxLessonHistory]
		}
	}

	p.Lessons[res.ID] = rec
	return xpGained
}

// RecordGameResult updates high scores, XP, GameHistory, and active Checkpoint inside progress.vops.
func RecordGameResult(p *model.UserProgress, res model.SessionResult, packTitle string, opts model.RushRunOptions) int {
	now := time.Now()
	rec := p.Games[res.ID]
	prevCP := rec.Checkpoint
	rec.Plays++
	rec.LastPlayed = now
	xpGained := 0

	// Avoid duplicate XP/history when a user resumes a saved checkpoint and exits without clearing anything new.
	resumedNoOp := !res.Completed && prevCP != nil && res.SessionCleared == 0 && res.TasksCleared <= prevCP.TasksCleared && res.Score <= prevCP.Score
	if !resumedNoOp && (res.Completed || res.TasksCleared > 0 || res.Score > 0) {
		rec.Completed = true
		if res.Score > rec.BestScore {
			rec.BestScore = res.Score
		}
		if res.TasksCleared > rec.BestCleared {
			rec.BestCleared = res.TasksCleared
		}
		if res.MaxCombo > rec.BestCombo {
			rec.BestCombo = res.MaxCombo
		}
		if model.MedalRank(res.Medal) > model.MedalRank(rec.BestMedal) {
			rec.BestMedal = res.Medal
		}
		xpTasks := res.TasksCleared
		xpPerfect := res.PerfectClears
		if prevCP != nil && res.SessionCleared > 0 && res.SessionCleared < res.TasksCleared {
			xpTasks = res.SessionCleared
			if deltaPerf := res.PerfectClears - prevCP.PerfectClears; deltaPerf >= 0 && deltaPerf < xpPerfect {
				xpPerfect = deltaPerf
			}
		}
		xpGained = xpTasks*15 + xpPerfect*10
		if res.Medal == model.MedalGold {
			xpGained += 40
		}
		if xpGained < 15 {
			xpGained = 15
		}
		p.TotalXP += xpGained

		diff := opts.Difficulty
		if diff == "" {
			diff = model.FilterFull
		}
		if packTitle == "" {
			packTitle = res.ID
		}
		entry := model.GameRunRecord{
			PlayedAt:      now,
			PackID:        res.ID,
			PackTitle:     packTitle,
			Difficulty:    diff,
			DurationSec:   opts.DurationSec,
			ExamMode:      opts.StopOnComplete,
			Shuffle:       opts.Shuffle,
			Score:         res.Score,
			TasksCleared:  res.TasksCleared,
			PerfectClears: res.PerfectClears,
			MaxCombo:      res.MaxCombo,
			Skips:         res.Skips,
			Keystrokes:    res.Keystrokes,
			ElapsedMs:     res.ElapsedMs,
			Medal:         res.Medal,
		}
		p.GameHistory = append([]model.GameRunRecord{entry}, p.GameHistory...)
		if len(p.GameHistory) > MaxGameHistory {
			p.GameHistory = p.GameHistory[:MaxGameHistory]
		}
	}

	if res.Completed {
		rec.Checkpoint = nil
	} else if res.Checkpoint != nil && len(res.Checkpoint.Deck) > 0 && res.Checkpoint.DeckPos >= 1 {
		diff := opts.Difficulty
		if diff == "" {
			diff = model.FilterFull
		}
		cp := *res.Checkpoint
		cp.Difficulty = diff
		cp.DurationSec = opts.DurationSec
		cp.StopOnComplete = opts.StopOnComplete
		cp.PerTaskTimer = opts.PerTaskTimer
		cp.Shuffle = opts.Shuffle
		cp.ShowHints = opts.ShowHints
		cp.SavedAt = now
		rec.Checkpoint = &cp
	}

	p.Games[res.ID] = rec
	return xpGained
}

// GameAttrStat summarizes Rush/Exam performance grouped by a single attribute (difficulty or duration).
type GameAttrStat struct {
	Difficulty   model.DifficultyFilter
	DurationSec  int
	Label        string
	Runs         int
	BestScore    int
	AvgScore     int
	TotalCleared int
	MaxCombo     int
	TasksPerMin  float64
}

type statAcc struct {
	runs         int
	bestScore    int
	sumScore     int
	totalCleared int
	maxCombo     int
	sumElapsedMs int64
}

func (a *statAcc) add(r model.GameRunRecord) {
	a.runs++
	a.sumScore += r.Score
	if r.Score > a.bestScore {
		a.bestScore = r.Score
	}
	a.totalCleared += r.TasksCleared
	if r.MaxCombo > a.maxCombo {
		a.maxCombo = r.MaxCombo
	}
	if r.ElapsedMs > 0 {
		a.sumElapsedMs += r.ElapsedMs
	} else if r.DurationSec > 0 {
		a.sumElapsedMs += int64(r.DurationSec) * 1000
	}
}

func (a statAcc) toStat(diff model.DifficultyFilter, durSec int, label string) GameAttrStat {
	avg := 0
	if a.runs > 0 {
		avg = a.sumScore / a.runs
	}
	tpm := 0.0
	if a.sumElapsedMs > 0 && a.totalCleared > 0 {
		minutes := float64(a.sumElapsedMs) / 60000.0
		if minutes > 0 {
			tpm = float64(a.totalCleared) / minutes
		}
	}
	return GameAttrStat{
		Difficulty:   diff,
		DurationSec:  durSec,
		Label:        label,
		Runs:         a.runs,
		BestScore:    a.bestScore,
		AvgScore:     avg,
		TotalCleared: a.totalCleared,
		MaxCombo:     a.maxCombo,
		TasksPerMin:  tpm,
	}
}

// AggregateByDifficulty returns stats for all 5 difficulty filters (full, beginner, intermediate, advanced, master).
func AggregateByDifficulty(history []model.GameRunRecord) []GameAttrStat {
	order := []model.DifficultyFilter{
		model.FilterFull,
		model.FilterBeginner,
		model.FilterIntermediate,
		model.FilterAdvanced,
		model.FilterMaster,
	}
	buckets := make(map[model.DifficultyFilter]*statAcc, len(order))
	for _, d := range order {
		buckets[d] = &statAcc{}
	}
	for _, r := range history {
		d := r.Difficulty
		if _, ok := buckets[d]; !ok {
			d = model.FilterFull
		}
		buckets[d].add(r)
	}
	out := make([]GameAttrStat, 0, len(order))
	for _, d := range order {
		out = append(out, buckets[d].toStat(d, 0, string(d)))
	}
	return out
}

// AggregateByDuration returns stats grouped by duration bucket (e.g. 30s, 60s, 90s, 120s, 180s, ∞).
func AggregateByDuration(history []model.GameRunRecord) []GameAttrStat {
	buckets := make(map[int]*statAcc)
	for _, r := range history {
		dur := r.DurationSec
		if dur < 0 {
			dur = 0
		}
		acc, ok := buckets[dur]
		if !ok {
			acc = &statAcc{}
			buckets[dur] = acc
		}
		acc.add(r)
	}
	keys := make([]int, 0, len(buckets))
	for k := range buckets {
		keys = append(keys, k)
	}
	// Sort ascending positive durations first, with 0 (∞ Untimed) at the end
	sort.Slice(keys, func(i, j int) bool {
		if keys[i] == 0 {
			return false
		}
		if keys[j] == 0 {
			return true
		}
		return keys[i] < keys[j]
	})
	out := make([]GameAttrStat, 0, len(keys))
	for _, dur := range keys {
		label := fmt.Sprintf("%ds", dur)
		if dur == 0 {
			label = "∞"
		}
		out = append(out, buckets[dur].toStat("", dur, label))
	}
	return out
}
