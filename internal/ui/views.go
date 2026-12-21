package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"vimops/internal/game"
	"vimops/internal/model"
	"vimops/internal/storage"
)

func (a *App) viewHome() string {
	s := getStrings(a.progress.Lang)
	w := a.contentWidth()
	compact := a.height < 30

	var sections []string

	banner := styleBanner.Render(" VIMOPS ") + "  " + styleSubtitle.Render(truncateText(s.AppTagline, w-14))
	sections = append(sections, banner)

	// Status bar card: XP, Rank, Tutor Progress, Neovim status
	done, total := a.completedLessonCount()
	gold, silver, bronze := a.medalCounts()
	envLine := ""
	if a.env.Ready {
		envLine = styleSuccess.Render("● " + s.EnvReady + ": " + a.env.NvimVersion)
	} else {
		envLine = styleDanger.Render("● "+s.EnvMissing) + "\n" + styleMuted.Render("  "+s.EnvInstallHint)
	}

	statusBody := strings.Join([]string{
		fmt.Sprintf("%s: %s   |   XP: %s   |   %s %d  %s %d  %s %d",
			styleSection.Render(s.RankLabel),
			styleTitle.Render(getRank(a.progress.TotalXP, a.progress.Lang)),
			styleGold.Render(fmt.Sprintf("%d", a.progress.TotalXP)),
			styleGold.Render("★"), gold,
			styleSilver.Render("◆"), silver,
			styleBronze.Render("●"), bronze,
		),
		fmt.Sprintf("%s: %s", styleSection.Render(s.ProgressSummary), renderProgressBar(done, total, 22)),
		envLine,
	}, "\n")

	cardStyle := styleCard
	hiCardStyle := styleHighlightCard
	if compact {
		cardStyle = styleListCard
		hiCardStyle = styleCompactCard
	}
	sections = append(sections, cardStyle.Width(w).Render(statusBody))

	menuItems := []struct {
		title string
		desc  string
	}{
		{s.MenuTutorTitle, s.MenuTutorDesc},
		{s.MenuGameTitle, s.MenuGameDesc},
		{s.MenuStatsTitle, s.MenuStatsDesc},
		{s.MenuLangTitle, s.MenuLangDesc},
		{s.MenuQuitTitle, s.MenuQuitDesc},
	}

	innerW := w - 6
	var menuLines []string
	for i, item := range menuItems {
		desc := truncateText(item.desc, innerW-3)
		if i == a.homeCursor {
			menuLines = append(menuLines,
				styleSelected.Render(" ▶ "+truncateText(item.title, innerW-4)+" ")+"\n   "+styleSubtitle.Render(desc),
			)
		} else {
			menuLines = append(menuLines,
				styleItem.Render("   "+truncateText(item.title, innerW-4))+"\n   "+styleMuted.Render(desc),
			)
		}
	}

	sep := "\n\n"
	if compact {
		sep = "\n"
	}
	sections = append(sections, hiCardStyle.Width(w).Render(strings.Join(menuLines, sep)))
	sections = append(sections, styleFooter.Render(truncateText(s.FooterHome, w)))

	out := strings.Join(sections, "\n")
	return lipgloss.NewStyle().Padding(0, 2).Render(out)
}

func renderCategoryBar(s Strings, cats []string, active string, maxWidth int) string {
	prefix := styleMuted.Render(s.CategoryLabel + ": ")
	sep := styleMuted.Render(" · ")

	formatItem := func(c string) string {
		label := s.CategoryAll
		if c != "" {
			label = strings.ToUpper(c)
		}
		if c == active {
			return styleKeyBadge.Render("[" + label + "]")
		}
		return styleMuted.Render(label)
	}

	parts := make([]string, len(cats))
	activeIdx := 0
	for i, c := range cats {
		parts[i] = formatItem(c)
		if c == active {
			activeIdx = i
		}
	}

	fullLine := prefix + strings.Join(parts, sep)
	if lipgloss.Width(fullLine) <= maxWidth || maxWidth <= 12 {
		return fullLine
	}

	// Sliding window around activeIdx so 10+ category tabs always keep the active tab visible!
	avail := maxWidth - lipgloss.Width(prefix)
	if avail < 8 {
		return truncateText(fullLine, maxWidth)
	}
	left, right := activeIdx, activeIdx
	buildWindow := func(l, r int) string {
		var segs []string
		if l > 0 {
			segs = append(segs, styleMuted.Render("◀"))
		}
		segs = append(segs, parts[l:r+1]...)
		if r < len(parts)-1 {
			segs = append(segs, styleMuted.Render("▶"))
		}
		return strings.Join(segs, sep)
	}
	for {
		expanded := false
		if right+1 < len(parts) && lipgloss.Width(buildWindow(left, right+1)) <= avail {
			right++
			expanded = true
		}
		if left-1 >= 0 && lipgloss.Width(buildWindow(left-1, right)) <= avail {
			left--
			expanded = true
		}
		if !expanded {
			break
		}
	}
	return prefix + buildWindow(left, right)
}

func (a *App) viewTutorList() string {
	s := getStrings(a.progress.Lang)
	lang := a.progress.Lang
	w := a.contentWidth()
	innerW := w - 6

	visTiers, visLessons := a.filteredTutorData()
	if a.tutorCursor >= len(visLessons) && len(visLessons) > 0 {
		a.tutorCursor = len(visLessons) - 1
	}

	headerParts := []string{
		styleBanner.Render(" " + truncateText(s.TutorHeader, w-4) + " "),
	}
	cats := a.tutorCategories()
	if len(cats) > 2 {
		headerParts = append(headerParts, renderCategoryBar(s, cats, a.tutorCategory, w))
	}
	if a.lastErr != "" {
		headerParts = append(headerParts, styleWarnCard.Width(w).Render(styleDanger.Render(s.ErrorTitle+": ")+a.lastErr))
	}
	headerStr := strings.Join(headerParts, "\n")

	// Preview box for currently selected lesson — shows full title without premature truncation
	previewStr := ""
	if a.tutorCursor >= 0 && a.tutorCursor < len(visLessons) {
		cur := visLessons[a.tutorCursor]
		fullTitle := cur.Title.Get(lang)
		refPart := styleHelpRef.Render("(" + cur.HelpRef + ")")
		titleLine := styleTitle.Render(fullTitle) + "  " + refPart
		if lipgloss.Width(fullTitle)+lipgloss.Width(cur.HelpRef)+4 > innerW {
			titleLine = styleTitle.Render(wrapText(fullTitle, innerW)) + "\n" + refPart
		}
		summaryLine := styleSubtitle.Render(wrapText(cur.Summary.Get(lang), innerW))
		if a.height < 28 {
			summaryLine = styleSubtitle.Render(truncateText(cur.Summary.Get(lang), innerW))
		}
		previewStr = styleCompactCard.Width(w).Render(titleLine + "\n" + summaryLine)
	}

	footerStr := styleFooter.Render(truncateText(s.FooterTutorList, w))

	// Build strictly 1-line-per-row list including tier headers & spacers
	var rows []string
	flatIdx := 0
	selectedRow := 0

	for tIdx, tier := range visTiers {
		if tIdx > 0 {
			rows = append(rows, "")
		}
		tierDone := 0
		for _, l := range tier.Lessons {
			if rec, ok := a.progress.Lessons[l.ID]; ok && rec.Completed {
				tierDone++
			}
		}
		catPrefixPlain := ""
		catPrefixStyled := ""
		if a.tutorCategory == "" && len(cats) > 2 {
			tag := "[" + strings.ToUpper(tier.EffectiveCategory()) + "] "
			catPrefixPlain = tag
			catPrefixStyled = styleKeyBadge.Padding(0, 0).Render("["+strings.ToUpper(tier.EffectiveCategory())+"]") + " "
		}
		metaPlain := fmt.Sprintf("%s[%s] (%d/%d) %s", catPrefixPlain, tier.Level.Get(lang), tierDone, len(tier.Lessons), tier.HelpManual)
		titleMax := innerW - lipgloss.Width(metaPlain) - 3
		if titleMax < 16 {
			titleMax = 16
		}
		tierLine := fmt.Sprintf("%s%s  %s (%d/%d) %s",
			catPrefixStyled,
			styleSection.Render(truncateText(tier.Title.Get(lang), titleMax)),
			styleMuted.Render("["+tier.Level.Get(lang)+"]"),
			tierDone, len(tier.Lessons),
			styleHelpRef.Render(tier.HelpManual),
		)
		rows = append(rows, tierLine)

		for _, l := range tier.Lessons {
			rec := a.progress.Lessons[l.ID]
			check := styleMuted.Render("[ ]")
			if rec.Completed {
				check = styleSuccess.Render("[✓]")
			} else if rec.ExercisesCompleted > 0 && len(l.Exercises) > 0 {
				doneEx := rec.ExercisesCompleted
				if doneEx > len(l.Exercises) {
					doneEx = len(l.Exercises)
				}
				check = styleGold.Render(fmt.Sprintf("[%d/%d]", doneEx, len(l.Exercises)))
			}
			medalStr := ""
			if rec.BestMedal != model.MedalNone {
				medalStr = " " + renderMedalBadge(rec.BestMedal)
			}
			helpStyled := styleMuted.Render(l.HelpRef)
			if flatIdx == a.tutorCursor {
				helpStyled = styleHelpRef.Render(l.HelpRef)
			}
			suffixW := lipgloss.Width(check) + lipgloss.Width(medalStr) + lipgloss.Width(helpStyled) + 3
			prefixW := 4
			if flatIdx == a.tutorCursor {
				prefixW = 6 // " ▶ " + trailing " " + styleSelected padding
			}
			titleBudget := innerW - prefixW - suffixW
			if titleBudget < 18 {
				titleBudget = 18
			}
			shortTitle := truncateText(l.Title.Get(lang), titleBudget)

			var line string
			if flatIdx == a.tutorCursor {
				selectedRow = len(rows)
				line = styleSelected.Render(" ▶ "+shortTitle+" ") + " " + check + medalStr + " " + helpStyled
			} else {
				line = "  " + check + " " + styleItem.Padding(0, 0).Render(shortTitle) + medalStr + " " + helpStyled
			}
			rows = append(rows, line)
			flatIdx++
		}
	}

	// Calculate exact available height for the list so total output NEVER exceeds a.height
	chromeHeight := lipgloss.Height(headerStr) + lipgloss.Height(footerStr) + 2 // +2 for styleListCard top/bottom border
	if previewStr != "" {
		chromeHeight += lipgloss.Height(previewStr)
	}
	listBudget := a.height - chromeHeight - 1
	if listBudget < 5 {
		listBudget = 5
	}

	// Reserve 1 line for scroll status bar when list scrolls
	var listLines []string
	if len(rows) > listBudget && listBudget >= 4 {
		visibleSlots := listBudget - 1
		start, end := computeWindow(len(rows), selectedRow, visibleSlots)
		// If cursor is on lesson 1.1 (row 1), keep Tier 1 header (row 0) visible
		if a.tutorCursor == 0 {
			start = 0
			end = visibleSlots
			if end > len(rows) {
				end = len(rows)
			}
		}
		listLines = append(listLines, rows[start:end]...)
		upArrow := " "
		if start > 0 {
			upArrow = "▲"
		}
		downArrow := " "
		if end < len(rows) {
			downArrow = "▼"
		}
		statusLabel := fmt.Sprintf("Lesson %d/%d  %s %s", a.tutorCursor+1, len(visLessons), upArrow, downArrow)
		if lang == model.LangVI {
			statusLabel = fmt.Sprintf("Bài %d/%d  %s %s  (j/k để cuộn)", a.tutorCursor+1, len(visLessons), upArrow, downArrow)
		}
		listLines = append(listLines, styleMuted.Render(statusLabel))
	} else {
		end := len(rows)
		if end > listBudget {
			end = listBudget
		}
		listLines = append(listLines, rows[:end]...)
	}

	listCard := styleListCard.Width(w).Render(strings.Join(listLines, "\n"))

	parts := []string{headerStr, listCard}
	if previewStr != "" {
		parts = append(parts, previewStr)
	}
	parts = append(parts, footerStr)

	return lipgloss.NewStyle().Padding(0, 2).Render(strings.Join(parts, "\n"))
}

func (a *App) viewTutorTheory() string {
	if a.activeLesson == nil {
		return a.viewTutorList()
	}
	s := getStrings(a.progress.Lang)
	lang := a.progress.Lang
	l := *a.activeLesson
	w := a.contentWidth()

	tierTitle := ""
	if tier := a.findTierForLesson(l.TierID); tier != nil {
		tierTitle = tier.Title.Get(lang)
	}

	headerStr := styleBanner.Render(" "+s.TheoryHeader+" ") + "  " + styleMuted.Render(truncateText(tierTitle, w-30))
	if a.lastErr != "" {
		headerStr += "\n" + styleWarnCard.Width(w).Render(styleDanger.Render(s.ErrorTitle+": ")+a.lastErr)
	}

	// Build full scrollable body (Theory Card + Mission Card)
	refText := l.HelpRef
	if l.VimTutorRef != "" {
		refText = l.VimTutorRef + "  •  " + l.HelpRef
	}

	var card strings.Builder
	card.WriteString(styleTitle.Render(l.Title.Get(lang)))
	card.WriteByte('\n')
	card.WriteString(styleHelpRef.Render(s.ReferenceLabel + ": " + refText))
	card.WriteString("\n\n")
	card.WriteString(wrapText(l.Theory.Get(lang), w-6))
	card.WriteString("\n\n")
	card.WriteString(styleSection.Render(s.KeysCheatsheet))
	card.WriteByte('\n')
	for _, ki := range l.Keys {
		fmt.Fprintf(&card, "  %s  %s\n",
			styleKeyBadge.Width(16).Render(ki.Keys),
			styleSubtitle.Render(ki.Desc.Get(lang)),
		)
	}

	rec := a.progress.Lessons[l.ID]
	resumeEx := a.lessonResumeExercise(l)
	bestStr := s.StatsNotPlayed
	if rec.Completed {
		bestStr = fmt.Sprintf("%d keys • %s • %s", rec.BestKeys, formatDurationMs(rec.BestTimeMs), renderMedalBadge(rec.BestMedal))
	} else if rec.ExercisesCompleted > 0 && len(l.Exercises) > 0 {
		doneEx := rec.ExercisesCompleted
		if doneEx > len(l.Exercises) {
			doneEx = len(l.Exercises)
		}
		bestStr = styleGold.Render(fmt.Sprintf(s.InProgressFmt, doneEx, len(l.Exercises)))
	}

	var exLines []string
	for i, ex := range l.Exercises {
		exTitle := ex.Title.Get(lang)
		if exTitle == "" {
			exTitle = ex.Objective.Get(lang)
		}
		prefix := styleMuted.Render("○")
		if rec.Completed || i < rec.ExercisesCompleted {
			prefix = styleSuccess.Render("✓")
		} else if resumeEx > 1 && i+1 == resumeEx {
			prefix = styleGold.Render("▶")
		}
		exLines = append(exLines, fmt.Sprintf("  %s %d/%d. %s %s",
			prefix, i+1, len(l.Exercises),
			truncateText(exTitle, w-22),
			styleMuted.Render(fmt.Sprintf("(Par %d)", ex.ParKeys)),
		))
	}

	startPrompt := s.StartPractice
	if resumeEx > 1 {
		startPrompt = fmt.Sprintf(s.StartResumeFmt, resumeEx, len(l.Exercises))
	}

	missionParts := []string{
		styleSection.Render(fmt.Sprintf("%s (%d):", s.ObjectiveLabel, len(l.Exercises))),
	}
	missionParts = append(missionParts, exLines...)
	missionParts = append(missionParts,
		fmt.Sprintf("%s: %s   |   %s: %s",
			styleMuted.Render(s.ParLabel),
			styleGold.Render(fmt.Sprintf("%d keys", l.TotalPar())),
			styleMuted.Render(s.BestLabel),
			bestStr,
		),
		styleSuccess.Render(startPrompt),
	)
	mission := strings.Join(missionParts, "\n")

	fullBody := styleListCard.Width(w).Render(strings.TrimRight(card.String(), "\n")) + "\n" +
		styleCompactCard.Width(w).Render(mission)

	footerText := s.FooterTheory
	bodyBudget := a.height - lipgloss.Height(headerStr) - 2
	slicedBody, curOff, maxOff := sliceLines(fullBody, a.theoryScroll, bodyBudget)
	if maxOff > 0 {
		a.theoryScroll = curOff
		if lang == model.LangVI {
			footerText = fmt.Sprintf("j/k: Cuộn (%d/%d)  •  %s", curOff, maxOff, s.FooterTheory)
		} else {
			footerText = fmt.Sprintf("j/k: Scroll (%d/%d)  •  %s", curOff, maxOff, s.FooterTheory)
		}
	}

	footerStr := styleFooter.Render(truncateText(footerText, w))
	return lipgloss.NewStyle().Padding(0, 2).Render(strings.Join([]string{headerStr, slicedBody, footerStr}, "\n"))
}

func (a *App) viewGameMenu() string {
	s := getStrings(a.progress.Lang)
	lang := a.progress.Lang
	w := a.contentWidth()
	innerW := w - 6

	visPacks := a.filteredRushPacks()
	if a.gameCursor >= len(visPacks) && len(visPacks) > 0 {
		a.gameCursor = len(visPacks) - 1
	}

	headerParts := []string{
		styleGameBanner.Render(" " + truncateText(s.GameHeader, w-4) + " "),
	}
	cats := a.gameCategories()
	if len(cats) > 2 {
		headerParts = append(headerParts, renderCategoryBar(s, cats, a.gameCategory, w))
	}
	if a.lastErr != "" {
		headerParts = append(headerParts, styleWarnCard.Width(w).Render(styleDanger.Render(s.ErrorTitle+": ")+a.lastErr))
	}
	headerStr := strings.Join(headerParts, "\n")

	previewStr := ""
	if a.gameCursor >= 0 && a.gameCursor < len(visPacks) {
		cur := visPacks[a.gameCursor]
		var recKeys []string
		for _, k := range cur.RecommendedKeys {
			recKeys = append(recKeys, k.Keys)
		}
		durLabel := fmt.Sprintf("%ds", cur.EffectiveDuration())
		if cur.EffectiveDuration() == 0 {
			durLabel = "∞"
		}
		modeTag := "RUSH"
		if cur.StopOnComplete {
			modeTag = "EXAM"
		}
		metaStr := fmt.Sprintf("[%s • %s • %d tasks]", modeTag, durLabel, len(cur.Tasks))
		fullTitle := cur.Title.Get(lang)
		line1 := styleTitle.Render(fullTitle) + "  " + styleMuted.Render(metaStr)
		if lipgloss.Width(fullTitle)+lipgloss.Width(metaStr)+2 > innerW {
			line1 = styleTitle.Render(wrapText(fullTitle, innerW)) + "\n" + styleMuted.Render(metaStr)
		}
		line2 := styleSubtitle.Render(wrapText(cur.Description.Get(lang), innerW))
		if a.height < 28 {
			line2 = styleSubtitle.Render(truncateText(cur.Description.Get(lang), innerW))
		}
		keysPrefix := s.RushKeysLabel + ": "
		keysBudget := innerW - lipgloss.Width(keysPrefix)
		if keysBudget < 20 {
			keysBudget = 20
		}
		line3 := styleMuted.Render(keysPrefix) + styleGold.Render(truncateText(strings.Join(recKeys, "  •  "), keysBudget))
		previewStr = styleCompactCard.Width(w).Render(strings.Join([]string{line1, line2, line3}, "\n"))
	}

	footerStr := styleFooter.Render(truncateText(s.FooterGameMenu, w))

	var rows []string
	rows = append(rows, styleSection.Render(truncateText(s.GameRushSection, innerW)))
	selectedRow := 0

	for i, pack := range visPacks {
		rec := a.progress.Games[pack.ID]
		bestStr := styleMuted.Render("—")
		if cp := a.activePackCheckpoint(pack.ID); cp != nil {
			cpBadge := styleGold.Render(fmt.Sprintf("▶ %d/%d", cp.TasksCleared, len(cp.Deck)))
			if rec.Completed {
				bestStr = fmt.Sprintf("%s %s %dp", cpBadge, renderCompactMedal(rec.BestMedal), rec.BestScore)
			} else {
				bestStr = cpBadge
			}
		} else if rec.Completed {
			bestStr = fmt.Sprintf("%s %d pts (x%d)", renderMedalBadge(rec.BestMedal), rec.BestScore, rec.BestCombo)
		}
		catBadge := strings.ToUpper(pack.Category)
		if catBadge == "" {
			catBadge = "RUSH"
		}
		diff := a.formatDifficulty(pack.Difficulty, s)
		catStyled := styleMuted.Render("[" + catBadge + "]")
		if i == a.gameCursor {
			catStyled = styleKeyBadge.Padding(0, 0).Render("[" + catBadge + "]")
		}
		suffix := fmt.Sprintf("%s [%s] %s", catStyled, diff, bestStr)
		prefixW := 4
		if i == a.gameCursor {
			prefixW = 6 // " ▶ " + trailing " " + styleSelected padding
		}
		titleBudget := innerW - prefixW - lipgloss.Width(suffix) - 1
		if titleBudget < 18 {
			titleBudget = 18
		}
		shortTitle := truncateText(pack.Title.Get(lang), titleBudget)

		var line string
		if i == a.gameCursor {
			selectedRow = len(rows)
			line = fmt.Sprintf("%s %s", styleSelected.Render(" ▶ "+shortTitle+" "), suffix)
		} else {
			line = fmt.Sprintf("   %s %s", styleItem.Padding(0, 0).Render(shortTitle), suffix)
		}
		rows = append(rows, line)
	}
	rows = append(rows, "", styleMuted.Render("💡 "+truncateText(s.GameAuthorHint, innerW-3)))

	chromeHeight := lipgloss.Height(headerStr) + lipgloss.Height(footerStr) + 2
	if previewStr != "" {
		chromeHeight += lipgloss.Height(previewStr)
	}
	listBudget := a.height - chromeHeight - 1
	if listBudget < 5 {
		listBudget = 5
	}

	var listLines []string
	if len(rows) > listBudget && listBudget >= 4 {
		visibleSlots := listBudget - 1
		start, end := computeWindow(len(rows), selectedRow, visibleSlots)
		if a.gameCursor == 0 {
			start = 0
			end = visibleSlots
			if end > len(rows) {
				end = len(rows)
			}
		}
		listLines = append(listLines, rows[start:end]...)
		upArrow, downArrow := " ", " "
		if start > 0 {
			upArrow = "▲"
		}
		if end < len(rows) {
			downArrow = "▼"
		}
		statusLabel := fmt.Sprintf("Pack %d/%d  %s %s", a.gameCursor+1, len(visPacks), upArrow, downArrow)
		listLines = append(listLines, styleMuted.Render(statusLabel))
	} else {
		end := len(rows)
		if end > listBudget {
			end = listBudget
		}
		listLines = append(listLines, rows[:end]...)
	}

	listCard := styleListCard.Width(w).Render(strings.Join(listLines, "\n"))
	parts := []string{headerStr, listCard}
	if previewStr != "" {
		parts = append(parts, previewStr)
	}
	parts = append(parts, footerStr)

	return lipgloss.NewStyle().Padding(0, 2).Render(strings.Join(parts, "\n"))
}

func (a *App) viewRushSetup() string {
	if a.activePack == nil {
		return a.viewGameMenu()
	}
	s := getStrings(a.progress.Lang)
	lang := a.progress.Lang
	pack := *a.activePack
	w := a.contentWidth()
	innerW := w - 6
	compact := a.height < 28

	headerStr := styleGameBanner.Render(" " + truncateText(s.SetupHeader, w-4) + " ")

	catBadge := strings.ToUpper(pack.Category)
	if catBadge == "" {
		catBadge = "RUSH"
	}
	var recKeys []string
	for _, k := range pack.RecommendedKeys {
		recKeys = append(recKeys, k.Keys)
	}
	fullPackTitle := pack.Title.Get(lang)
	catTag := styleKeyBadge.Padding(0, 0).Render("[" + catBadge + "]")
	packTitleLine := styleTitle.Render(fullPackTitle) + "  " + catTag
	if lipgloss.Width(fullPackTitle)+lipgloss.Width(catTag)+2 > innerW {
		packTitleLine = styleTitle.Render(wrapText(fullPackTitle, innerW)) + " " + catTag
	}
	packDescLine := styleSubtitle.Render(wrapText(pack.Description.Get(lang), innerW))
	if compact {
		packDescLine = styleSubtitle.Render(truncateText(pack.Description.Get(lang), innerW))
	}
	infoLines := []string{packTitleLine, packDescLine}
	if !compact && len(recKeys) > 0 {
		keysPrefix := s.RushKeysLabel + ": "
		keysBudget := innerW - lipgloss.Width(keysPrefix)
		if keysBudget < 20 {
			keysBudget = 20
		}
		infoLines = append(infoLines, styleMuted.Render(keysPrefix)+styleGold.Render(truncateText(strings.Join(recKeys, " • "), keysBudget)))
	}
	infoCard := styleCompactCard.Width(w).Render(strings.Join(infoLines, "\n"))

	counts := game.CountTasksByDifficulty(pack)
	matchedCount := counts[a.rushOpts.Difficulty]

	// Build Difficulty option chips with live counts from this JSON pack
	diffOrder := []model.DifficultyFilter{
		model.FilterFull,
		model.FilterBeginner,
		model.FilterIntermediate,
		model.FilterAdvanced,
		model.FilterMaster,
	}
	var diffChips []string
	for _, d := range diffOrder {
		lbl := fmt.Sprintf("%s (%d)", a.formatShortFilter(d, s), counts[d])
		if d == a.rushOpts.Difficulty {
			diffChips = append(diffChips, styleSelected.Render(" "+lbl+" "))
		} else if counts[d] == 0 {
			diffChips = append(diffChips, styleMuted.Render(lbl))
		} else {
			diffChips = append(diffChips, styleSubtitle.Render(lbl))
		}
	}
	diffValue := strings.Join(diffChips, " ")
	if lipgloss.Width(diffValue)+22 > innerW {
		diffValue = fmt.Sprintf("◀ %s (%d/%d) ▶",
			styleSelected.Render(" "+a.formatShortFilter(a.rushOpts.Difficulty, s)+" "),
			matchedCount, len(pack.Tasks),
		)
	}

	// Build Duration option chips
	presets := durationPresets(pack.EffectiveDuration())
	var durChips []string
	for _, sec := range presets {
		lbl := formatDurationPreset(sec)
		if sec == a.rushOpts.DurationSec {
			durChips = append(durChips, styleSelected.Render(" "+lbl+" "))
		} else {
			durChips = append(durChips, styleSubtitle.Render(lbl))
		}
	}
	durValue := strings.Join(durChips, "  ")

	// Build Mode option chips (Endless Rush / Exam Total / Exam Per-Task)
	modeRushChip := styleSubtitle.Render(s.SetupModeRush)
	modeExamChip := styleSubtitle.Render(s.SetupModeExam)
	modePerTaskChip := styleSubtitle.Render(s.SetupModeExamPerTask)
	activeModeLbl := s.SetupModeRush
	if a.rushOpts.StopOnComplete && a.rushOpts.PerTaskTimer {
		modePerTaskChip = styleSelected.Render(" " + s.SetupModeExamPerTask + " ")
		activeModeLbl = s.SetupModeExamPerTask
	} else if a.rushOpts.StopOnComplete {
		modeExamChip = styleSelected.Render(" " + s.SetupModeExam + " ")
		activeModeLbl = s.SetupModeExam
	} else {
		modeRushChip = styleSelected.Render(" " + s.SetupModeRush + " ")
	}
	modeValue := modeRushChip + "  " + modeExamChip + "  " + modePerTaskChip
	if lipgloss.Width(modeValue)+22 > innerW {
		modeValue = fmt.Sprintf("◀ %s ▶", styleSelected.Render(" "+activeModeLbl+" "))
	}

	// Build Order option chips
	orderShufChip := styleSubtitle.Render(s.SetupOrderShuffle)
	orderSeqChip := styleSubtitle.Render(s.SetupOrderSeq)
	if a.rushOpts.Shuffle {
		orderShufChip = styleSelected.Render(" " + s.SetupOrderShuffle + " ")
	} else {
		orderSeqChip = styleSelected.Render(" " + s.SetupOrderSeq + " ")
	}
	orderValue := orderShufChip + "   " + orderSeqChip

	// Build Hints option chips
	hintsOnChip := styleSubtitle.Render(s.SetupHintsOn)
	hintsOffChip := styleSubtitle.Render(s.SetupHintsOff)
	if a.rushOpts.ShowHints {
		hintsOnChip = styleSelected.Render(" " + s.SetupHintsOn + " ")
	} else {
		hintsOffChip = styleSelected.Render(" " + s.SetupHintsOff + " ")
	}
	hintsValue := hintsOnChip + "   " + hintsOffChip

	type setupRow struct {
		label string
		value string
	}
	options := []setupRow{
		{s.SetupDifficulty, diffValue},
		{s.SetupDuration, durValue},
		{s.SetupMode, modeValue},
		{s.SetupOrder, orderValue},
		{s.SetupHints, hintsValue},
	}

	var optLines []string
	for i, row := range options {
		prefix := "   "
		lblStyled := styleMuted.Render(fmt.Sprintf("%-18s", row.label+":"))
		if i == a.setupCursor {
			prefix = styleGold.Render(" ▶ ")
			lblStyled = styleGold.Render(fmt.Sprintf("%-18s", row.label+":"))
		}
		optLines = append(optLines, prefix+lblStyled+" "+row.value)
	}

	// Summary & launch bar inside setup card
	cp := a.activePackCheckpoint(pack.ID)
	optLines = append(optLines, "")
	if matchedCount == 0 {
		optLines = append(optLines, styleDanger.Render("⚠ "+truncateText(s.SetupEmptyWarn, innerW-2)))
	} else {
		durTxt := formatDurationPreset(a.rushOpts.DurationSec)
		if a.rushOpts.DurationSec == 0 {
			durTxt = s.SetupUntimed
		} else if a.rushOpts.PerTaskTimer {
			if lang == model.LangVI {
				durTxt = durTxt + "/câu"
			} else {
				durTxt = durTxt + "/task"
			}
		}
		summaryLine := fmt.Sprintf("%s: %s  •  %s  •  %s",
			styleMuted.Render(s.SetupMatchingTasks),
			styleGold.Render(fmt.Sprintf("%d/%d", matchedCount, len(pack.Tasks))),
			styleSubtitle.Render(durTxt),
			styleSubtitle.Render(activeModeLbl),
		)
		startLine := s.SetupStartPrompt
		if cp != nil && a.checkpointMatchesOpts(cp) {
			startLine = fmt.Sprintf(s.SetupResumePromptFmt, cp.DeckPos, len(cp.Deck))
		}
		optLines = append(optLines, summaryLine)
		optLines = append(optLines, styleSuccess.Render(truncateText(startLine, innerW)))
	}
	if a.lastErr != "" && matchedCount > 0 {
		optLines = append(optLines, styleDanger.Render("⚠ "+truncateText(a.lastErr, innerW-2)))
	}
	if cp != nil {
		if a.checkpointMatchesOpts(cp) {
			cpLine := fmt.Sprintf(s.SetupCheckpointFmt, cp.DeckPos, len(cp.Deck), cp.TasksCleared, cp.Score, cp.MaxCombo)
			optLines = append(optLines, styleGold.Render(truncateText(cpLine, innerW)))
		} else {
			cpLine := fmt.Sprintf(s.SetupCheckpointDiffFmt, cp.DeckPos, len(cp.Deck))
			optLines = append(optLines, styleGold.Render(truncateText(cpLine, innerW)))
		}
	} else {
		optLines = append(optLines, styleMuted.Render("↺ "+truncateText(s.SetupResetHint, innerW-2)))
	}

	cardStyle := styleHighlightCard
	if compact {
		cardStyle = styleListCard
	}
	setupCard := cardStyle.Width(w).Render(strings.Join(optLines, "\n"))
	footerStr := styleFooter.Render(truncateText(s.FooterRushSetup, w))

	body := infoCard + "\n" + setupCard
	bodyBudget := a.height - lipgloss.Height(headerStr) - lipgloss.Height(footerStr) - 1
	if lipgloss.Height(body) > bodyBudget && bodyBudget >= 5 {
		body, _, _ = sliceLines(body, 0, bodyBudget)
	}

	return lipgloss.NewStyle().Padding(0, 2).Render(strings.Join([]string{headerStr, body, footerStr}, "\n"))
}

func (a *App) viewResult() string {
	s := getStrings(a.progress.Lang)
	lang := a.progress.Lang
	w := a.contentWidth()

	title := ""
	isRushResult := false
	if a.activeLesson != nil {
		title = a.activeLesson.Title.Get(lang)
	} else if a.activePack != nil {
		title = a.activePack.Title.Get(lang)
		isRushResult = true
	}

	var cardStyle lipgloss.Style
	var headline string
	if isRushResult {
		if a.lastResult.Completed {
			cardStyle = styleSuccessCard
			headline = styleSuccess.Render("⚡ " + s.RushFinishedTitle)
		} else if a.lastResult.Checkpoint != nil {
			cardStyle = styleHighlightCard
			headline = styleGold.Render("⏸ " + fmt.Sprintf(s.RushPausedTitleFmt, a.lastResult.Checkpoint.DeckPos, len(a.lastResult.Checkpoint.Deck)))
		} else if a.lastResult.TasksCleared > 0 {
			cardStyle = styleSuccessCard
			headline = styleSuccess.Render("⚡ " + s.RushFinishedTitle)
		} else {
			cardStyle = styleWarnCard
			headline = styleDanger.Render("✕ " + s.ResultAborted)
		}
	} else if a.lastResult.Completed {
		cardStyle = styleSuccessCard
		headline = styleSuccess.Render("✓ " + s.ResultPassed)
	} else if a.lastResult.ExercisesCompleted > 0 && a.lastResult.ExercisesTotal > 0 {
		cardStyle = styleHighlightCard
		headline = styleGold.Render("⏸ " + fmt.Sprintf(s.ResultPausedFmt, a.lastResult.ExercisesCompleted, a.lastResult.ExercisesTotal))
	} else {
		cardStyle = styleWarnCard
		headline = styleDanger.Render("✕ " + s.ResultAborted)
	}

	headerStr := styleBanner.Render(" VIMOPS ") + "  " + styleTitle.Render(truncateText(title, w-14))

	var rows []string
	rows = append(rows, headline, "")
	if isRushResult {
		modeTxt := s.SetupModeRush
		if a.rushOpts.StopOnComplete && a.rushOpts.PerTaskTimer {
			modeTxt = s.SetupModeExamPerTask
		} else if a.rushOpts.StopOnComplete {
			modeTxt = s.SetupModeExam
		}
		durTxt := formatDurationPreset(a.rushOpts.DurationSec)
		if a.rushOpts.PerTaskTimer && a.rushOpts.DurationSec > 0 {
			durTxt = durTxt + "/t"
		}
		metaLine := fmt.Sprintf("%s • %s • %s", a.formatShortFilter(a.rushOpts.Difficulty, s), durTxt, modeTxt)
		rows = append(rows,
			styleMuted.Render("["+metaLine+"]"),
			fmt.Sprintf("%-22s %s", styleSubtitle.Render(s.ResultMedal+":"), renderMedalBadge(a.lastResult.Medal)),
			fmt.Sprintf("%-22s %s", styleSubtitle.Render(s.RushScoreLabel+":"), styleGold.Render(fmt.Sprintf("%d", a.lastResult.Score))),
			fmt.Sprintf("%-22s %s  %s",
				styleSubtitle.Render(s.RushClearedLabel+":"),
				styleTitle.Render(fmt.Sprintf("%d", a.lastResult.TasksCleared)),
				styleMuted.Render(fmt.Sprintf("(Perfect <= Par: %d)", a.lastResult.PerfectClears)),
			),
			fmt.Sprintf("%-22s %s   |   %s: %d",
				styleSubtitle.Render(s.RushComboLabel+":"),
				styleGold.Render(fmt.Sprintf("x%d 🔥", a.lastResult.MaxCombo)),
				styleMuted.Render(s.RushSkipsLabel),
				a.lastResult.Skips,
			),
			fmt.Sprintf("%-22s %s", styleSubtitle.Render(s.ResultXPGained+":"), styleSuccess.Render(fmt.Sprintf("+%d XP", a.lastXP))),
		)
	} else if a.lastResult.Completed {
		rows = append(rows,
			fmt.Sprintf("%-20s %s", styleSubtitle.Render(s.ResultMedal+":"), renderMedalBadge(a.lastResult.Medal)),
			fmt.Sprintf("%-20s %s  %s",
				styleSubtitle.Render(s.ResultKeys+":"),
				styleTitle.Render(fmt.Sprintf("%d", a.lastResult.Keystrokes)),
				styleMuted.Render(fmt.Sprintf("(Par: %d)", a.lastResult.ParKeys)),
			),
			fmt.Sprintf("%-20s %s", styleSubtitle.Render(s.ResultTime+":"), styleTitle.Render(formatDurationMs(a.lastResult.ElapsedMs))),
			fmt.Sprintf("%-20s %s", styleSubtitle.Render(s.ResultXPGained+":"), styleGold.Render(fmt.Sprintf("+%d XP", a.lastXP))),
		)
	} else {
		if a.lastResult.ExercisesTotal > 0 {
			rows = append(rows, fmt.Sprintf("%-20s %s",
				styleSubtitle.Render(s.ResultExercisesLabel+":"),
				styleGold.Render(fmt.Sprintf("%d/%d", a.lastResult.ExercisesCompleted, a.lastResult.ExercisesTotal)),
			))
		}
		rows = append(rows,
			fmt.Sprintf("%-20s %d", styleSubtitle.Render(s.ResultKeys+":"), a.lastResult.Keystrokes),
			fmt.Sprintf("%-20s %s", styleSubtitle.Render(s.ResultTime+":"), formatDurationMs(a.lastResult.ElapsedMs)),
		)
		if a.lastXP > 0 {
			rows = append(rows, fmt.Sprintf("%-20s %s",
				styleSubtitle.Render(s.ResultXPGained+":"),
				styleGold.Render(fmt.Sprintf("+%d XP", a.lastXP)),
			))
		}
	}

	if a.lastResult.ArrowWarnings > 0 {
		rows = append(rows, "", styleDanger.Render("⚠ "+fmt.Sprintf(s.ResultArrowWarn, a.lastResult.ArrowWarnings)))
	}
	if a.lastErr != "" {
		rows = append(rows, "", styleDanger.Render(a.lastErr))
	}

	rows = append(rows, "", strings.Repeat("─", 48))
	if next := a.nextLabel(s); next != "" {
		rows = append(rows, styleSuccess.Render("  "+truncateText(next, w-8)))
	}
	retryLabel := s.ActionRetry
	if a.activeLesson != nil {
		if resumeEx := a.lessonResumeExercise(*a.activeLesson); resumeEx > 1 {
			retryLabel = fmt.Sprintf(s.ActionResumeFmt, resumeEx, len(a.activeLesson.Exercises))
		}
	} else if a.activePack != nil {
		if cp := a.activePackCheckpoint(a.activePack.ID); cp != nil {
			retryLabel = fmt.Sprintf(s.ActionResumeTaskFmt, cp.DeckPos, len(cp.Deck))
		}
	}
	rows = append(rows,
		styleGold.Render("  "+retryLabel),
		styleSubtitle.Render("  "+s.ActionBack),
	)

	body := cardStyle.Width(w).Render(strings.Join(rows, "\n"))
	footerStr := styleFooter.Render(truncateText(s.FooterResult, w))
	return lipgloss.NewStyle().Padding(0, 2).Render(strings.Join([]string{headerStr, body, footerStr}, "\n"))
}

func (a *App) viewStats() string {
	s := getStrings(a.progress.Lang)
	lang := a.progress.Lang
	w := a.contentWidth()
	innerW := w - 6

	headerStr := styleBanner.Render(" " + truncateText(s.StatsHeader, w-4) + " ")

	tabs := []string{s.StatsTabOverview, s.StatsTabAnalytics, s.StatsTabHistory}
	var tabParts []string
	for i, lbl := range tabs {
		if i == a.statsTab {
			tabParts = append(tabParts, styleSelected.Render(" "+lbl+" "))
		} else {
			tabParts = append(tabParts, styleKeyBadge.Render(" "+lbl+" "))
		}
	}
	tabBar := strings.Join(tabParts, "  ")
	topChrome := headerStr + "\n" + tabBar

	var fullBody string
	switch a.statsTab {
	case 1:
		fullBody = a.renderStatsAnalytics(s, w, innerW)
	case 2:
		fullBody = a.renderStatsHistory(s, w, innerW)
	default:
		fullBody = a.renderStatsOverview(s, lang, w, innerW)
	}

	footerBase := s.FooterStats
	if a.statsTab == 2 {
		footerBase = s.FooterStatsHistory
	}
	footerText := footerBase

	bodyBudget := a.height - lipgloss.Height(topChrome) - 2
	slicedBody, curOff, maxOff := sliceLines(fullBody, a.statsScroll, bodyBudget)
	if maxOff > 0 {
		a.statsScroll = curOff
		if lang == model.LangVI {
			footerText = fmt.Sprintf("j/k: Cuộn (%d/%d)  •  %s", curOff, maxOff, footerBase)
		} else {
			footerText = fmt.Sprintf("j/k: Scroll (%d/%d)  •  %s", curOff, maxOff, footerBase)
		}
	}

	footerStr := styleFooter.Render(truncateText(footerText, w))
	return lipgloss.NewStyle().Padding(0, 2).Render(strings.Join([]string{topChrome, slicedBody, footerStr}, "\n"))
}

func (a *App) renderStatsOverview(s Strings, lang model.Lang, w, innerW int) string {
	gold, silver, bronze := a.medalCounts()
	summary := fmt.Sprintf("%s: %s   |   XP: %s   |   %s %d  %s %d  %s %d",
		styleSection.Render(s.RankLabel),
		styleTitle.Render(getRank(a.progress.TotalXP, lang)),
		styleGold.Render(fmt.Sprintf("%d", a.progress.TotalXP)),
		styleGold.Render("★"), gold,
		styleSilver.Render("◆"), silver,
		styleBronze.Render("●"), bronze,
	)

	var tierLines []string
	tierLines = append(tierLines, styleSection.Render(s.StatsTutorByTier))
	for _, tier := range a.tiers {
		done := 0
		for _, l := range tier.Lessons {
			if rec, ok := a.progress.Lessons[l.ID]; ok && rec.Completed {
				done++
			}
		}
		nameW := innerW - 30
		if nameW < 18 {
			nameW = 18
		}
		if nameW > 68 {
			nameW = 68
		}
		tierLabel := fmt.Sprintf("[%s] %s", strings.ToUpper(tier.EffectiveCategory()), tier.Title.Get(lang))
		tierLines = append(tierLines, fmt.Sprintf("  %s %s",
			padRight(truncateText(tierLabel, nameW), nameW),
			renderProgressBar(done, len(tier.Lessons), 14),
		))
	}

	var gameLines []string
	gameLines = append(gameLines, styleSection.Render(s.StatsGameRecords))
	for _, pack := range a.rushPacks {
		rec := a.progress.Games[pack.ID]
		val := styleMuted.Render(s.StatsNotPlayed)
		if rec.Completed {
			val = fmt.Sprintf("%s  %d pts • %dt • x%d",
				renderMedalBadge(rec.BestMedal), rec.BestScore, rec.BestCleared, rec.BestCombo)
		}
		nameW := innerW - lipgloss.Width(val) - 4
		if nameW < 18 {
			nameW = 18
		}
		if nameW > 68 {
			nameW = 68
		}
		gameLines = append(gameLines, fmt.Sprintf("  %s %s", padRight(truncateText(pack.Title.Get(lang), nameW), nameW), val))
	}

	return styleCompactCard.Width(w).Render(summary) + "\n" +
		styleListCard.Width(w).Render(strings.Join(tierLines, "\n")) + "\n" +
		styleListCard.Width(w).Render(strings.Join(gameLines, "\n"))
}

func (a *App) renderStatsAnalytics(s Strings, w, innerW int) string {
	history := a.progress.GameHistory
	diffStats := storage.AggregateByDifficulty(history)
	durStats := storage.AggregateByDuration(history)

	colHeader := styleMuted.Render(fmt.Sprintf("  %-14s %5s %7s %7s %7s %6s %7s",
		"Level", "Runs", "Best", "Avg", "Clear", "Combo", "T/min"))
	if a.progress.Lang == model.LangVI {
		colHeader = styleMuted.Render(fmt.Sprintf("  %-14s %5s %7s %7s %7s %6s %7s",
			"Cấp độ", "Lượt", "Cao", "TB", "Số câu", "Combo", "Câu/p"))
	}

	var diffLines []string
	diffLines = append(diffLines, styleSection.Render(s.StatsByDifficulty), colHeader)
	for _, st := range diffStats {
		lbl := truncateText(a.formatShortFilter(st.Difficulty, s), 14)
		if st.Runs == 0 {
			diffLines = append(diffLines, styleMuted.Render(fmt.Sprintf("  %-14s %5d %7s %7s %7s %6s %7s",
				lbl, 0, "—", "—", "—", "—", "—")))
			continue
		}
		diffLines = append(diffLines, fmt.Sprintf("  %-14s %5d %7s %7d %7d %6s %7.1f",
			lbl,
			st.Runs,
			styleGold.Render(fmt.Sprintf("%d", st.BestScore)),
			st.AvgScore,
			st.TotalCleared,
			styleSuccess.Render(fmt.Sprintf("x%d", st.MaxCombo)),
			st.TasksPerMin,
		))
	}

	durHeader := styleMuted.Render(fmt.Sprintf("  %-14s %5s %7s %7s %7s %6s %7s",
		"Duration", "Runs", "Best", "Avg", "Clear", "Combo", "T/min"))
	if a.progress.Lang == model.LangVI {
		durHeader = styleMuted.Render(fmt.Sprintf("  %-14s %5s %7s %7s %7s %6s %7s",
			"Thời lượng", "Lượt", "Cao", "TB", "Số câu", "Combo", "Câu/p"))
	}

	var durLines []string
	durLines = append(durLines, styleSection.Render(s.StatsByDuration))
	if len(durStats) == 0 {
		durLines = append(durLines, styleMuted.Render("  "+truncateText(s.StatsNoHistory, innerW-2)))
	} else {
		durLines = append(durLines, durHeader)
		for _, st := range durStats {
			lbl := st.Label
			if st.DurationSec == 0 {
				lbl = "∞ (Untimed)"
			}
			durLines = append(durLines, fmt.Sprintf("  %-14s %5d %7s %7d %7d %6s %7.1f",
				truncateText(lbl, 14),
				st.Runs,
				styleGold.Render(fmt.Sprintf("%d", st.BestScore)),
				st.AvgScore,
				st.TotalCleared,
				styleSuccess.Render(fmt.Sprintf("x%d", st.MaxCombo)),
				st.TasksPerMin,
			))
		}
	}

	return styleListCard.Width(w).Render(strings.Join(diffLines, "\n")) + "\n" +
		styleListCard.Width(w).Render(strings.Join(durLines, "\n"))
}

func (a *App) renderStatsHistory(s Strings, w, innerW int) string {
	sourceLabel := s.StatsSourceAll
	switch a.historyScope {
	case "tutor":
		sourceLabel = s.StatsSourceTutor
	case "game":
		sourceLabel = s.StatsSourceGame
	}

	filterLabel := s.StatsFilterAll
	if a.historyFilter != "" {
		filterLabel = a.formatShortFilter(a.historyFilter, s)
	}

	var filteredGames []model.GameRunRecord
	for _, r := range a.progress.GameHistory {
		if a.historyFilter == "" || r.Difficulty == a.historyFilter {
			filteredGames = append(filteredGames, r)
		}
	}

	filterBar := fmt.Sprintf("%s: %s   |   %s: %s",
		styleSection.Render(s.StatsHistorySource),
		styleSelected.Render(" "+sourceLabel+" "),
		styleSection.Render(s.StatsHistoryFilter),
		styleSelected.Render(" "+filterLabel+" "),
	)
	if a.historyScope == "tutor" {
		filterBar = fmt.Sprintf("%s: %s   %s",
			styleSection.Render(s.StatsHistorySource),
			styleSelected.Render(" "+sourceLabel+" "),
			styleMuted.Render(fmt.Sprintf("(%d)", len(a.progress.LessonHistory))),
		)
	} else if a.historyScope == "game" {
		filterBar = fmt.Sprintf("%s: %s   |   %s: %s %s",
			styleSection.Render(s.StatsHistorySource),
			styleSelected.Render(" "+sourceLabel+" "),
			styleSection.Render(s.StatsHistoryFilter),
			styleSelected.Render(" "+filterLabel+" "),
			styleMuted.Render(fmt.Sprintf("(%d/%d)", len(filteredGames), len(a.progress.GameHistory))),
		)
	}

	var cards []string
	cards = append(cards, styleCompactCard.Width(w).Render(filterBar))

	if a.historyScope == "" || a.historyScope == "tutor" {
		var tLines []string
		tLines = append(tLines, styleSection.Render(fmt.Sprintf("%s (%d)", s.StatsTutorHistTitle, len(a.progress.LessonHistory))))
		if len(a.progress.LessonHistory) == 0 {
			tLines = append(tLines, styleMuted.Render("  "+truncateText(s.StatsNoTutorHistory, innerW-2)))
		} else {
			titleW := innerW - 38
			if titleW < 16 {
				titleW = 16
			}
			if titleW > 60 {
				titleW = 60
			}
			hdr := fmt.Sprintf("  %-11s %-5s %s %-6s %5s %s",
				"Time", "Track", padRight("Lesson", titleW), "Prog", "Keys", "M")
			if a.progress.Lang == model.LangVI {
				hdr = fmt.Sprintf("  %-11s %-5s %s %-6s %5s %s",
					"Thời điểm", "Nhóm", padRight("Bài học", titleW), "Tiến", "Phím", "HC")
			}
			tLines = append(tLines, styleMuted.Render(hdr))
			for _, r := range a.progress.LessonHistory {
				ts := r.PlayedAt.Format("01-02 15:04")
				if r.PlayedAt.IsZero() {
					ts = "—"
				}
				catTag := strings.ToUpper(r.Category)
				if catTag == "" {
					catTag = "TUT"
				}
				catTag = truncateText(catTag, 5)
				progPlain := fmt.Sprintf("%d/%d", r.ExercisesCompleted, r.ExercisesTotal)
				if r.ExercisesTotal <= 0 {
					if r.Completed {
						progPlain = "OK"
					} else {
						progPlain = "—"
					}
				}
				progStyled := styleGold.Render(padRight(progPlain, 6))
				if r.Completed {
					progStyled = styleSuccess.Render(padRight(progPlain, 6))
				}
				medalShort := renderCompactMedal(r.Medal)
				tLines = append(tLines, fmt.Sprintf("  %-11s %-5s %s %s %5d %s",
					ts,
					catTag,
					padRight(truncateText(r.LessonTitle, titleW), titleW),
					progStyled,
					r.Keystrokes,
					medalShort,
				))
			}
		}
		cards = append(cards, styleListCard.Width(w).Render(strings.Join(tLines, "\n")))
	}

	if a.historyScope == "" || a.historyScope == "game" {
		var lines []string
		lines = append(lines, styleSection.Render(fmt.Sprintf("%s (%d/%d)", s.StatsHistoryTitle, len(filteredGames), len(a.progress.GameHistory))))
		if len(filteredGames) == 0 {
			lines = append(lines, styleMuted.Render("  "+truncateText(s.StatsNoHistory, innerW-2)))
		} else {
			packW := innerW - 44
			if packW < 16 {
				packW = 16
			}
			if packW > 64 {
				packW = 64
			}
			hdr := fmt.Sprintf("  %-11s %s %-9s %5s %4s %4s %s",
				"Time", padRight("Pack", packW), "Cfg", "Pts", "Clr", "Cmb", "Medal")
			if a.progress.Lang == model.LangVI {
				hdr = fmt.Sprintf("  %-11s %s %-9s %5s %4s %4s %s",
					"Thời điểm", padRight("Gói Rush", packW), "Cấu hình", "Điểm", "Câu", "Cmb", "HC")
			}
			lines = append(lines, styleMuted.Render(hdr))
			for _, r := range filteredGames {
				ts := r.PlayedAt.Format("01-02 15:04")
				if r.PlayedAt.IsZero() {
					ts = "—"
				}
				cfgTag := fmt.Sprintf("%s/%s", shortDiffCode(r.Difficulty), formatDurationPreset(r.DurationSec))
				medalShort := renderCompactMedal(r.Medal)
				lines = append(lines, fmt.Sprintf("  %-11s %s %-9s %5s %4d %4s %s",
					ts,
					padRight(truncateText(r.PackTitle, packW), packW),
					cfgTag,
					styleGold.Render(fmt.Sprintf("%d", r.Score)),
					r.TasksCleared,
					fmt.Sprintf("x%d", r.MaxCombo),
					medalShort,
				))
			}
		}
		cards = append(cards, styleListCard.Width(w).Render(strings.Join(lines, "\n")))
	}

	return strings.Join(cards, "\n")
}

func (a *App) formatShortFilter(f model.DifficultyFilter, s Strings) string {
	switch f {
	case model.FilterBeginner:
		return s.DiffBeginner
	case model.FilterIntermediate:
		return s.DiffIntermediate
	case model.FilterAdvanced:
		return s.DiffAdvanced
	case model.FilterMaster:
		return s.DiffMaster
	default:
		return s.DiffFull
	}
}

func shortDiffCode(f model.DifficultyFilter) string {
	switch f {
	case model.FilterBeginner:
		return "BEG"
	case model.FilterIntermediate:
		return "INT"
	case model.FilterAdvanced:
		return "ADV"
	case model.FilterMaster:
		return "MST"
	default:
		return "FUL"
	}
}

func formatDurationPreset(sec int) string {
	if sec <= 0 {
		return "∞"
	}
	return fmt.Sprintf("%ds", sec)
}

func renderCompactMedal(m model.Medal) string {
	switch m {
	case model.MedalGold:
		return styleGold.Render("★")
	case model.MedalSilver:
		return styleSilver.Render("◆")
	case model.MedalBronze:
		return styleBronze.Render("●")
	default:
		return styleMuted.Render("—")
	}
}
