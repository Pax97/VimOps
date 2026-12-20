package model

import "strings"

// Lang represents supported UI and curriculum languages.
type Lang string

const (
	LangVI Lang = "vi"
	LangEN Lang = "en"
)

// Toggle returns the alternate language.
func (l Lang) Toggle() Lang {
	if l == LangVI {
		return LangEN
	}
	return LangVI
}

// BilingualText holds English and Vietnamese copy side by side.
type BilingualText struct {
	EN string `json:"en"`
	VI string `json:"vi"`
}

// Get returns the text matching lang, falling back to EN if empty.
func (b BilingualText) Get(lang Lang) string {
	if lang == LangVI && b.VI != "" {
		return b.VI
	}
	if b.EN != "" {
		return b.EN
	}
	return b.VI
}

// CursorPos is 1-indexed Row and 0-indexed Col (matching Neovim nvim_win_set_cursor).
type CursorPos struct {
	Row int `json:"row"`
	Col int `json:"col"`
}

// KeyItem describes a single keybinding shown in the lesson theory cheatsheet.
type KeyItem struct {
	Keys string        `json:"keys"`
	Desc BilingualText `json:"desc"`
}

// ValidatorType defines how the Neovim Lua runtime checks exercise completion.
type ValidatorType string

const (
	ValidateText           ValidatorType = "text"
	ValidateCursor         ValidatorType = "cursor"
	ValidateCursorSequence ValidatorType = "cursor_sequence"
	ValidateTextAndCursor  ValidatorType = "text_and_cursor"
	ValidateWrite          ValidatorType = "write"
	ValidateRegister       ValidatorType = "register"
	ValidateMark           ValidatorType = "mark"
	ValidateSplits         ValidatorType = "splits"
	ValidateMultiBuffer    ValidatorType = "multi_buffer"
	ValidateChecklist      ValidatorType = "checklist"
	ValidateConfigSemantic ValidatorType = "config_semantic"
)

// DocMatch selects a specific document in a multi-document config (e.g. Kubernetes YAML).
type DocMatch struct {
	Kind       string `json:"kind,omitempty"`
	APIVersion string `json:"api_version,omitempty"`
	Name       string `json:"name,omitempty"`
	Namespace  string `json:"namespace,omitempty"`
	Index      *int   `json:"index,omitempty"`
}

// SemanticAssertion defines a single structural/semantic rule evaluated against a parsed config.
type SemanticAssertion struct {
	Label    BilingualText `json:"label"`
	DocMatch *DocMatch     `json:"doc_match,omitempty"`
	Path     string        `json:"path"`
	Op       string        `json:"op"` // exists, not_exists, equals, not_equals, contains, not_contains, regex, gte, lte, len_gte, len_eq
	Value    any           `json:"value,omitempty"`
}

// ExtraBuffer defines an additional preloaded buffer for multi-buffer/quickfix exercises.
type ExtraBuffer struct {
	Name          string   `json:"name"`
	InitialLines  []string `json:"initial_lines"`
	ExpectedLines []string `json:"expected_lines,omitempty"`
}

// SessionChecklistRule is a localized checklist rule evaluated live inside Neovim.
type SessionChecklistRule struct {
	Label           string   `json:"label"`
	MustContain     []string `json:"must_contain,omitempty"`
	MustNotContain  []string `json:"must_not_contain,omitempty"`
	MustContainLine []string `json:"must_contain_line,omitempty"`
}

// ValidationSpec defines the completion criteria evaluated inside Neovim.
type ValidationSpec struct {
	Type            ValidatorType          `json:"type"`
	ExpectedLines   []string               `json:"expected_lines,omitempty"`
	ExpectedCursor  *CursorPos             `json:"expected_cursor,omitempty"`
	TargetPositions []CursorPos            `json:"target_positions,omitempty"`
	RegisterName    string                 `json:"register_name,omitempty"`
	ExpectedRegText string                 `json:"expected_reg_text,omitempty"`
	MarkName        string                 `json:"mark_name,omitempty"`
	ExpectedMarkRow int                    `json:"expected_mark_row,omitempty"`
	MinWindows      int                    `json:"min_windows,omitempty"`
	Checklist       []SessionChecklistRule `json:"checklist,omitempty"`
	ValidJSON       bool                   `json:"valid_json,omitempty"`
	RequireNormal   bool                   `json:"require_normal,omitempty"`
	Format          string                 `json:"format,omitempty"`         // e.g. "k8s_yaml" (extensible: "nginx", "dockerfile")
	ExternalCheck   string                 `json:"external_check,omitempty"` // allowlisted: "k8s_dry_run_client", "k8s_dry_run_server", "kubeconform"
	Assertions      []SemanticAssertion    `json:"assertions,omitempty"`
}

// Exercise is a single progressive drill within a Tutor Lesson.
type Exercise struct {
	Title           BilingualText  `json:"title,omitempty"`
	Objective       BilingualText  `json:"objective"`
	Hint            BilingualText  `json:"hint"`
	TipKeys         string         `json:"tip_keys,omitempty"`
	RecommendedKeys []KeyItem      `json:"recommended_keys,omitempty"`
	Theory          BilingualText  `json:"theory,omitempty"`
	HelpRef         string         `json:"help_ref,omitempty"`
	Filetype        string         `json:"filetype,omitempty"`
	HighlightRow    int            `json:"highlight_row,omitempty"`
	InitialLines    []string       `json:"initial_lines"`
	InitialCursor   CursorPos      `json:"initial_cursor"`
	ExtraBuffers    []ExtraBuffer  `json:"extra_buffers,omitempty"`
	Validation      ValidationSpec `json:"validation"`
	ParKeys         int            `json:"par_keys"`
}

// Lesson is a single Tutor unit with bilingual theory + >=3 progressive interactive exercises.
type Lesson struct {
	ID               string        `json:"id"`
	TierID           string        `json:"tier_id"`
	Order            int           `json:"order"`
	Title            BilingualText `json:"title"`
	Summary          BilingualText `json:"summary"`
	Theory           BilingualText `json:"theory"`
	Keys             []KeyItem     `json:"keys"`
	HelpRef          string        `json:"help_ref"`
	VimTutorRef      string        `json:"vimtutor_ref,omitempty"`
	Filetype         string        `json:"filetype"`
	DiscourageArrows bool          `json:"discourage_arrows"`
	SkillTags        []string      `json:"skill_tags"`
	Exercises        []Exercise    `json:"exercises"`
}

// TotalPar returns the sum of ParKeys across all exercises in the lesson.
func (l Lesson) TotalPar() int {
	total := 0
	for _, ex := range l.Exercises {
		total += ex.ParKeys
	}
	return total
}

// Tier groups related lessons from Survival (Tier 1) up to Master & DevOps tracks (CKAD/CKA/CKS).
type Tier struct {
	ID          string        `json:"id"`
	Number      int           `json:"number"`
	Category    string        `json:"category,omitempty"` // e.g. "vim", "ckad", "cka", "cks" (defaults to "vim")
	Level       BilingualText `json:"level"`
	Title       BilingualText `json:"title"`
	Description BilingualText `json:"description"`
	HelpManual  string        `json:"help_manual"`
	Lessons     []Lesson      `json:"lessons"`
}

// EffectiveCategory returns the normalized category for this tier, defaulting to "vim".
func (t Tier) EffectiveCategory() string {
	c := strings.ToLower(strings.TrimSpace(t.Category))
	if c == "" {
		return "vim"
	}
	return c
}
