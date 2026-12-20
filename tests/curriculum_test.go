package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vimops"
	"vimops/internal/config"
	"vimops/internal/curriculum"
	"vimops/internal/game"
	"vimops/internal/model"
	"vimops/internal/validator"
)

// TestCurriculumIntegrity generically validates all embedded and disk curriculum/*.json tiers & lessons
// without hardcoding specific lesson counts or IDs.
func TestCurriculumIntegrity(t *testing.T) {
	tiers, err := curriculum.LoadFromFS(vimops.EmbeddedAssets, "curriculum")
	if err != nil {
		t.Fatalf("failed to load embedded curriculum: %v", err)
	}
	validateCurriculumSlice(t, "embedded", tiers)

	diskDir := filepath.Join("..", "curriculum")
	if info, err := os.Stat(diskDir); err == nil && info.IsDir() {
		diskTiers, err := curriculum.LoadFromDisk(diskDir)
		if err != nil {
			t.Fatalf("failed to load disk curriculum from %s: %v", diskDir, err)
		}
		validateCurriculumSlice(t, "disk", diskTiers)
	}
}

func validateCurriculumSlice(t *testing.T, source string, tiers []model.Tier) {
	t.Helper()
	if len(tiers) == 0 {
		t.Fatalf("[%s] expected at least 1 curriculum tier", source)
	}

	seenTiers := make(map[string]bool)
	seenIDs := make(map[string]bool)
	for _, tier := range tiers {
		if tier.ID == "" || seenTiers[tier.ID] {
			t.Errorf("[%s] missing or duplicate tier ID: %q", source, tier.ID)
		}
		seenTiers[tier.ID] = true
		if tier.Title.EN == "" || tier.Title.VI == "" {
			t.Errorf("[%s] tier %s missing bilingual title", source, tier.ID)
		}
		if len(tier.Lessons) == 0 {
			t.Errorf("[%s] tier %s has no lessons", source, tier.ID)
		}
		for _, l := range tier.Lessons {
			if l.ID == "" || seenIDs[l.ID] {
				t.Errorf("[%s] missing or duplicate lesson ID: %q", source, l.ID)
			}
			seenIDs[l.ID] = true

			if l.Title.EN == "" || l.Title.VI == "" {
				t.Errorf("[%s] lesson %s missing bilingual title", source, l.ID)
			}
			if l.Theory.EN == "" || l.Theory.VI == "" {
				t.Errorf("[%s] lesson %s missing bilingual theory", source, l.ID)
			}
			if len(l.Exercises) == 0 {
				t.Errorf("[%s] lesson %s must have at least 1 exercise", source, l.ID)
			}

			for exIdx, ex := range l.Exercises {
				label := fmt.Sprintf("[%s] %s[ex%d]", source, l.ID, exIdx+1)
				if ex.Objective.EN == "" || ex.Objective.VI == "" {
					t.Errorf("%s missing bilingual objective", label)
				}
				if ex.Hint.EN == "" || ex.Hint.VI == "" {
					t.Errorf("%s missing bilingual hint", label)
				}
				if (ex.Theory.EN != "") != (ex.Theory.VI != "") {
					t.Errorf("%s partial bilingual exercise theory", label)
				}
				for kIdx, rk := range ex.RecommendedKeys {
					if rk.Keys == "" || rk.Desc.EN == "" || rk.Desc.VI == "" {
						t.Errorf("%s recommended_keys[%d] missing keys or bilingual desc", label, kIdx)
					}
				}
				if ex.ParKeys <= 0 {
					t.Errorf("%s has invalid par_keys %d", label, ex.ParKeys)
				}
				if len(ex.InitialLines) == 0 {
					t.Errorf("%s has empty initial_lines", label)
					continue
				}
				if ex.HighlightRow < 0 || ex.HighlightRow > len(ex.InitialLines) {
					t.Errorf("%s highlight_row %d out of bounds (0..%d)", label, ex.HighlightRow, len(ex.InitialLines))
				}

				checkPos(t, label+" initial_cursor", ex.InitialLines, ex.InitialCursor)
				checkValidationSpec(t, label, ex.InitialLines, ex.ExtraBuffers, ex.Validation, l.ID == "t2-02-line-edges")
			}
		}
	}
}

// TestRushPacksIntegrity generically validates EVERY *.json pack in games/ (embedded and on disk).
// Adding, editing, or removing any games/*.json file never requires modifying this test.
func TestRushPacksIntegrity(t *testing.T) {
	packs, err := game.LoadFromFS(vimops.EmbeddedAssets, "games")
	if err != nil {
		t.Fatalf("failed to load embedded rush packs: %v", err)
	}
	validateRushPackSlice(t, "embedded", packs)

	diskDir := filepath.Join("..", "games")
	if info, err := os.Stat(diskDir); err == nil && info.IsDir() {
		diskPacks, err := game.LoadFromDisk(diskDir)
		if err != nil {
			t.Fatalf("failed to load disk rush packs from %s: %v", diskDir, err)
		}
		validateRushPackSlice(t, "disk", diskPacks)
	}
}

func validateRushPackSlice(t *testing.T, source string, packs []model.RushPack) {
	t.Helper()
	if len(packs) == 0 {
		t.Fatalf("[%s] expected at least 1 rush/exam pack", source)
	}

	seenPacks := make(map[string]bool)
	for _, pack := range packs {
		if pack.ID == "" || seenPacks[pack.ID] {
			t.Errorf("[%s] missing or duplicate rush pack ID: %q", source, pack.ID)
		}
		seenPacks[pack.ID] = true

		if pack.Title.EN == "" || pack.Title.VI == "" {
			t.Errorf("[%s] pack %s missing bilingual title", source, pack.ID)
		}
		if pack.Description.EN == "" || pack.Description.VI == "" {
			t.Errorf("[%s] pack %s missing bilingual description", source, pack.ID)
		}
		if !model.ValidGameDifficulty(pack.Difficulty) {
			t.Errorf("[%s] pack %s has invalid difficulty %q", source, pack.ID, pack.Difficulty)
		}
		if pack.EffectiveDuration() < 0 {
			t.Errorf("[%s] pack %s has invalid duration_sec", source, pack.ID)
		}
		if len(pack.Tasks) == 0 {
			t.Errorf("[%s] pack %s has no tasks", source, pack.ID)
		}

		seenTasks := make(map[string]bool)
		for _, task := range pack.Tasks {
			label := fmt.Sprintf("[%s] %s/%s", source, pack.ID, task.ID)
			if task.ID == "" || seenTasks[task.ID] {
				t.Errorf("%s missing or duplicate task ID", label)
			}
			seenTasks[task.ID] = true

			if task.Difficulty != "" && !model.ValidGameDifficulty(task.Difficulty) {
				t.Errorf("%s has invalid difficulty %q", label, task.Difficulty)
			}
			if !model.ValidGameDifficulty(task.EffectiveDifficulty(pack.Difficulty)) {
				t.Errorf("%s has invalid effective difficulty", label)
			}
			if (task.Title.EN != "") != (task.Title.VI != "") {
				t.Errorf("%s partial bilingual title", label)
			}
			if (task.Theory.EN != "") != (task.Theory.VI != "") {
				t.Errorf("%s partial bilingual theory", label)
			}
			if task.Prompt.EN == "" || task.Prompt.VI == "" {
				t.Errorf("%s missing bilingual prompt", label)
			}
			if task.Hint.EN == "" || task.Hint.VI == "" {
				t.Errorf("%s missing bilingual hint", label)
			}
			for kIdx, rk := range task.RecommendedKeys {
				if rk.Keys == "" || rk.Desc.EN == "" || rk.Desc.VI == "" {
					t.Errorf("%s recommended_keys[%d] missing keys or bilingual desc", label, kIdx)
				}
			}
			if task.ParKeys <= 0 {
				t.Errorf("%s has invalid par_keys %d", label, task.ParKeys)
			}
			if len(task.InitialLines) == 0 {
				t.Errorf("%s has empty initial_lines", label)
				continue
			}

			checkPos(t, label+" initial_cursor", task.InitialLines, task.InitialCursor)
			if task.HighlightRow < 0 || task.HighlightRow > len(task.InitialLines) {
				t.Errorf("%s highlight_row %d out of bounds (1..%d)", label, task.HighlightRow, len(task.InitialLines))
			}

			checkValidationSpec(t, label, task.InitialLines, task.ExtraBuffers, task.Validation, false)
		}

		counts := game.CountTasksByDifficulty(pack)
		sum := counts[model.FilterBeginner] + counts[model.FilterIntermediate] + counts[model.FilterAdvanced] + counts[model.FilterMaster]
		if counts[model.FilterFull] != len(pack.Tasks) || sum != len(pack.Tasks) {
			t.Errorf("[%s] pack %s difficulty counts mismatch: %+v vs total %d", source, pack.ID, counts, len(pack.Tasks))
		}
		for _, f := range []model.DifficultyFilter{
			model.FilterFull, model.FilterBeginner, model.FilterIntermediate, model.FilterAdvanced, model.FilterMaster,
		} {
			if got := len(game.FilterPackTasks(pack, f)); got != counts[f] {
				t.Errorf("[%s] pack %s FilterPackTasks(%s) = %d, want %d", source, pack.ID, f, got, counts[f])
			}
		}
	}
}

func checkValidationSpec(t *testing.T, label string, initialLines []string, extraBufs []model.ExtraBuffer, v model.ValidationSpec, allowCol0Space bool) {
	t.Helper()
	switch v.Type {
	case model.ValidateText, model.ValidateWrite:
		if len(v.ExpectedLines) == 0 {
			t.Errorf("%s (%s) missing expected_lines", label, v.Type)
		}
		if v.ValidJSON {
			joined := strings.Join(v.ExpectedLines, "\n")
			if !json.Valid([]byte(joined)) {
				t.Errorf("%s expected_lines is not valid JSON:\n%s", label, joined)
			}
		}
	case model.ValidateTextAndCursor:
		if len(v.ExpectedLines) == 0 || v.ExpectedCursor == nil {
			t.Errorf("%s (text_and_cursor) missing expected_lines or expected_cursor", label)
		}
	case model.ValidateCursor:
		if v.ExpectedCursor == nil {
			t.Errorf("%s (cursor) missing expected_cursor", label)
		} else {
			checkPos(t, label+" expected_cursor", initialLines, *v.ExpectedCursor)
		}
	case model.ValidateCursorSequence:
		if len(v.TargetPositions) == 0 {
			t.Errorf("%s missing target_positions", label)
		}
		for idx, pos := range v.TargetPositions {
			checkPos(t, fmt.Sprintf("%s target#%d", label, idx+1), initialLines, pos)
			if pos.Row >= 1 && pos.Row <= len(initialLines) && pos.Col >= 0 && pos.Col < len(initialLines[pos.Row-1]) {
				if initialLines[pos.Row-1][pos.Col] == ' ' && !(allowCol0Space && pos.Col == 0) {
					t.Errorf("%s target#%d at (%d,%d) points to space in %q", label, idx+1, pos.Row, pos.Col, initialLines[pos.Row-1])
				}
			}
		}
	case model.ValidateChecklist:
		if len(v.Checklist) == 0 {
			t.Errorf("%s (checklist) missing checklist rules", label)
		}
	case model.ValidateMark:
		if v.MarkName == "" {
			t.Errorf("%s (mark) missing mark_name", label)
		}
	case model.ValidateRegister:
		if v.RegisterName == "" {
			t.Errorf("%s (register) missing register_name", label)
		}
	case model.ValidateSplits:
		if v.MinWindows < 2 {
			t.Errorf("%s (splits) expected min_windows >= 2, got %d", label, v.MinWindows)
		}
	case model.ValidateMultiBuffer:
		if len(extraBufs) == 0 {
			t.Errorf("%s (multi_buffer) missing extra_buffers", label)
		}
	case model.ValidateConfigSemantic:
		format := v.Format
		if format == "" {
			format = validator.FormatK8sYAML
		}
		if !validator.IsKnownFormat(format) {
			t.Errorf("%s (config_semantic) unknown format %q", label, format)
		}
		if v.ExternalCheck != "" && !validator.IsAllowlistedExternalCheck(v.ExternalCheck) {
			t.Errorf("%s (config_semantic) external_check %q is not allowlisted", label, v.ExternalCheck)
		}
		if len(v.Assertions) == 0 {
			t.Errorf("%s (config_semantic) missing assertions", label)
		}
		for idx, a := range v.Assertions {
			if a.Label.EN == "" || a.Label.VI == "" {
				t.Errorf("%s assertion[%d] missing bilingual label", label, idx)
			}
			if strings.TrimSpace(a.Path) == "" {
				t.Errorf("%s assertion[%d] missing path", label, idx)
			}
			if !validator.IsValidOperator(a.Op) {
				t.Errorf("%s assertion[%d] has unsupported operator %q", label, idx, a.Op)
			}
		}
		if len(v.ExpectedLines) == 0 {
			t.Errorf("%s (config_semantic) missing expected_lines reference solution", label)
			return
		}
		reg := validator.NewDefaultRegistry()
		valCfg := config.Default().Validators
		expYAML := strings.Join(v.ExpectedLines, "\n")
		expRep := reg.Validate(context.Background(), expYAML, v, model.LangEN, valCfg, "offline")
		if !expRep.SyntaxOK || !expRep.Passed {
			t.Errorf("%s expected_lines failed config_semantic validation (syntax=%v err=%q): %+v",
				label, expRep.SyntaxOK, expRep.SyntaxError, expRep.Assertions)
		}
		initYAML := strings.Join(initialLines, "\n")
		initRep := reg.Validate(context.Background(), initYAML, v, model.LangEN, valCfg, "offline")
		if initRep.Passed {
			t.Errorf("%s initial_lines already passes all config_semantic assertions!", label)
		}
	default:
		t.Errorf("%s has unknown validation.type %q", label, v.Type)
	}
}

func TestEmbeddedLuaExists(t *testing.T) {
	data, err := fs.ReadFile(vimops.EmbeddedAssets, "internal/engine/lua/init.lua")
	if err != nil {
		t.Fatalf("failed to read embedded init.lua: %v", err)
	}
	if len(data) < 500 {
		t.Fatalf("embedded init.lua unexpectedly short: %d bytes", len(data))
	}
}

func checkPos(t *testing.T, label string, lines []string, pos model.CursorPos) {
	t.Helper()
	if pos.Row < 1 || pos.Row > len(lines) {
		t.Errorf("%s: row %d out of bounds (1..%d)", label, pos.Row, len(lines))
		return
	}
	line := lines[pos.Row-1]
	if pos.Col < 0 || (len(line) > 0 && pos.Col >= len(line)) {
		t.Errorf("%s: col %d out of bounds for line %q (len %d)", label, pos.Col, line, len(line))
	}
}
