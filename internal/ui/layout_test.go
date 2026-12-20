package ui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	vimops "vimops"
	"vimops/internal/config"
	"vimops/internal/curriculum"
	"vimops/internal/engine"
	"vimops/internal/game"
	"vimops/internal/model"
)

func TestLayoutFitsTerminalHeight(t *testing.T) {
	tiers, err := curriculum.LoadFromFS(vimops.EmbeddedAssets, "curriculum")
	if err != nil {
		t.Fatalf("load curriculum: %v", err)
	}
	packs, err := game.LoadFromFS(vimops.EmbeddedAssets, "games")
	if err != nil {
		t.Fatalf("load rush packs: %v", err)
	}

	sizes := []struct{ w, h int }{
		{80, 24},
		{100, 30},
		{120, 40},
		{150, 40},
	}

	for _, lang := range []model.Lang{model.LangVI, model.LangEN} {
		for _, sz := range sizes {
			prog := model.NewUserProgress(lang)
			app := NewApp(vimops.EmbeddedAssets, config.Default(), nil, nil, prog, tiers, packs, engine.EnvStatus{Ready: true, NvimVersion: "NVIM v0.13.0"})
			app.Update(tea.WindowSizeMsg{Width: sz.w, Height: sz.h})

			// 1. Home screen
			homeView := app.View()
			if h := lipgloss.Height(homeView); h > sz.h {
				t.Errorf("[%s %dx%d] Home overflow: got %d lines > %d", lang, sz.w, sz.h, h, sz.h)
			}

			// 2. Tutor List (top — must show Tier 1 & Lesson 1.1!)
			app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
			tutorTop := app.View()
			if h := lipgloss.Height(tutorTop); h > sz.h {
				t.Errorf("[%s %dx%d] TutorList top overflow: got %d lines > %d", lang, sz.w, sz.h, h, sz.h)
			}
			wantTier1 := "Tier 1"
			if lang == model.LangVI {
				wantTier1 = "Chặng 1"
			}
			if !strings.Contains(tutorTop, wantTier1) || !strings.Contains(tutorTop, "1.1") {
				t.Errorf("[%s %dx%d] TutorList top missing %q or '1.1'!\n%s", lang, sz.w, sz.h, wantTier1, tutorTop)
			}

			// 3. Tutor List (bottom — press G -> must show the final lesson and fit height!)
			app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'G'}})
			tutorBot := app.View()
			if h := lipgloss.Height(tutorBot); h > sz.h {
				t.Errorf("[%s %dx%d] TutorList bottom overflow: got %d lines > %d", lang, sz.w, sz.h, h, sz.h)
			}
			allLessons := curriculum.FlattenLessons(tiers)
			lastPrefix := strings.Fields(allLessons[len(allLessons)-1].Title.Get(lang))[0]
			if !strings.Contains(tutorBot, lastPrefix) {
				t.Errorf("[%s %dx%d] TutorList bottom missing last lesson prefix %q", lang, sz.w, sz.h, lastPrefix)
			}
			// Cycle through every Tutor category tab (All -> VIM -> CKAD -> CKA -> CKS -> All):
			// each tab must start at its own Tier 1 / Chặng 1 and fit terminal height!
			tutorCats := app.tutorCategories()
			for i := 1; i < len(tutorCats); i++ {
				app.Update(tea.KeyMsg{Type: tea.KeyTab})
				tutorFiltered := app.View()
				if h := lipgloss.Height(tutorFiltered); h > sz.h {
					t.Errorf("[%s %dx%d cat=%s] TutorList filtered overflow: got %d lines > %d", lang, sz.w, sz.h, app.tutorCategory, h, sz.h)
				}
				if !strings.Contains(tutorFiltered, wantTier1) || !strings.Contains(tutorFiltered, "1.1") {
					t.Errorf("[%s %dx%d cat=%s] TutorList tab missing %q or '1.1'", lang, sz.w, sz.h, app.tutorCategory, wantTier1)
				}
			}
			app.Update(tea.KeyMsg{Type: tea.KeyTab}) // wrap back to All

			// 4. Tutor Theory screen
			app.Update(tea.KeyMsg{Type: tea.KeyEnter})
			theoryView := app.View()
			if h := lipgloss.Height(theoryView); h > sz.h {
				t.Errorf("[%s %dx%d] TutorTheory overflow: got %d lines > %d", lang, sz.w, sz.h, h, sz.h)
			}

			// 5. Game Menu
			app.Update(tea.KeyMsg{Type: tea.KeyEsc})
			app.Update(tea.KeyMsg{Type: tea.KeyEsc})
			app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
			gameView := app.View()
			if h := lipgloss.Height(gameView); h > sz.h {
				t.Errorf("[%s %dx%d] GameMenu overflow: got %d lines > %d", lang, sz.w, sz.h, h, sz.h)
			}
			if !strings.Contains(gameView, "60s") {
				t.Errorf("[%s %dx%d] GameMenu missing '60s' Rush pack", lang, sz.w, sz.h)
			}
			if sz.w >= 120 && len(packs) > 0 && !strings.Contains(gameView, packs[0].Title.Get(lang)) {
				t.Errorf("[%s %dx%d] GameMenu truncated full pack title %q!\n%s", lang, sz.w, sz.h, packs[0].Title.Get(lang), gameView)
			}
			// Cycle game category filter and ensure zero overflow
			app.Update(tea.KeyMsg{Type: tea.KeyTab})
			gameFiltered := app.View()
			if h := lipgloss.Height(gameFiltered); h > sz.h {
				t.Errorf("[%s %dx%d] GameMenu filtered overflow: got %d lines > %d", lang, sz.w, sz.h, h, sz.h)
			}
			app.Update(tea.KeyMsg{Type: tea.KeyShiftTab})

			// 6. Rush Pre-Game Setup Lobby + ephemeral reset check
			app.Update(tea.KeyMsg{Type: tea.KeyEnter})
			if app.screen != screenRushSetup {
				t.Fatalf("[%s %dx%d] expected screenRushSetup after Enter on GameMenu, got %d", lang, sz.w, sz.h, app.screen)
			}
			setupView := app.View()
			if h := lipgloss.Height(setupView); h > sz.h {
				t.Errorf("[%s %dx%d] RushSetup overflow: got %d lines > %d", lang, sz.w, sz.h, h, sz.h)
			}
			// Mutate difficulty (l), duration (j, l), mode (j), order (j), hints (j, l)
			app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}}) // Full -> Beginner
			app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
			app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}}) // 60s -> 90s
			app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}}) // Mode
			app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}}) // Order
			app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}}) // Hints
			app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}}) // On -> Off
			if app.rushOpts.Difficulty != model.FilterBeginner || app.rushOpts.DurationSec != 90 || app.rushOpts.ShowHints {
				t.Errorf("[%s] expected Lobby edits to apply (beginner, 90s, hints=false), got %+v", lang, app.rushOpts)
			}
			if app.progress.Lang != lang {
				t.Errorf("[%s] pressing 'l' in RushSetup must NOT toggle language!", lang)
			}
			// Exit Lobby and re-enter: settings MUST reset to pack defaults!
			app.Update(tea.KeyMsg{Type: tea.KeyEsc})
			app.Update(tea.KeyMsg{Type: tea.KeyEnter})
			if app.rushOpts.Difficulty != model.FilterFull || app.rushOpts.DurationSec != 60 || !app.rushOpts.ShowHints {
				t.Errorf("[%s] expected Lobby options to reset to defaults on re-enter, got %+v", lang, app.rushOpts)
			}
			app.Update(tea.KeyMsg{Type: tea.KeyEsc})

			// 7. Stats screen — all 3 tabs (Overview, Analytics, Match History)
			prog.GameHistory = []model.GameRunRecord{
				{
					PlayedAt:     time.Now(),
					PackID:       "json-config-rush",
					PackTitle:    "60s JSON Config Rush",
					Difficulty:   model.FilterBeginner,
					DurationSec:  30,
					Score:        950,
					TasksCleared: 6,
					MaxCombo:     4,
					ElapsedMs:    30000,
					Medal:        model.MedalSilver,
				},
				{
					PlayedAt:     time.Now().Add(-time.Hour),
					PackID:       "master-certification-exam",
					PackTitle:    "Master Certification Exam",
					Difficulty:   model.FilterFull,
					DurationSec:  180,
					ExamMode:     true,
					Score:        2100,
					TasksCleared: 8,
					MaxCombo:     5,
					ElapsedMs:    120000,
					Medal:        model.MedalGold,
				},
			}
			app.Update(tea.KeyMsg{Type: tea.KeyEsc})
			app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
			for tab := 0; tab < 3; tab++ {
				statsView := app.View()
				if h := lipgloss.Height(statsView); h > sz.h {
					t.Errorf("[%s %dx%d] Stats tab %d overflow: got %d lines > %d", lang, sz.w, sz.h, tab, h, sz.h)
				}
				if tab == 2 {
					// Cycle history filter with 'f'
					app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}})
					filteredView := app.View()
					if h := lipgloss.Height(filteredView); h > sz.h {
						t.Errorf("[%s %dx%d] Stats history filtered overflow: got %d lines > %d", lang, sz.w, sz.h, h, sz.h)
					}
				}
				app.Update(tea.KeyMsg{Type: tea.KeyTab})
			}
		}
	}
}

func TestRushSetupBlocksZeroTaskDifficulty(t *testing.T) {
	tiers, err := curriculum.LoadFromFS(vimops.EmbeddedAssets, "curriculum")
	if err != nil {
		t.Fatalf("load curriculum: %v", err)
	}
	packs, err := game.LoadFromFS(vimops.EmbeddedAssets, "games")
	if err != nil {
		t.Fatalf("load rush packs: %v", err)
	}

	prog := model.NewUserProgress(model.LangEN)
	app := NewApp(vimops.EmbeddedAssets, config.Default(), nil, nil, prog, tiers, packs, engine.EnvStatus{Ready: true})
	masterOnlyPack := model.RushPack{
		ID:         "synthetic-master-only",
		Difficulty: model.DiffMaster,
		Title:      model.BilingualText{EN: "Master Only", VI: "Chỉ Master"},
		Tasks: []model.RushTask{
			{
				ID:         "m1",
				Difficulty: model.DiffMaster,
				Prompt:     model.BilingualText{EN: "Test", VI: "Test"},
				Hint:       model.BilingualText{EN: "Hint", VI: "Hint"},
			},
		},
	}
	app.openRushSetup(masterOnlyPack)
	app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}}) // Full -> Beginner (0 tasks)
	app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if app.activeSession != nil {
		t.Fatalf("expected zero-task difficulty to block Neovim launch")
	}
	if app.lastErr == "" {
		t.Fatalf("expected warning message when launching 0-task difficulty")
	}
}
