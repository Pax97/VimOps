package model

import "time"

// LessonProgress tracks completion, partial exercise progress, and best efficiency for a Tutor lesson.
type LessonProgress struct {
	Completed          bool      `json:"completed"`
	ExercisesCompleted int       `json:"exercises_completed,omitempty"`
	ExercisesTotal     int       `json:"exercises_total,omitempty"`
	BestKeys           int       `json:"best_keys"`
	BestTimeMs         int64     `json:"best_time_ms"`
	BestMedal          Medal     `json:"best_medal"`
	Attempts           int       `json:"attempts"`
	LastPlayed         time.Time `json:"last_played"`
}

// LessonRunRecord captures a single Tutor practice session (completed or partial) for learning history.
type LessonRunRecord struct {
	PlayedAt           time.Time `json:"played_at"`
	LessonID           string    `json:"lesson_id"`
	LessonTitle        string    `json:"lesson_title"`
	Category           string    `json:"category,omitempty"`
	Completed          bool      `json:"completed"`
	ExercisesCompleted int       `json:"exercises_completed"`
	ExercisesTotal     int       `json:"exercises_total"`
	Keystrokes         int       `json:"keystrokes"`
	ParKeys            int       `json:"par_keys"`
	ElapsedMs          int64     `json:"elapsed_ms"`
	Medal              Medal     `json:"medal"`
}

// GameCheckpoint stores an in-progress Exam/Rush session so the user can resume seamlessly.
type GameCheckpoint struct {
	Difficulty     DifficultyFilter `json:"difficulty"`
	DurationSec    int              `json:"duration_sec"`
	StopOnComplete bool             `json:"stop_on_complete"`
	PerTaskTimer   bool             `json:"per_task_timer"`
	Shuffle        bool             `json:"shuffle"`
	ShowHints      bool             `json:"show_hints"`
	Deck           []string         `json:"deck"`
	DeckPos        int              `json:"deck_pos"`
	ClearedIDs     []string         `json:"cleared_ids,omitempty"`
	Score          int              `json:"score"`
	TasksCleared   int              `json:"tasks_cleared"`
	PerfectClears  int              `json:"perfect_clears"`
	Combo          int              `json:"combo"`
	MaxCombo       int              `json:"max_combo"`
	Skips          int              `json:"skips"`
	Keystrokes     int              `json:"keystrokes"`
	ElapsedMs      int64            `json:"elapsed_ms"`
	SavedAt        time.Time        `json:"saved_at"`
}

// GameRecord tracks high scores and optional active checkpoint for a Game/Exam pack.
type GameRecord struct {
	Completed   bool            `json:"completed"`
	BestScore   int             `json:"best_score"`
	BestCleared int             `json:"best_cleared"`
	BestCombo   int             `json:"best_combo"`
	BestKeys    int             `json:"best_keys"`
	BestTimeMs  int64           `json:"best_time_ms"`
	BestMedal   Medal           `json:"best_medal"`
	Plays       int             `json:"plays"`
	LastPlayed  time.Time       `json:"last_played"`
	Checkpoint  *GameCheckpoint `json:"checkpoint,omitempty"`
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
	Lang          Lang                      `json:"lang"`
	TotalXP       int                       `json:"total_xp"`
	Lessons       map[string]LessonProgress `json:"lessons"`
	Games         map[string]GameRecord     `json:"games"`
	LessonHistory []LessonRunRecord         `json:"lesson_history,omitempty"`
	GameHistory   []GameRunRecord           `json:"game_history,omitempty"`
	UpdatedAt     time.Time                 `json:"updated_at"`
}

// NewUserProgress returns an initialized progress struct.
func NewUserProgress(defaultLang Lang) *UserProgress {
	if defaultLang == "" {
		defaultLang = LangVI
	}
	return &UserProgress{
		Lang:          defaultLang,
		Lessons:       make(map[string]LessonProgress),
		Games:         make(map[string]GameRecord),
		LessonHistory: []LessonRunRecord{},
		GameHistory:   []GameRunRecord{},
		UpdatedAt:     time.Now(),
	}
}
