package model

import (
	"strings"

	"vimops/internal/config"
)

// SessionMode distinguishes Tutor lessons from  Game packs inside Neovim.
type SessionMode string

const (
	ModeTutor SessionMode = "tutor"
	ModeRush  SessionMode = "game_rush"
)

// Medal represents efficiency/score tier.
type Medal string

const (
	MedalNone   Medal = ""
	MedalBronze Medal = "bronze"
	MedalSilver Medal = "silver"
	MedalGold   Medal = "gold"
)

// MedalRank returns numeric priority so best medal can be compared.
func MedalRank(m Medal) int {
	switch m {
	case MedalGold:
		return 3
	case MedalSilver:
		return 2
	case MedalBronze:
		return 1
	default:
		return 0
	}
}

// SessionKeyItem is a localized keybinding row passed into Neovim's Sidebar.
type SessionKeyItem struct {
	Keys string `json:"keys"`
	Desc string `json:"desc"`
}

// SessionExercise is a single localized exercise or Rush task inside a Neovim session.
type SessionExercise struct {
	ID            string           `json:"id,omitempty"`
	Title         string           `json:"title,omitempty"`
	Objective     string           `json:"objective"`
	TipKeys       string           `json:"tip_keys,omitempty"`
	Keys          []SessionKeyItem `json:"keys,omitempty"`
	Theory        string           `json:"theory,omitempty"`
	HelpRef       string           `json:"help_ref,omitempty"`
	Hint          string           `json:"hint"`
	Filetype      string           `json:"filetype"`
	HighlightRow  int              `json:"highlight_row,omitempty"`
	InitialLines  []string         `json:"initial_lines"`
	InitialCursor CursorPos        `json:"initial_cursor"`
	ExtraBuffers  []ExtraBuffer    `json:"extra_buffers,omitempty"`
	Validation    ValidationSpec   `json:"validation"`
	ParKeys       int              `json:"par_keys"`
	UseRealFile   bool             `json:"use_real_file"`
}

// SessionSpec is serialized to JSON and passed to the Neovim Lua runtime.
type SessionSpec struct {
	ID               string                  `json:"id"`
	Mode             SessionMode             `json:"mode"`
	Lang             Lang                    `json:"lang"`
	Title            string                  `json:"title"`
	Theory           string                  `json:"theory,omitempty"`
	Keys             []SessionKeyItem        `json:"keys,omitempty"`
	HelpRef          string                  `json:"help_ref"`
	VimTutorRef      string                  `json:"vimtutor_ref,omitempty"`
	ParKeys          int                     `json:"par_keys"`
	StartExercise    int                     `json:"start_exercise,omitempty"`
	DurationSec      int                     `json:"duration_sec"`
	PerTaskTimer     bool                    `json:"per_task_timer"`
	RushShuffle      bool                    `json:"rush_shuffle"`
	StopOnComplete   bool                    `json:"stop_on_complete"`
	ShowHints        bool                    `json:"show_hints"`
	DiscourageArrows bool                    `json:"discourage_arrows"`
	Resume           *GameCheckpoint         `json:"resume,omitempty"`
	Exercises        []SessionExercise       `json:"exercises"`
	Neovim           config.NeovimConfig     `json:"neovim"`
	Practice         config.PracticeConfig   `json:"practice"`
	Validators       config.ValidatorsConfig `json:"validators"`
}

// SessionResult is written by Neovim Lua runtime and read back by Go.
type SessionResult struct {
	ID                 string   `json:"id"`
	Mode               string   `json:"mode"`
	Completed          bool     `json:"completed"`
	Aborted            bool     `json:"aborted"`
	StartExercise      int      `json:"start_exercise,omitempty"`
	ExercisesCompleted int      `json:"exercises_completed"`
	ExercisesTotal     int      `json:"exercises_total"`
	Score              int             `json:"score"`
	TasksCleared       int             `json:"tasks_cleared"`
	SessionCleared     int             `json:"session_cleared,omitempty"`
	PerfectClears      int             `json:"perfect_clears"`
	MaxCombo           int      `json:"max_combo"`
	Skips              int      `json:"skips"`
	Keystrokes         int      `json:"keystrokes"`
	ParKeys            int      `json:"par_keys"`
	ElapsedMs          int64    `json:"elapsed_ms"`
	Medal              Medal    `json:"medal"`
	ArrowWarnings      int             `json:"arrow_warnings"`
	RecentKeys         []string        `json:"recent_keys,omitempty"`
	Checkpoint         *GameCheckpoint `json:"checkpoint,omitempty"`
}

// GameDifficulty categorizes Rush packs and individual tasks.
type GameDifficulty string

const (
	DiffBeginner     GameDifficulty = "beginner"
	DiffIntermediate GameDifficulty = "intermediate"
	DiffAdvanced     GameDifficulty = "advanced"
	DiffMaster       GameDifficulty = "master"
)

// ValidGameDifficulty reports whether d is a recognized difficulty tier.
func ValidGameDifficulty(d GameDifficulty) bool {
	return d == DiffBeginner || d == DiffIntermediate || d == DiffAdvanced || d == DiffMaster
}

// DifficultyFilter controls which tasks inside a single Rush pack are included in a run.
type DifficultyFilter string

const (
	FilterFull         DifficultyFilter = "full"
	FilterBeginner     DifficultyFilter = "beginner"
	FilterIntermediate DifficultyFilter = "intermediate"
	FilterAdvanced     DifficultyFilter = "advanced"
	FilterMaster       DifficultyFilter = "master"
)

// RushRunOptions holds ephemeral per-run settings configured in the Pre-Game Lobby.
// These reset to the pack's JSON defaults whenever the user leaves Rush.
type RushRunOptions struct {
	Difficulty     DifficultyFilter `json:"difficulty"`
	DurationSec    int              `json:"duration_sec"`
	StopOnComplete bool             `json:"stop_on_complete"`
	PerTaskTimer   bool             `json:"per_task_timer"`
	Shuffle        bool             `json:"shuffle"`
	ShowHints      bool             `json:"show_hints"`
}

// RushTask represents a single task inside a Rush/Exam pack JSON file (supports all 10 validators).
type RushTask struct {
	ID              string         `json:"id"`
	Title           BilingualText  `json:"title,omitempty"`
	Difficulty      GameDifficulty `json:"difficulty,omitempty"`
	Tags            []string       `json:"tags,omitempty"`
	Prompt          BilingualText  `json:"prompt"`
	TipKeys         string         `json:"tip_keys,omitempty"`
	RecommendedKeys []KeyItem      `json:"recommended_keys,omitempty"`
	Theory          BilingualText  `json:"theory,omitempty"`
	HelpRef         string         `json:"help_ref,omitempty"`
	Hint            BilingualText  `json:"hint"`
	Filetype        string         `json:"filetype,omitempty"`
	HighlightRow    int            `json:"highlight_row,omitempty"`
	InitialLines    []string       `json:"initial_lines"`
	InitialCursor   CursorPos      `json:"initial_cursor"`
	ExtraBuffers    []ExtraBuffer  `json:"extra_buffers,omitempty"`
	Validation      ValidationSpec `json:"validation"`
	ParKeys         int            `json:"par_keys"`
}

// EffectiveDifficulty returns the task's own difficulty, falling back to its pack's difficulty.
func (t RushTask) EffectiveDifficulty(packDiff GameDifficulty) GameDifficulty {
	if ValidGameDifficulty(t.Difficulty) {
		return t.Difficulty
	}
	if ValidGameDifficulty(packDiff) {
		return packDiff
	}
	return DiffIntermediate
}

// RushPack defines an Endless Rush Arcade pack or a Timed/Untimed Skill Exam loaded from games/*.json.
type RushPack struct {
	ID               string         `json:"id"`
	Order            int            `json:"order"`
	Category         string         `json:"category"` // e.g. "motion", "json", "yaml", "code", "exam"
	Difficulty       GameDifficulty `json:"difficulty"`
	Title            BilingualText  `json:"title"`
	Description      BilingualText  `json:"description"`
	DurationSec      *int           `json:"duration_sec,omitempty"` // nil -> default 60s; 0 -> untimed; >0 -> countdown
	Shuffle          *bool          `json:"shuffle,omitempty"`      // nil -> default true (unless stop_on_complete)
	StopOnComplete   bool           `json:"stop_on_complete,omitempty"`
	Filetype         string         `json:"filetype"`
	RecommendedKeys  []KeyItem      `json:"recommended_keys,omitempty"`
	HelpRef          string         `json:"help_ref"`
	DiscourageArrows bool           `json:"discourage_arrows"`
	Tasks            []RushTask     `json:"tasks"`
}

// EffectiveCategory returns the normalized category for this pack, defaulting to "general".
func (p RushPack) EffectiveCategory() string {
	c := strings.ToLower(strings.TrimSpace(p.Category))
	if c == "" {
		return "general"
	}
	return c
}

// EffectiveDuration returns the configured duration in seconds (60 default, 0 untimed).
func (p RushPack) EffectiveDuration() int {
	if p.DurationSec == nil {
		return 60
	}
	if *p.DurationSec < 0 {
		return 0
	}
	return *p.DurationSec
}

// EffectiveShuffle returns whether tasks should be shuffled (default: false for exams, true for endless rush).
func (p RushPack) EffectiveShuffle() bool {
	if p.Shuffle != nil {
		return *p.Shuffle
	}
	return !p.StopOnComplete
}

// DefaultRunOptions initializes Lobby options directly from this pack's JSON defaults.
func (p RushPack) DefaultRunOptions() RushRunOptions {
	return RushRunOptions{
		Difficulty:     FilterFull,
		DurationSec:    p.EffectiveDuration(),
		StopOnComplete: p.StopOnComplete,
		Shuffle:        p.EffectiveShuffle(),
		ShowHints:      !p.StopOnComplete,
	}
}
