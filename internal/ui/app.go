package ui

import (
	"fmt"
	"io/fs"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"vimops/internal/config"
	"vimops/internal/curriculum"
	"vimops/internal/engine"
	"vimops/internal/game"
	"vimops/internal/logger"
	"vimops/internal/model"
	"vimops/internal/storage"
)

type screen int

const (
	screenHome screen = iota
	screenTutorList
	screenTutorTheory
	screenGameMenu
	screenRushSetup
	screenResult
	screenStats
)

type nvimDoneMsg struct {
	err error
}

// App is the root Bubble Tea model for VimOps.
type App struct {
	assets    fs.FS
	cfg       config.Config
	log       *logger.Logger
	store     *storage.Store
	progress  *model.UserProgress
	env       engine.EnvStatus
	tiers     []model.Tier
	lessons   []model.Lesson
	rushPacks []model.RushPack

	screen       screen
	returnScreen screen
	width        int
	height       int

	homeCursor    int
	tutorCursor   int
	gameCursor    int
	setupCursor   int
	theoryScroll  int
	statsScroll   int
	statsTab      int
	historyScope  string // "", "tutor", "game"
	historyFilter model.DifficultyFilter
	tutorCategory string
	gameCategory  string

	activeLesson  *model.Lesson
	activePack    *model.RushPack
	rushOpts      model.RushRunOptions
	activeSession *engine.PreparedSession

	lastResult model.SessionResult
	lastXP     int
	lastErr    string
}

// NewApp initializes the Bubble Tea shell with loaded config, curriculum, rush packs, and progress.
func NewApp(assets fs.FS, cfg config.Config, log *logger.Logger, store *storage.Store, progress *model.UserProgress, tiers []model.Tier, packs []model.RushPack, env engine.EnvStatus) *App {
	app := &App{
		assets:    assets,
		cfg:       cfg,
		log:       log,
		store:     store,
		progress:  progress,
		env:       env,
		tiers:     tiers,
		lessons:   curriculum.FlattenLessons(tiers),
		rushPacks: packs,
		screen:    screenHome,
		width:     96,
		height:    32,
	}
	defCat := strings.ToLower(strings.TrimSpace(cfg.DefaultCategory))
	if defCat != "" {
		if containsString(app.tutorCategories(), defCat) {
			app.tutorCategory = defCat
		}
		if containsString(app.gameCategories(), defCat) {
			app.gameCategory = defCat
		}
	}
	return app
}

func containsString(list []string, target string) bool {
	for _, v := range list {
		if v == target {
			return true
		}
	}
	return false
}

func (a *App) tutorCategories() []string {
	cats := []string{""}
	seen := map[string]bool{"": true}
	for _, t := range a.tiers {
		c := t.EffectiveCategory()
		if !seen[c] {
			seen[c] = true
			cats = append(cats, c)
		}
	}
	return cats
}

func (a *App) filteredTutorData() ([]model.Tier, []model.Lesson) {
	if a.tutorCategory == "" {
		return a.tiers, a.lessons
	}
	var tiers []model.Tier
	var lessons []model.Lesson
	for _, t := range a.tiers {
		if t.EffectiveCategory() == a.tutorCategory {
			tiers = append(tiers, t)
			lessons = append(lessons, t.Lessons...)
		}
	}
	return tiers, lessons
}

func (a *App) gameCategories() []string {
	cats := []string{""}
	seen := map[string]bool{"": true}
	for _, p := range a.rushPacks {
		c := p.EffectiveCategory()
		if !seen[c] {
			seen[c] = true
			cats = append(cats, c)
		}
	}
	return cats
}

func (a *App) filteredRushPacks() []model.RushPack {
	if a.gameCategory == "" {
		return a.rushPacks
	}
	var out []model.RushPack
	for _, p := range a.rushPacks {
		if p.EffectiveCategory() == a.gameCategory {
			out = append(out, p)
		}
	}
	return out
}

func cycleCategory(cats []string, current string, delta int) string {
	if len(cats) == 0 {
		return ""
	}
	idx := 0
	for i, c := range cats {
		if c == current {
			idx = i
			break
		}
	}
	idx = (idx + delta + len(cats)) % len(cats)
	return cats[idx]
}

func (a *App) Init() tea.Cmd {
	return nil
}

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		return a, nil

	case nvimDoneMsg:
		if a.activeSession != nil {
			res := a.activeSession.CollectResult()
			a.activeSession = nil
			a.lastResult = res
			if msg.err != nil && !res.Completed && !res.Aborted {
				a.lastErr = msg.err.Error()
			} else {
				a.lastErr = ""
			}
			if a.activeLesson != nil {
				cat := ""
				if tier := a.findTierForLesson(a.activeLesson.TierID); tier != nil {
					cat = tier.EffectiveCategory()
				}
				a.lastXP = storage.RecordLessonSession(a.progress, res, a.activeLesson.Title.Get(a.progress.Lang), cat)
			} else if a.activePack != nil {
				a.lastXP = storage.RecordGameResult(a.progress, res, a.activePack.Title.Get(a.progress.Lang), a.rushOpts)
			}
			if a.store != nil {
				_ = a.store.Save(a.progress)
			}
			a.screen = screenResult
		}
		return a, nil

	case tea.KeyMsg:
		return a.handleKey(msg)
	}
	return a, nil
}

func (a *App) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	k := msg.String()

	if k == "ctrl+c" {
		a.saveProgress()
		return a, tea.Quit
	}

	if k == "L" || (k == "l" && a.screen != screenResult && a.screen != screenRushSetup && a.screen != screenStats) {
		a.toggleLanguage()
		return a, nil
	}

	switch a.screen {
	case screenHome:
		return a.handleHomeKey(k)
	case screenTutorList:
		return a.handleTutorListKey(k)
	case screenTutorTheory:
		return a.handleTutorTheoryKey(k)
	case screenGameMenu:
		return a.handleGameMenuKey(k)
	case screenRushSetup:
		return a.handleRushSetupKey(k)
	case screenResult:
		return a.handleResultKey(k)
	case screenStats:
		return a.handleStatsKey(k)
	}
	return a, nil
}

func (a *App) handleHomeKey(k string) (tea.Model, tea.Cmd) {
	const itemCount = 5
	switch k {
	case "q":
		a.saveProgress()
		return a, tea.Quit
	case "up", "k":
		a.homeCursor = (a.homeCursor - 1 + itemCount) % itemCount
	case "down", "j":
		a.homeCursor = (a.homeCursor + 1) % itemCount
	case "1":
		a.homeCursor = 0
		a.screen = screenTutorList
	case "2":
		a.homeCursor = 1
		a.screen = screenGameMenu
	case "3":
		a.homeCursor = 2
		a.statsScroll = 0
		a.statsTab = 0
		a.screen = screenStats
	case "4":
		a.toggleLanguage()
	case "5":
		a.saveProgress()
		return a, tea.Quit
	case "enter", " ":
		switch a.homeCursor {
		case 0:
			a.screen = screenTutorList
		case 1:
			a.screen = screenGameMenu
		case 2:
			a.statsScroll = 0
			a.statsTab = 0
			a.screen = screenStats
		case 3:
			a.toggleLanguage()
		case 4:
			a.saveProgress()
			return a, tea.Quit
		}
	}
	return a, nil
}

func (a *App) handleTutorListKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "tab", "]":
		a.tutorCategory = cycleCategory(a.tutorCategories(), a.tutorCategory, 1)
		a.tutorCursor = 0
		a.lastErr = ""
		return a, nil
	case "shift+tab", "[":
		a.tutorCategory = cycleCategory(a.tutorCategories(), a.tutorCategory, -1)
		a.tutorCursor = 0
		a.lastErr = ""
		return a, nil
	}

	_, visibleLessons := a.filteredTutorData()
	if len(visibleLessons) == 0 {
		if k == "esc" || k == "b" || k == "q" {
			a.screen = screenHome
		}
		return a, nil
	}
	if a.tutorCursor >= len(visibleLessons) {
		a.tutorCursor = len(visibleLessons) - 1
	}
	switch k {
	case "esc", "b", "q":
		a.lastErr = ""
		a.screen = screenHome
	case "up", "k":
		if a.tutorCursor > 0 {
			a.tutorCursor--
		}
	case "down", "j":
		if a.tutorCursor < len(visibleLessons)-1 {
			a.tutorCursor++
		}
	case "g":
		a.tutorCursor = 0
	case "G":
		a.tutorCursor = len(visibleLessons) - 1
	case "enter", " ":
		lesson := visibleLessons[a.tutorCursor]
		a.activeLesson = &lesson
		a.activePack = nil
		a.theoryScroll = 0
		a.lastErr = ""
		a.screen = screenTutorTheory
	case "p":
		lesson := visibleLessons[a.tutorCursor]
		a.activeLesson = &lesson
		a.activePack = nil
		a.returnScreen = screenTutorList
		return a.launchLesson(lesson)
	}
	return a, nil
}

func (a *App) handleTutorTheoryKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "esc", "b", "q":
		a.lastErr = ""
		a.theoryScroll = 0
		a.screen = screenTutorList
	case "up", "k":
		if a.theoryScroll > 0 {
			a.theoryScroll--
		}
	case "down", "j":
		a.theoryScroll++
	case "g":
		a.theoryScroll = 0
	case "enter", " ", "p":
		if a.activeLesson != nil {
			a.returnScreen = screenTutorTheory
			return a.launchLesson(*a.activeLesson)
		}
	case "r":
		if a.activeLesson != nil {
			a.returnScreen = screenTutorTheory
			return a.launchLessonAt(*a.activeLesson, 1)
		}
	}
	return a, nil
}

func (a *App) handleGameMenuKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "tab", "]":
		a.gameCategory = cycleCategory(a.gameCategories(), a.gameCategory, 1)
		a.gameCursor = 0
		a.lastErr = ""
		return a, nil
	case "shift+tab", "[":
		a.gameCategory = cycleCategory(a.gameCategories(), a.gameCategory, -1)
		a.gameCursor = 0
		a.lastErr = ""
		return a, nil
	}

	visiblePacks := a.filteredRushPacks()
	if len(visiblePacks) == 0 {
		if k == "esc" || k == "b" || k == "q" {
			a.screen = screenHome
		}
		return a, nil
	}
	if a.gameCursor >= len(visiblePacks) {
		a.gameCursor = len(visiblePacks) - 1
	}
	switch k {
	case "esc", "b", "q":
		a.lastErr = ""
		a.screen = screenHome
	case "up", "k":
		if a.gameCursor > 0 {
			a.gameCursor--
		}
	case "down", "j":
		if a.gameCursor < len(visiblePacks)-1 {
			a.gameCursor++
		}
	case "enter", " ":
		a.openRushSetup(visiblePacks[a.gameCursor])
	}
	return a, nil
}

func (a *App) activePackCheckpoint(packID string) *model.GameCheckpoint {
	rec, ok := a.progress.Games[packID]
	if !ok || rec.Checkpoint == nil || len(rec.Checkpoint.Deck) == 0 || rec.Checkpoint.DeckPos < 1 {
		return nil
	}
	return rec.Checkpoint
}

func (a *App) checkpointMatchesOpts(cp *model.GameCheckpoint) bool {
	if cp == nil {
		return false
	}
	cpDiff := cp.Difficulty
	if cpDiff == "" {
		cpDiff = model.FilterFull
	}
	optDiff := a.rushOpts.Difficulty
	if optDiff == "" {
		optDiff = model.FilterFull
	}
	return cpDiff == optDiff &&
		cp.DurationSec == a.rushOpts.DurationSec &&
		cp.StopOnComplete == a.rushOpts.StopOnComplete &&
		cp.PerTaskTimer == a.rushOpts.PerTaskTimer &&
		cp.Shuffle == a.rushOpts.Shuffle
}

func (a *App) openRushSetup(pack model.RushPack) {
	p := pack
	a.activePack = &p
	a.activeLesson = nil
	a.rushOpts = p.DefaultRunOptions()
	if cp := a.activePackCheckpoint(p.ID); cp != nil {
		diff := cp.Difficulty
		if diff == "" {
			diff = model.FilterFull
		}
		a.rushOpts = model.RushRunOptions{
			Difficulty:     diff,
			DurationSec:    cp.DurationSec,
			StopOnComplete: cp.StopOnComplete,
			PerTaskTimer:   cp.PerTaskTimer,
			Shuffle:        cp.Shuffle,
			ShowHints:      cp.ShowHints,
		}
	}
	a.setupCursor = 0
	a.lastErr = ""
	a.returnScreen = screenGameMenu
	a.screen = screenRushSetup
}

func (a *App) resetRushSession() {
	a.activePack = nil
	a.rushOpts = model.RushRunOptions{}
	a.setupCursor = 0
	a.lastErr = ""
}

func (a *App) handleRushSetupKey(k string) (tea.Model, tea.Cmd) {
	if a.activePack == nil {
		a.screen = screenGameMenu
		return a, nil
	}
	const rowCount = 5
	switch k {
	case "esc", "b", "q":
		a.resetRushSession()
		a.screen = screenGameMenu
	case "up", "k":
		a.setupCursor = (a.setupCursor - 1 + rowCount) % rowCount
	case "down", "j":
		a.setupCursor = (a.setupCursor + 1) % rowCount
	case "left", "h":
		a.adjustRushOption(-1)
	case "right", "l":
		a.adjustRushOption(1)
	case "r":
		a.rushOpts = a.activePack.DefaultRunOptions()
		a.lastErr = ""
	case "c":
		if cp := a.activePackCheckpoint(a.activePack.ID); cp != nil {
			diff := cp.Difficulty
			if diff == "" {
				diff = model.FilterFull
			}
			a.rushOpts = model.RushRunOptions{
				Difficulty:     diff,
				DurationSec:    cp.DurationSec,
				StopOnComplete: cp.StopOnComplete,
				PerTaskTimer:   cp.PerTaskTimer,
				Shuffle:        cp.Shuffle,
				ShowHints:      cp.ShowHints,
			}
			a.lastErr = ""
			return a.launchRushPackWithResume(*a.activePack, a.rushOpts, cp)
		}
	case "n":
		matched := game.FilterPackTasks(*a.activePack, a.rushOpts.Difficulty)
		if len(matched) == 0 {
			s := getStrings(a.progress.Lang)
			a.lastErr = s.SetupEmptyWarn
			return a, nil
		}
		a.lastErr = ""
		return a.launchRushPack(*a.activePack, a.rushOpts)
	case "enter", " ":
		matched := game.FilterPackTasks(*a.activePack, a.rushOpts.Difficulty)
		if len(matched) == 0 {
			s := getStrings(a.progress.Lang)
			a.lastErr = s.SetupEmptyWarn
			return a, nil
		}
		a.lastErr = ""
		if cp := a.activePackCheckpoint(a.activePack.ID); cp != nil && a.checkpointMatchesOpts(cp) {
			return a.launchRushPackWithResume(*a.activePack, a.rushOpts, cp)
		}
		return a.launchRushPack(*a.activePack, a.rushOpts)
	}
	return a, nil
}

func (a *App) adjustRushOption(delta int) {
	if a.activePack == nil {
		return
	}
	a.lastErr = ""
	switch a.setupCursor {
	case 0: // Difficulty
		a.rushOpts.Difficulty = cycleDifficultyFilter(a.rushOpts.Difficulty, delta)
	case 1: // Duration
		a.rushOpts.DurationSec = cycleDurationPreset(a.rushOpts.DurationSec, a.activePack.EffectiveDuration(), delta)
	case 2: // Mode (Endless Rush -> Exam Total -> Exam Per-Task)
		curMode := 0
		if a.rushOpts.StopOnComplete && a.rushOpts.PerTaskTimer {
			curMode = 2
		} else if a.rushOpts.StopOnComplete {
			curMode = 1
		}
		nextMode := (curMode + delta + 3) % 3
		switch nextMode {
		case 0:
			a.rushOpts.StopOnComplete = false
			a.rushOpts.PerTaskTimer = false
		case 1:
			a.rushOpts.StopOnComplete = true
			a.rushOpts.PerTaskTimer = false
		case 2:
			a.rushOpts.StopOnComplete = true
			a.rushOpts.PerTaskTimer = true
		}
	case 3: // Order (Shuffle vs Sequential)
		a.rushOpts.Shuffle = !a.rushOpts.Shuffle
	case 4: // Hints (On vs Off)
		a.rushOpts.ShowHints = !a.rushOpts.ShowHints
	}
}

func cycleDifficultyFilter(cur model.DifficultyFilter, delta int) model.DifficultyFilter {
	order := []model.DifficultyFilter{
		model.FilterFull,
		model.FilterBeginner,
		model.FilterIntermediate,
		model.FilterAdvanced,
		model.FilterMaster,
	}
	idx := 0
	for i, d := range order {
		if d == cur {
			idx = i
			break
		}
	}
	idx = (idx + delta + len(order)) % len(order)
	return order[idx]
}

func durationPresets(packDefault int) []int {
	presets := []int{30, 60, 90, 120, 180}
	if packDefault > 0 {
		found := false
		for _, v := range presets {
			if v == packDefault {
				found = true
				break
			}
		}
		if !found {
			presets = append(presets, packDefault)
			sort.Ints(presets)
		}
	}
	return append(presets, 0) // 0 = Untimed (∞)
}

func cycleDurationPreset(cur, packDefault, delta int) int {
	presets := durationPresets(packDefault)
	idx := 0
	for i, v := range presets {
		if v == cur {
			idx = i
			break
		}
	}
	idx = (idx + delta + len(presets)) % len(presets)
	return presets[idx]
}

func cycleHistoryScope(cur string) string {
	switch cur {
	case "":
		return "tutor"
	case "tutor":
		return "game"
	default:
		return ""
	}
}

func cycleHistoryFilter(cur model.DifficultyFilter) model.DifficultyFilter {
	order := []model.DifficultyFilter{
		"",
		model.FilterFull,
		model.FilterBeginner,
		model.FilterIntermediate,
		model.FilterAdvanced,
		model.FilterMaster,
	}
	for i, f := range order {
		if f == cur {
			return order[(i+1)%len(order)]
		}
	}
	return ""
}

func (a *App) handleResultKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "r":
		if a.activeLesson != nil {
			return a.launchLesson(*a.activeLesson)
		}
		if a.activePack != nil {
			if cp := a.activePackCheckpoint(a.activePack.ID); cp != nil {
				return a.launchRushPackWithResume(*a.activePack, a.rushOpts, cp)
			}
			return a.launchRushPack(*a.activePack, a.rushOpts)
		}
	case "n":
		if a.activeLesson != nil {
			visTiers, visLessons := a.filteredTutorData()
			if next, ok := curriculum.FindNextLesson(visTiers, a.activeLesson.ID); ok {
				a.activeLesson = next
				for i, l := range visLessons {
					if l.ID == next.ID {
						a.tutorCursor = i
						break
					}
				}
				a.lastErr = ""
				a.theoryScroll = 0
				a.screen = screenTutorTheory
				return a, nil
			}
		} else if a.activePack != nil {
			visPacks := a.filteredRushPacks()
			if a.gameCursor+1 < len(visPacks) {
				a.gameCursor++
				a.openRushSetup(visPacks[a.gameCursor])
				return a, nil
			}
		}
	case "enter", "b", "esc", "q":
		a.lastErr = ""
		if a.activeLesson != nil {
			a.screen = screenTutorList
		} else {
			a.resetRushSession()
			a.screen = screenGameMenu
		}
	}
	return a, nil
}

func (a *App) handleStatsKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "esc", "b", "q", "enter":
		a.statsScroll = 0
		a.screen = screenHome
	case "tab", "right", "l":
		a.statsTab = (a.statsTab + 1) % 3
		a.statsScroll = 0
	case "shift+tab", "left", "h":
		a.statsTab = (a.statsTab + 2) % 3
		a.statsScroll = 0
	case "1":
		a.statsTab = 0
		a.statsScroll = 0
	case "2":
		a.statsTab = 1
		a.statsScroll = 0
	case "3":
		a.statsTab = 2
		a.statsScroll = 0
	case "m":
		if a.statsTab == 2 {
			a.historyScope = cycleHistoryScope(a.historyScope)
			a.statsScroll = 0
		}
	case "f":
		if a.statsTab == 2 {
			a.historyFilter = cycleHistoryFilter(a.historyFilter)
			a.statsScroll = 0
		}
	case "up", "k":
		if a.statsScroll > 0 {
			a.statsScroll--
		}
	case "down", "j":
		a.statsScroll++
	case "g":
		a.statsScroll = 0
	}
	return a, nil
}

func (a *App) lessonResumeExercise(l model.Lesson) int {
	rec, ok := a.progress.Lessons[l.ID]
	if !ok || rec.Completed || rec.ExercisesCompleted <= 0 || rec.ExercisesCompleted >= len(l.Exercises) {
		return 1
	}
	return rec.ExercisesCompleted + 1
}

func (a *App) launchLesson(lesson model.Lesson) (tea.Model, tea.Cmd) {
	return a.launchLessonAt(lesson, a.lessonResumeExercise(lesson))
}

func (a *App) launchLessonAt(lesson model.Lesson, startExercise int) (tea.Model, tea.Cmd) {
	spec := engine.LessonToSpecAt(lesson, a.progress.Lang, a.cfg, startExercise)
	return a.launchSpec(spec)
}

func (a *App) launchRushPack(pack model.RushPack, opts model.RushRunOptions) (tea.Model, tea.Cmd) {
	return a.launchRushPackWithResume(pack, opts, nil)
}

func (a *App) launchRushPackWithResume(pack model.RushPack, opts model.RushRunOptions, resume *model.GameCheckpoint) (tea.Model, tea.Cmd) {
	spec := engine.RushPackToSpecWithResume(pack, opts, a.progress.Lang, a.cfg, resume)
	return a.launchSpec(spec)
}

func (a *App) launchSpec(spec model.SessionSpec) (tea.Model, tea.Cmd) {
	prepared, err := engine.Prepare(a.assets, spec, a.cfg, a.log)
	if err != nil {
		a.lastErr = err.Error()
		a.log.Printf("launchSpec error: %v", err)
		a.env = engine.CheckEnvironment(a.cfg.NvimPath)
		return a, nil
	}
	a.lastErr = ""
	a.activeSession = prepared
	return a, tea.ExecProcess(prepared.Cmd, func(err error) tea.Msg {
		return nvimDoneMsg{err: err}
	})
}

func (a *App) toggleLanguage() {
	a.progress.Lang = a.progress.Lang.Toggle()
	a.saveProgress()
}

func (a *App) saveProgress() {
	if a.store != nil {
		_ = a.store.Save(a.progress)
	}
}

func (a *App) completedLessonCount() (done int, total int) {
	total = len(a.lessons)
	for _, l := range a.lessons {
		if rec, ok := a.progress.Lessons[l.ID]; ok && rec.Completed {
			done++
		}
	}
	return done, total
}

func (a *App) contentWidth() int {
	w := a.width - 4
	if w < 60 {
		w = 60
	}
	if w > 136 {
		w = 136
	}
	return w
}

func (a *App) View() string {
	switch a.screen {
	case screenHome:
		return a.viewHome()
	case screenTutorList:
		return a.viewTutorList()
	case screenTutorTheory:
		return a.viewTutorTheory()
	case screenGameMenu:
		return a.viewGameMenu()
	case screenRushSetup:
		return a.viewRushSetup()
	case screenResult:
		return a.viewResult()
	case screenStats:
		return a.viewStats()
	default:
		return a.viewHome()
	}
}

func (a *App) formatDifficulty(d model.GameDifficulty, s Strings) string {
	switch d {
	case model.DiffBeginner:
		return styleSuccess.Render(s.DiffBeginner)
	case model.DiffIntermediate:
		return styleGold.Render(s.DiffIntermediate)
	case model.DiffAdvanced:
		return styleBronze.Render(s.DiffAdvanced)
	case model.DiffMaster:
		return styleDanger.Render(s.DiffMaster)
	default:
		return string(d)
	}
}

func (a *App) medalCounts() (gold, silver, bronze int) {
	for _, rec := range a.progress.Lessons {
		switch rec.BestMedal {
		case model.MedalGold:
			gold++
		case model.MedalSilver:
			silver++
		case model.MedalBronze:
			bronze++
		}
	}
	for _, rec := range a.progress.Games {
		switch rec.BestMedal {
		case model.MedalGold:
			gold++
		case model.MedalSilver:
			silver++
		case model.MedalBronze:
			bronze++
		}
	}
	return
}

func (a *App) findTierForLesson(tierID string) *model.Tier {
	for i := range a.tiers {
		if a.tiers[i].ID == tierID {
			return &a.tiers[i]
		}
	}
	return nil
}

func (a *App) nextLabel(s Strings) string {
	if a.activeLesson != nil {
		visTiers, _ := a.filteredTutorData()
		if next, ok := curriculum.FindNextLesson(visTiers, a.activeLesson.ID); ok {
			return fmt.Sprintf("%s: %s", s.ActionNext, next.Title.Get(a.progress.Lang))
		}
	}
	if a.activePack != nil {
		visPacks := a.filteredRushPacks()
		if a.gameCursor+1 < len(visPacks) {
			return fmt.Sprintf("%s: %s", s.ActionNext, visPacks[a.gameCursor+1].Title.Get(a.progress.Lang))
		}
	}
	return ""
}
