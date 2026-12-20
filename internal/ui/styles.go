package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"vimmaster/internal/model"
)

var (
	colorPrimary   = lipgloss.Color("#89b4fa") // Soft Blue
	colorAccent    = lipgloss.Color("#cba6f7") // Mauve
	colorGreen     = lipgloss.Color("#a6e3a1") // Success Green
	colorGold      = lipgloss.Color("#f9e2af") // Gold / Par
	colorSilver    = lipgloss.Color("#bac2de") // Silver
	colorBronze    = lipgloss.Color("#fab387") // Peach / Bronze
	colorDanger    = lipgloss.Color("#f38ba8") // Red / Warning
	colorText      = lipgloss.Color("#cdd6f4") // Primary text
	colorSubtext   = lipgloss.Color("#a6adc8") // Secondary text
	colorMuted     = lipgloss.Color("#6c7086") // Muted hints
	colorSurface   = lipgloss.Color("#313244") // Card background highlight
	colorBorder    = lipgloss.Color("#45475a") // Subtle border
	colorDarkText  = lipgloss.Color("#11111b")

	styleTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorPrimary)

	styleBanner = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorDarkText).
			Background(colorPrimary).
			Padding(0, 2)

	styleGameBanner = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorDarkText).
			Background(colorGold).
			Padding(0, 2)

	styleSubtitle = lipgloss.NewStyle().
			Foreground(colorSubtext)

	styleMuted = lipgloss.NewStyle().
			Foreground(colorMuted)

	styleSection = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorAccent)

	styleCard = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorBorder).
			Padding(1, 2)

	styleListCard = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorBorder).
			Padding(0, 2)

	styleCompactCard = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorPrimary).
				Padding(0, 2)

	styleHighlightCard = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorPrimary).
				Padding(1, 2)

	styleSuccessCard = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorGreen).
				Padding(1, 2)

	styleWarnCard = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorDanger).
			Padding(1, 2)

	styleSelected = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorDarkText).
			Background(colorPrimary).
			Padding(0, 1)

	styleItem = lipgloss.NewStyle().
			Foreground(colorText).
			Padding(0, 1)

	styleKeyBadge = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorGold).
			Background(colorSurface).
			Padding(0, 1)

	styleHelpRef = lipgloss.NewStyle().
			Foreground(colorAccent).
			Italic(true)

	styleSuccess = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorGreen)

	styleDanger = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorDanger)

	styleGold = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorGold)

	styleSilver = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorSilver)

	styleBronze = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorBronze)

	styleFooter = lipgloss.NewStyle().
			Foreground(colorMuted)
)

// truncateText truncates plain text to fit within maxWidth terminal cells, adding "…" if needed.
func truncateText(text string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	if lipgloss.Width(text) <= maxWidth {
		return text
	}
	if maxWidth == 1 {
		return "…"
	}
	runes := []rune(text)
	for len(runes) > 0 && lipgloss.Width(string(runes)+"…") > maxWidth {
		runes = runes[:len(runes)-1]
	}
	return string(runes) + "…"
}

// padRight pads plain text with trailing spaces to reach target visual width.
func padRight(text string, width int) string {
	w := lipgloss.Width(text)
	if w >= width {
		return text
	}
	return text + strings.Repeat(" ", width-w)
}

// computeWindow returns [start, end) slice bounds of length <= maxLines keeping selected visible.
func computeWindow(total, selected, maxLines int) (int, int) {
	if maxLines < 1 {
		maxLines = 1
	}
	if total <= maxLines {
		return 0, total
	}
	// Keep context above selected (e.g. its tier header) when possible
	start := 0
	if selected >= maxLines-1 {
		start = selected - maxLines + 2
	}
	if start < 0 {
		start = 0
	}
	if start+maxLines > total {
		start = total - maxLines
	}
	return start, start + maxLines
}

// sliceLines slices a multi-line string vertically for scrollable screens.
func sliceLines(content string, offset, maxLines int) (string, int, int) {
	lines := strings.Split(content, "\n")
	if maxLines < 3 {
		maxLines = 3
	}
	if len(lines) <= maxLines {
		return content, 0, 0
	}
	maxOffset := len(lines) - maxLines
	if offset < 0 {
		offset = 0
	}
	if offset > maxOffset {
		offset = maxOffset
	}
	return strings.Join(lines[offset:offset+maxLines], "\n"), offset, maxOffset
}

func renderMedalBadge(m model.Medal) string {
	switch m {
	case model.MedalGold:
		return styleGold.Render("★ GOLD")
	case model.MedalSilver:
		return styleSilver.Render("◆ SILVER")
	case model.MedalBronze:
		return styleBronze.Render("● BRONZE")
	default:
		return styleMuted.Render("—")
	}
}

func renderProgressBar(done, total, width int) string {
	if total <= 0 {
		total = 1
	}
	if width < 8 {
		width = 8
	}
	filled := (done * width) / total
	if filled > width {
		filled = width
	}
	bar := styleSuccess.Render(strings.Repeat("█", filled)) +
		styleMuted.Render(strings.Repeat("░", width-filled))
	pct := (done * 100) / total
	return fmt.Sprintf("%s %d/%d (%d%%)", bar, done, total, pct)
}

func formatDurationMs(ms int64) string {
	if ms <= 0 {
		return "0.0s"
	}
	secs := float64(ms) / 1000.0
	if secs < 60 {
		return fmt.Sprintf("%.1fs", secs)
	}
	m := int(secs) / 60
	rem := secs - float64(m*60)
	return fmt.Sprintf("%dm%04.1fs", m, rem)
}

// wrapText wraps multi-line prose cleanly to maxWidth runes while preserving explicit newlines.
func wrapText(text string, maxWidth int) string {
	if maxWidth < 24 {
		maxWidth = 24
	}
	var out []string
	for _, rawLine := range strings.Split(text, "\n") {
		if len([]rune(rawLine)) <= maxWidth {
			out = append(out, rawLine)
			continue
		}
		// Preserve leading indentation for bullet lines
		trimmed := strings.TrimLeft(rawLine, " ")
		indentLen := len(rawLine) - len(trimmed)
		indent := strings.Repeat(" ", indentLen)
		words := strings.Fields(trimmed)
		if len(words) == 0 {
			out = append(out, "")
			continue
		}
		cur := indent + words[0]
		for _, w := range words[1:] {
			if len([]rune(cur))+1+len([]rune(w)) > maxWidth {
				out = append(out, cur)
				cur = indent + "  " + w
			} else {
				cur += " " + w
			}
		}
		out = append(out, cur)
	}
	return strings.Join(out, "\n")
}
