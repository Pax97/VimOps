package ui

import (
	"fmt"
	"io/fs"
	"sort"

	tea "github.com/charmbracelet/bubbletea"

	"vimmaster/internal/config"
	"vimmaster/internal/curriculum"
	"vimmaster/internal/engine"
	"vimmaster/internal/game"
	"vimmaster/internal/logger"
	"vimmaster/internal/model"
	"vimmaster/internal/storage"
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

// App is the root Bubble Tea model for VimMaster.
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
	historyFilter model.DifficultyFilter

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
	return &App{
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
				a.lastXP = storage.RecordLessonResult(a.progress, res)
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
	if len(a.lessons) == 0 {
		if k == "esc" || k == "b" || k == "q" {
			a.screen = screenHome
		}
		return a, nil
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
		if a.tutorCursor < len(a.lessons)-1 {
			a.tutorCursor++
		}
	case "g":
		a.tutorCursor = 0
	case "G":
		a.tutorCursor = len(a.lessons) - 1
	case "enter", " ":
		lesson := a.lessons[a.tutorCursor]
		a.activeLesson = &lesson
		a.activePack = nil
		a.theoryScroll = 0
		a.lastErr = ""
		a.screen = screenTutorTheory
	case "p":
		lesson := a.lessons[a.tutorCursor]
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
	}
	return a, nil
}

func (a *App) handleGameMenuKey(k string) (tea.Model, tea.Cmd) {
	if len(a.rushPacks) == 0 {
		if k == "esc" || k == "b" || k == "q" {
			a.screen = screenHome
		}
		return a, nil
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
		if a.gameCursor < len(a.rushPacks)-1 {
			a.gameCursor++
		}
	case "enter", " ":
		a.openRushSetup(a.rushPacks[a.gameCursor])
	}
	return a, nil
}

func (a *App) openRushSetup(pack model.RushPack) {
	p := pack
	a.activePack = &p
	a.activeLesson = nil
	a.rushOpts = p.DefaultRunOptions()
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
	case "enter", " ":
		matched := game.FilterPackTasks(*a.activePack, a.rushOpts.Difficulty)
		if len(matched) == 0 {
			s := getStrings(a.progress.Lang)
			a.lastErr = s.SetupEmptyWarn
			return a, nil
		}
		a.lastErr = ""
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
	case 2: // Mode (Endless Rush vs Exam)
		a.rushOpts.StopOnComplete = !a.rushOpts.StopOnComplete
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
			return a.launchRushPack(*a.activePack, a.rushOpts)
		}
	case "n":
		if a.activeLesson != nil {
			if next, ok := curriculum.FindNextLesson(a.tiers, a.activeLesson.ID); ok {
				a.activeLesson = next
				for i, l := range a.lessons {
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
		} else if a.activePack != nil && a.gameCursor+1 < len(a.rushPacks) {
			a.gameCursor++
			a.openRushSetup(a.rushPacks[a.gameCursor])
			return a, nil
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

func (a *App) launchLesson(lesson model.Lesson) (tea.Model, tea.Cmd) {
	spec := engine.LessonToSpec(lesson, a.progress.Lang, a.cfg)
	return a.launchSpec(spec)
}

func (a *App) launchRushPack(pack model.RushPack, opts model.RushRunOptions) (tea.Model, tea.Cmd) {
	spec := engine.RushPackToSpec(pack, opts, a.progress.Lang, a.cfg)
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
		if next, ok := curriculum.FindNextLesson(a.tiers, a.activeLesson.ID); ok {
			return fmt.Sprintf("%s: %s", s.ActionNext, next.Title.Get(a.progress.Lang))
		}
	}
	if a.activePack != nil && a.gameCursor+1 < len(a.rushPacks) {
		return fmt.Sprintf("%s: %s", s.ActionNext, a.rushPacks[a.gameCursor+1].Title.Get(a.progress.Lang))
	}
	return ""
}
