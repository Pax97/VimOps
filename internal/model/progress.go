package model

import "time"

// LessonProgress tracks completion and best efficiency for a Tutor lesson.
type LessonProgress struct {
	Completed  bool      `json:"completed"`
	BestKeys   int       `json:"best_keys"`
	BestTimeMs int64     `json:"best_time_ms"`
	BestMedal  Medal     `json:"best_medal"`
	Attempts   int       `json:"attempts"`
	LastPlayed time.Time `json:"last_played"`
}

// GameRecord tracks high scores for a 60s Rush Game pack.
type GameRecord struct {
	Completed   bool      `json:"completed"`
	BestScore   int       `json:"best_score"`
	BestCleared int       `json:"best_cleared"`
	BestCombo   int       `json:"best_combo"`
	BestKeys    int       `json:"best_keys"`
	BestTimeMs  int64     `json:"best_time_ms"`
	BestMedal   Medal     `json:"best_medal"`
	Plays       int       `json:"plays"`
	LastPlayed  time.Time `json:"last_played"`
}

// GameRunRecord captures a single Rush/Exam session for match history and attribute analytics.
type GameRunRecord struct {
	PlayedAt      time.Time        `json:"played_at"`
	PackID        string           `json:"pack_id"`
	PackTitle     string           `json:"pack_title"`
	Difficulty    DifficultyFilter `json:"difficulty"`
	DurationSec   int              `json:"duration_sec"`
	ExamMode      bool             `json:"exam_mode"`
	Shuffle       bool             `json:"shuffle"`
	Score         int              `json:"score"`
	TasksCleared  int              `json:"tasks_cleared"`
	PerfectClears int              `json:"perfect_clears"`
	MaxCombo      int              `json:"max_combo"`
	Skips         int              `json:"skips"`
	Keystrokes    int              `json:"keystrokes"`
	ElapsedMs     int64            `json:"elapsed_ms"`
	Medal         Medal            `json:"medal"`
}

// UserProgress is persisted locally to disk.
type UserProgress struct {
	Lang        Lang                      `json:"lang"`
	TotalXP     int                       `json:"total_xp"`
	Lessons     map[string]LessonProgress `json:"lessons"`
	Games       map[string]GameRecord     `json:"games"`
	GameHistory []GameRunRecord           `json:"game_history,omitempty"`
	UpdatedAt   time.Time                 `json:"updated_at"`
}

// NewUserProgress returns an initialized progress struct.
func NewUserProgress(defaultLang Lang) *UserProgress {
	if defaultLang == "" {
		defaultLang = LangVI
	}
	return &UserProgress{
		Lang:        defaultLang,
		Lessons:     make(map[string]LessonProgress),
		Games:       make(map[string]GameRecord),
		GameHistory: []GameRunRecord{},
		UpdatedAt:   time.Now(),
	}
}
